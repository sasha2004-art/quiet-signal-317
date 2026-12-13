package catalog

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var frameAncestorsRe = regexp.MustCompile(`(?i)frame-ancestors\s+([^;]+)`)

const embedUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36"

// checkEmbeddable проверяет, разрешает ли страница игры встраивание в чужой iframe.
// Нам подходит только полностью открытая политика: любой X-Frame-Options или
// CSP frame-ancestors без '*' блокирует наш домен (localhost или room.contestprod.ru).
func checkEmbeddable(ctx context.Context, client *http.Client, rawURL string) bool {
	resp, err := doEmbedRequest(ctx, client, http.MethodHead, rawURL)
	if err != nil {
		return false
	}
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented {
		resp.Body.Close()
		resp, err = doEmbedRequest(ctx, client, http.MethodGet, rawURL)
		if err != nil {
			return false
		}
	}
	defer resp.Body.Close()
	// Тело не читаем: заголовков достаточно, соединение закроется.
	_, _ = io.CopyN(io.Discard, resp.Body, 1)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false
	}
	if strings.TrimSpace(resp.Header.Get("X-Frame-Options")) != "" {
		return false
	}
	if csp := resp.Header.Get("Content-Security-Policy"); csp != "" {
		if match := frameAncestorsRe.FindStringSubmatch(csp); len(match) > 1 {
			directive := strings.ToLower(strings.TrimSpace(match[1]))
			if !strings.Contains(directive, "*") {
				return false
			}
		}
	}
	return true
}

func doEmbedRequest(ctx context.Context, client *http.Client, method, rawURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", embedUserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	if method == http.MethodGet {
		req.Header.Set("Range", "bytes=0-0")
	}
	return client.Do(req)
}

// AnnotateEmbeddable проставляет Embeddable текущей витрине. Сетевые проверки
// идут вне мьютекса каталога; при ошибке игра считается невстраиваемой.
func (c *Catalog) AnnotateEmbeddable(ctx context.Context) {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	c.mu.RLock()
	games := make([]Game, len(c.games))
	copy(games, c.games)
	c.mu.RUnlock()

	client := &http.Client{Timeout: 5 * time.Second}
	for i := range games {
		games[i].Embeddable = checkEmbeddable(ctx, client, games[i].LaunchURL)
	}

	c.mu.Lock()
	c.games = games
	for _, game := range games {
		c.byID[game.ID] = game
	}
	c.mu.Unlock()
}
