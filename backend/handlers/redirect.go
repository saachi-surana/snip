package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-redis/redis/v8"
)

type RedirectHandler struct {
	DB    *sql.DB
	Redis *redis.Client
}

type ipAPIResponse struct {
	Country string `json:"country"`
}

func getCountryFromIP(ip string) string {
	if ip == "" || ip == "127.0.0.1" || ip == "::1" {
		return "local"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("http://ip-api.com/json/%s?fields=country", ip), nil)
	if err != nil {
		return ""
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	var result ipAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ""
	}
	return result.Country
}

func getRealIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if host, _, err := net.SplitHostPort(xff); err == nil {
			return host
		}
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *RedirectHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	cacheKey := fmt.Sprintf("snip:%s", code)

	// Check Redis cache first
	if cached, err := h.Redis.Get(r.Context(), cacheKey).Result(); err == nil {
		go h.logClick(code, r)
		http.Redirect(w, r, cached, http.StatusMovedPermanently)
		return
	}

	// Fall back to PostgreSQL
	var linkID int
	var originalURL string
	var expiresAt *time.Time
	err := h.DB.QueryRowContext(r.Context(),
		`SELECT id, original_url, expires_at FROM links WHERE short_code=$1`, code).
		Scan(&linkID, &originalURL, &expiresAt)
	if err != nil {
		http.Error(w, "link not found", http.StatusNotFound)
		return
	}

	if expiresAt != nil && time.Now().After(*expiresAt) {
		http.Error(w, "link has expired", http.StatusGone)
		return
	}

	// Populate cache
	h.Redis.Set(r.Context(), cacheKey, originalURL, time.Hour)

	go h.logClick(code, r)
	http.Redirect(w, r, originalURL, http.StatusMovedPermanently)
}

func (h *RedirectHandler) logClick(code string, r *http.Request) {
	ip := getRealIP(r)
	country := getCountryFromIP(ip)
	referrer := r.Referer()
	ua := r.UserAgent()

	var linkID int
	err := h.DB.QueryRow(`SELECT id FROM links WHERE short_code=$1`, code).Scan(&linkID)
	if err != nil {
		log.Printf("logClick: link not found for code %s: %v", code, err)
		return
	}

	_, err = h.DB.Exec(
		`INSERT INTO clicks (link_id, ip_address, country, referrer, user_agent) VALUES ($1,$2,$3,$4,$5)`,
		linkID, ip, country, referrer, ua,
	)
	if err != nil {
		log.Printf("logClick: insert failed: %v", err)
	}
}
