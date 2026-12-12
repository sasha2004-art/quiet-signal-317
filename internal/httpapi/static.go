package httpapi

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

// dist собирается из web/dist, когда UI вернётся. В репозитории лежит только
// .gitkeep, поэтому до пересборки фронта отдаётся maintenance-страница.
//
//go:embed all:dist
var distFS embed.FS

func spaHandler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return maintenanceHandler()
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return maintenanceHandler()
	}

	fileServer := http.FileServer(http.FS(sub))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if _, statErr := fs.Stat(sub, name); statErr != nil {
			// SPA-fallback: любой неизвестный путь отдаёт index.html.
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}

func maintenanceHandler() http.Handler {
	const page = `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Room — UI пересобирается</title>
<style>
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:grid;place-items:center;background:#ffd014;
font-family:"Trebuchet MS","Segoe UI",system-ui,sans-serif;color:#121212}
.card{width:min(620px,calc(100% - 32px));background:#fffdf7;border:4px solid #121212;
border-radius:28px;padding:32px;box-shadow:0 14px 0 rgba(18,18,18,.24)}
.badge{display:inline-block;background:#121212;color:#fff;padding:6px 14px;border-radius:999px;
font-size:12px;font-weight:900;letter-spacing:.06em;text-transform:uppercase}
h1{margin:18px 0 10px;font-size:34px;line-height:1.05;text-transform:uppercase}
p{font-weight:700;color:#3d3f47;line-height:1.5}
code{background:#121212;color:#a6ff00;padding:2px 8px;border-radius:6px;font-family:Consolas,monospace}
a{color:#d90429;font-weight:900}
</style>
</head>
<body>
<main class="card">
<span class="badge">Room</span>
<h1>UI пересобирается</h1>
<p>Фронтенд-прототип удалён, чтобы переписать его на реальном API. Визуальный референс и
скриншоты — <code>docs/design/ui-reference.md</code>.</p>
<p>API работает: <a href="/api/healthz">/api/healthz</a></p>
</main>
</body>
</html>`

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write([]byte(page))
	})
}
