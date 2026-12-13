package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/catalog"
	"github.com/sasha2004-art/quiet-signal-317/internal/db"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

type runningServer struct {
	srv    *httptest.Server
	writer *db.RoomStateWriter
	store  *db.Store
	client *http.Client
}

func startPersistentServer(t *testing.T, dbPath string) *runningServer {
	t.Helper()
	store, err := db.New(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.New()
	if err != nil {
		t.Fatal(err)
	}
	mgr := room.NewManager(time.Hour, 8)
	writer := db.NewRoomStateWriter(store, nil)
	mgr.SetPersister(writer)
	if records, err := store.LoadRoomStates(); err != nil {
		t.Fatal(err)
	} else {
		mgr.RestoreStates(records)
	}
	handler := NewRouter(mgr, cat, Config{
		AllowedOrigins: []string{"http://test.local"},
		RateLimitRPS:   1000,
		Store:          store,
	})
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &runningServer{
		srv:    httptest.NewServer(handler),
		writer: writer,
		store:  store,
		client: &http.Client{Jar: jar, Timeout: 5 * time.Second},
	}
}

func (s *runningServer) stop() {
	s.srv.Close()
	s.writer.Close()
	_ = s.store.Close()
}

func TestRoomSurvivesServerRestart(t *testing.T) {
	t.Parallel()

	dbPath := filepath.Join(t.TempDir(), "restart.db")
	first := startPersistentServer(t, dbPath)

	snap := createRoom(t, first.client, first.srv, "Аня")
	code := snap.Room.Code

	guestJar, _ := cookiejar.New(nil)
	guest := &http.Client{Jar: guestJar}
	status, data := doJSON(t, guest, http.MethodPost, first.srv.URL+"/api/rooms/"+code+"/join",
		map[string]string{"name": "Боря"})
	if status != http.StatusOK {
		t.Fatalf("join = %d, %s", status, data)
	}

	status, data = doJSON(t, first.client, http.MethodGet, first.srv.URL+"/api/rooms/"+code, nil)
	if status != http.StatusOK {
		t.Fatalf("room = %d, %s", status, data)
	}
	var current snapshotDTO
	if err := json.Unmarshal(data, &current); err != nil {
		t.Fatal(err)
	}

	status, data = doJSON(t, first.client, http.MethodPost, first.srv.URL+"/api/rooms/"+code+"/game", map[string]any{
		"gameId":          snap.Games[0].ID,
		"expectedVersion": current.Room.Version,
		"commandId":       "game-before-restart",
	})
	if status != http.StatusOK {
		t.Fatalf("game = %d, %s", status, data)
	}
	status, data = doJSON(t, first.client, http.MethodPost, first.srv.URL+"/api/rooms/"+code+"/chat",
		map[string]string{"text": "не теряйте нас"})
	if status != http.StatusOK {
		t.Fatalf("chat = %d, %s", status, data)
	}
	status, data = doJSON(t, first.client, http.MethodGet, first.srv.URL+"/api/rooms/"+code, nil)
	if status != http.StatusOK {
		t.Fatalf("room before restart = %d, %s", status, data)
	}
	var before snapshotDTO
	if err := json.Unmarshal(data, &before); err != nil {
		t.Fatal(err)
	}

	// Переносим cookies на новый адрес: httptest выдаёт новый порт.
	from, _ := url.Parse(first.srv.URL)
	first.stop()
	second := startPersistentServer(t, dbPath)
	defer second.stop()
	to, _ := url.Parse(second.srv.URL)
	first.client.Jar.SetCookies(to, first.client.Jar.Cookies(from))

	status, data = doJSON(t, first.client, http.MethodGet, second.srv.URL+"/api/rooms/"+code, nil)
	if status != http.StatusOK {
		t.Fatalf("room after restart = %d, %s", status, data)
	}
	var restored snapshotDTO
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Room.GameID == nil || *restored.Room.GameID != snap.Games[0].ID {
		t.Fatalf("game lost after restart: %+v", restored.Room.GameID)
	}
	if len(restored.Room.Participants) != 2 {
		t.Fatalf("participants after restart = %d, want 2", len(restored.Room.Participants))
	}
	if len(restored.Room.ChatMessages) != 1 || restored.Room.ChatMessages[0].Text != "не теряйте нас" {
		t.Fatalf("chat lost after restart: %+v", restored.Room.ChatMessages)
	}
	for _, p := range restored.Room.Participants {
		if p.Status != room.StatusLost {
			t.Fatalf("participant %s status = %s, want lost", p.PID, p.Status)
		}
	}
	if restored.Room.Seq < before.Room.Seq {
		t.Fatalf("seq regressed: %d < %d", restored.Room.Seq, before.Room.Seq)
	}
	if restored.Room.Version < before.Room.Version {
		t.Fatalf("version regressed: %d < %d", restored.Room.Version, before.Room.Version)
	}
}
