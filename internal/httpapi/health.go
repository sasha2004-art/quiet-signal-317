package httpapi

import (
	"net/http"
	"time"
)

var startedAt = time.Now()

type healthResponse struct {
	OK            bool    `json:"ok"`
	Uptime        float64 `json:"uptimeSec"`
	Rooms         int     `json:"rooms"`
	Streams       int     `json:"streams"`
	CatalogSource string  `json:"catalogSource,omitempty"`
	CatalogGames  int     `json:"catalogGames,omitempty"`
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	rooms, streams := a.mgr.Stats()
	games, source, _, _ := a.catalog.Stats()
	writeJSON(w, http.StatusOK, healthResponse{
		OK:            true,
		Uptime:        time.Since(startedAt).Seconds(),
		Rooms:         rooms,
		Streams:       streams,
		CatalogSource: source,
		CatalogGames:  games,
	})
}
