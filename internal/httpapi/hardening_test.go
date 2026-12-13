package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"testing"
	"time"
)

func TestMyRoomsListsOnlyOwnRooms(t *testing.T) {
	t.Parallel()
	srv, host := newClient(t)
	defer srv.Close()

	snap := createRoom(t, host, srv, "Аня")

	guestJar, _ := cookiejar.New(nil)
	guest := &http.Client{Jar: guestJar}

	status, data := doJSON(t, guest, http.MethodGet, srv.URL+"/api/rooms/mine", nil)
	if status != http.StatusOK {
		t.Fatalf("mine before join = %d, %s", status, data)
	}
	var before struct {
		Rooms []myRoomDTO `json:"rooms"`
	}
	if err := json.Unmarshal(data, &before); err != nil {
		t.Fatal(err)
	}
	if len(before.Rooms) != 0 {
		t.Fatalf("rooms before join = %+v, want empty", before.Rooms)
	}

	status, data = doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+snap.Room.Code+"/join",
		map[string]string{"name": "Боря"})
	if status != http.StatusOK {
		t.Fatalf("join = %d, %s", status, data)
	}
	// RoomStateWriter пишет асинхронно с дебаунсом 150 мс.
	time.Sleep(300 * time.Millisecond)

	for name, client := range map[string]*http.Client{"host": host, "guest": guest} {
		status, data = doJSON(t, client, http.MethodGet, srv.URL+"/api/rooms/mine", nil)
		if status != http.StatusOK {
			t.Fatalf("%s mine = %d, %s", name, status, data)
		}
		var got struct {
			Rooms []myRoomDTO `json:"rooms"`
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Rooms) != 1 || got.Rooms[0].Code != snap.Room.Code {
			t.Fatalf("%s rooms = %+v, want %s", name, got.Rooms, snap.Room.Code)
		}
		if got.Rooms[0].Participants != 2 || got.Rooms[0].MaxParticipants != 8 {
			t.Fatalf("%s room = %+v", name, got.Rooms[0])
		}
	}
}

func TestMyRoomsKeepsPersistentRoomAfterLeave(t *testing.T) {
	t.Parallel()
	srv, host := newClient(t)
	defer srv.Close()

	status, data := doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms",
		map[string]any{"name": "Аня", "isPersistent": true})
	if status != http.StatusCreated {
		t.Fatalf("create persistent = %d, %s", status, data)
	}
	var snap snapshotDTO
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatal(err)
	}
	code := snap.Room.Code

	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/leave", nil)
	if status != http.StatusNoContent {
		t.Fatalf("leave = %d, %s", status, data)
	}
	time.Sleep(300 * time.Millisecond)

	status, data = doJSON(t, host, http.MethodGet, srv.URL+"/api/rooms/mine", nil)
	if status != http.StatusOK {
		t.Fatalf("mine = %d, %s", status, data)
	}
	var got struct {
		Rooms []myRoomDTO `json:"rooms"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Rooms) != 1 || got.Rooms[0].Code != code || !got.Rooms[0].IsPersistent {
		t.Fatalf("rooms = %+v, want persistent %s", got.Rooms, code)
	}
}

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
