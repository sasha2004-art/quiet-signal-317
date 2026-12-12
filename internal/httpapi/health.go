package httpapi

import (
	"net/http"
	"time"
)

var startedAt = time.Now()

type healthResponse struct {
	OK      bool    `json:"ok"`
	Uptime  float64 `json:"uptimeSec"`
	Rooms   int     `json:"rooms"`
	Streams int     `json:"streams"`
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		OK:      true,
		Uptime:  time.Since(startedAt).Seconds(),
		Rooms:   0,
		Streams: 0,
	})
}
