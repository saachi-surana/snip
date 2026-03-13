package handlers

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type previewMeta struct {
	title       string
	description string
	imageURL    string
}

func scrapePreview(targetURL string) previewMeta {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return previewMeta{}
	}
	req.Header.Set("User-Agent", "snip-preview-bot/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return previewMeta{}
	}
	defer resp.Body.Close()

	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		return previewMeta{}
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return previewMeta{}
	}

	var meta previewMeta
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			var property, name, content string
			for _, a := range n.Attr {
				switch a.Key {
				case "property":
					property = a.Val
				case "name":
					name = a.Val
				case "content":
					content = a.Val
				}
			}
			switch property {
			case "og:title":
				if meta.title == "" {
					meta.title = content
				}
			case "og:description":
				if meta.description == "" {
					meta.description = content
				}
			case "og:image":
				if meta.imageURL == "" {
					meta.imageURL = content
				}
			}
			_ = name // reserved for future <meta name="description"> fallback
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	return meta
}

func savePreview(db *sql.DB, linkID int, originalURL string) {
	meta := scrapePreview(originalURL)

	var title, desc, img *string
	if meta.title != "" {
		title = &meta.title
	}
	if meta.description != "" {
		desc = &meta.description
	}
	if meta.imageURL != "" {
		img = &meta.imageURL
	}

	_, err := db.Exec(
		`UPDATE links SET preview_title=$1, preview_description=$2, preview_image_url=$3 WHERE id=$4`,
		title, desc, img, linkID,
	)
	if err != nil {
		log.Printf("savePreview: update failed for link %d: %v", linkID, err)
	}
}
