package httpapi

import (
	"net/http"
	"net/http/cookiejar"
	"testing"
)

func TestLeaveIsIdempotent(t *testing.T) {
	t.Parallel()
	srv, host := newClient(t)
	defer srv.Close()

	snap := createRoom(t, host, srv, "Аня")
	guestJar, _ := cookiejar.New(nil)
	guest := &http.Client{Jar: guestJar}
	status, data := doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+snap.Room.Code+"/join",
		map[string]string{"name": "Боря"})
	if status != http.StatusOK {
		t.Fatalf("join = %d, %s", status, data)
	}

	for i := 0; i < 2; i++ {
		status, data = doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+snap.Room.Code+"/leave", nil)
		if status != http.StatusNoContent {
			t.Fatalf("leave #%d = %d, %s", i+1, status, data)
		}
	}
}

func TestRoomLogRequiresMembership(t *testing.T) {
	t.Parallel()
	srv, host := newClient(t)
	defer srv.Close()

	snap := createRoom(t, host, srv, "Аня")

	// Второй клиент получает свой pid, но в комнату не входит.
	otherJar, _ := cookiejar.New(nil)
	other := &http.Client{Jar: otherJar}
	_ = createRoom(t, other, srv, "Чужой")

	status, data := doJSON(t, other, http.MethodGet, srv.URL+"/api/rooms/"+snap.Room.Code+"/log", nil)
	if status != http.StatusForbidden {
		t.Fatalf("foreign log = %d, %s; want 403", status, data)
	}

	status, data = doJSON(t, host, http.MethodGet, srv.URL+"/api/rooms/"+snap.Room.Code+"/log", nil)
	if status != http.StatusOK {
		t.Fatalf("host log = %d, %s", status, data)
	}
}
