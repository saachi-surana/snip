package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-redis/redis/v8"
	mw "github.com/saachisurana/snip/middleware"
	"github.com/saachisurana/snip/models"
)

const shortCodeChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateShortCode() (string, error) {
	code := make([]byte, 6)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(shortCodeChars))))
		if err != nil {
			return "", err
		}
		code[i] = shortCodeChars[n.Int64()]
	}
	return string(code), nil
}

type LinksHandler struct {
	DB    *sql.DB
	Redis *redis.Client
}

type createLinkRequest struct {
	OriginalURL string  `json:"original_url"`
	CustomAlias *string `json:"custom_alias,omitempty"`
	ExpiresAt   *string `json:"expires_at,omitempty"` // RFC3339
}

func (h *LinksHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(mw.UserIDKey).(int)

	var req createLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OriginalURL == "" {
		writeError(w, http.StatusBadRequest, "original_url is required")
		return
	}

	// Determine the code to use
	code := ""
	if req.CustomAlias != nil && *req.CustomAlias != "" {
		code = *req.CustomAlias
	} else {
		var err error
		for i := 0; i < 5; i++ {
			code, err = GenerateShortCode()
			if err != nil {
				writeError(w, http.StatusInternalServerError, "could not generate short code")
				return
			}
			// Check uniqueness
			var exists bool
			h.DB.QueryRowContext(r.Context(),
				"SELECT EXISTS(SELECT 1 FROM links WHERE short_code=$1)", code).Scan(&exists)
			if !exists {
				break
			}
		}
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "expires_at must be RFC3339 format")
			return
		}
		expiresAt = &t
	}

	var link models.Link
	err := h.DB.QueryRowContext(r.Context(),
		`INSERT INTO links (user_id, original_url, short_code, custom_alias, expires_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, user_id, original_url, short_code, custom_alias, created_at, expires_at`,
		userID, req.OriginalURL, code, req.CustomAlias, expiresAt,
	).Scan(&link.ID, &link.UserID, &link.OriginalURL, &link.ShortCode,
		&link.CustomAlias, &link.CreatedAt, &link.ExpiresAt)
	if err != nil {
		writeError(w, http.StatusConflict, "short code or alias already taken")
		return
	}

	// Scrape og: meta tags asynchronously — never blocks link creation
	go savePreview(h.DB, link.ID, link.OriginalURL)

	writeJSON(w, http.StatusCreated, link)
}

func (h *LinksHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(mw.UserIDKey).(int)

	rows, err := h.DB.QueryContext(r.Context(),
		`SELECT l.id, l.user_id, l.original_url, l.short_code, l.custom_alias,
		        l.created_at, l.expires_at, COUNT(c.id) AS total_clicks,
		        l.preview_title, l.preview_description, l.preview_image_url
		 FROM links l
		 LEFT JOIN clicks c ON c.link_id = l.id
		 WHERE l.user_id = $1
		 GROUP BY l.id
		 ORDER BY l.created_at DESC`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not fetch links")
		return
	}
	defer rows.Close()

	links := []models.Link{}
	for rows.Next() {
		var l models.Link
		if err := rows.Scan(&l.ID, &l.UserID, &l.OriginalURL, &l.ShortCode,
			&l.CustomAlias, &l.CreatedAt, &l.ExpiresAt, &l.TotalClicks,
			&l.PreviewTitle, &l.PreviewDescription, &l.PreviewImageURL); err != nil {
			continue
		}
		links = append(links, l)
	}

	writeJSON(w, http.StatusOK, links)
}

func (h *LinksHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(mw.UserIDKey).(int)
	code := chi.URLParam(r, "code")

	result, err := h.DB.ExecContext(r.Context(),
		`DELETE FROM links WHERE short_code=$1 AND user_id=$2`, code, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete link")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}

	// Bust cache
	h.Redis.Del(context.Background(), fmt.Sprintf("snip:%s", code))

	w.WriteHeader(http.StatusNoContent)
}

func (h *LinksHandler) Analytics(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(mw.UserIDKey).(int)
	code := chi.URLParam(r, "code")

	// Verify ownership
	var linkID int
	var createdAt time.Time
	var expiresAt *time.Time
	err := h.DB.QueryRowContext(r.Context(),
		`SELECT id, created_at, expires_at FROM links WHERE short_code=$1 AND user_id=$2`,
		code, userID).Scan(&linkID, &createdAt, &expiresAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}

	analytics := models.Analytics{
		CreatedAt: createdAt,
		ExpiresAt: expiresAt,
	}

	// Total clicks
	h.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM clicks WHERE link_id=$1`, linkID).Scan(&analytics.TotalClicks)

	// Clicks today
	h.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM clicks WHERE link_id=$1 AND timestamp >= NOW()::date`, linkID).
		Scan(&analytics.ClicksToday)

	// Time series (last 30 days)
	rows, err := h.DB.QueryContext(r.Context(),
		`SELECT to_char(timestamp::date, 'YYYY-MM-DD'), COUNT(*)
		 FROM clicks
		 WHERE link_id=$1 AND timestamp >= NOW() - INTERVAL '30 days'
		 GROUP BY timestamp::date
		 ORDER BY timestamp::date`, linkID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var dc models.DayCount
			rows.Scan(&dc.Date, &dc.Count)
			analytics.TimeSeries = append(analytics.TimeSeries, dc)
		}
	}
	if analytics.TimeSeries == nil {
		analytics.TimeSeries = []models.DayCount{}
	}

	// Top referrers
	rows2, err := h.DB.QueryContext(r.Context(),
		`SELECT COALESCE(NULLIF(referrer,''), 'direct'), COUNT(*)
		 FROM clicks WHERE link_id=$1
		 GROUP BY referrer ORDER BY COUNT(*) DESC LIMIT 5`, linkID)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var sc models.StringCount
			rows2.Scan(&sc.Value, &sc.Count)
			analytics.TopReferrers = append(analytics.TopReferrers, sc)
		}
	}
	if analytics.TopReferrers == nil {
		analytics.TopReferrers = []models.StringCount{}
	}

	// Top countries
	rows3, err := h.DB.QueryContext(r.Context(),
		`SELECT COALESCE(NULLIF(country,''), 'unknown'), COUNT(*)
		 FROM clicks WHERE link_id=$1
		 GROUP BY country ORDER BY COUNT(*) DESC LIMIT 5`, linkID)
	if err == nil {
		defer rows3.Close()
		for rows3.Next() {
			var sc models.StringCount
			rows3.Scan(&sc.Value, &sc.Count)
			analytics.TopCountries = append(analytics.TopCountries, sc)
		}
	}
	if analytics.TopCountries == nil {
		analytics.TopCountries = []models.StringCount{}
	}

	writeJSON(w, http.StatusOK, analytics)
}
