package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-redis/redis/v8"
	qrcode "github.com/skip2/go-qrcode"
	mw "github.com/saachisurana/snip/middleware"
)

type QRHandler struct {
	DB    *sql.DB
	Redis *redis.Client
}

func (h *QRHandler) Generate(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(mw.UserIDKey).(int)
	code := chi.URLParam(r, "code")

	// Verify the link belongs to this user
	var exists bool
	err := h.DB.QueryRowContext(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM links WHERE short_code=$1 AND user_id=$2)`,
		code, userID).Scan(&exists)
	if err != nil || !exists {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}

	cacheKey := fmt.Sprintf("qr:%s", code)

	// Check Redis cache first
	if cached, err := h.Redis.Get(r.Context(), cacheKey).Bytes(); err == nil {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		w.Write(cached)
		return
	}

	// Build the short URL to encode
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	shortURL := fmt.Sprintf("%s://%s/%s", scheme, r.Host, code)

	// Generate QR code PNG bytes
	png, err := qrcode.Encode(shortURL, qrcode.Medium, 256)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate QR code")
		return
	}

	// Cache for 24 hours
	h.Redis.Set(context.Background(), cacheKey, png, 24*time.Hour)

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	w.Write(png)
}
