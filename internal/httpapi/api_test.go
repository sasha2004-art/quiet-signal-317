package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newClient(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	srv := httptest.NewServer(testRouter(t))
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return srv, &http.Client{Jar: jar, Timeout: 5 * time.Second}
}

func doJSON(t *testing.T, c *http.Client, method, url string, body any) (int, []byte) {
	t.Helper()
	var reader *strings.Reader
	if body == nil {
		reader = strings.NewReader("")
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = strings.NewReader(string(raw))
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data := make([]byte, 0, 4096)
	buf := make([]byte, 4096)
	for {
		n, readErr := resp.Body.Read(buf)
		data = append(data, buf[:n]...)
		if readErr != nil {
			break
		}
	}
	return resp.StatusCode, data
}

func createRoom(t *testing.T, c *http.Client, srv *httptest.Server, name string) snapshotDTO {
	t.Helper()
	status, data := doJSON(t, c, http.MethodPost, srv.URL+"/api/rooms", map[string]string{"name": name})
	if status != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", status, data)
	}
	var snap snapshotDTO
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatal(err)
	}
	return snap
}

func TestHostModerationKickAndTransfer(t *testing.T) {
	t.Parallel()
	srv, host := newClient(t)
	defer srv.Close()
	guestJar, _ := cookiejar.New(nil)
	guest := &http.Client{Jar: guestJar}

	snap := createRoom(t, host, srv, "Аня")
	code := snap.Room.Code

	status, data := doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+code+"/join",
		map[string]string{"name": "Боря"})
	if status != http.StatusOK {
		t.Fatalf("join status = %d, body = %s", status, data)
	}
	var joined snapshotDTO
	if err := json.Unmarshal(data, &joined); err != nil {
		t.Fatal(err)
	}
	hostPID, guestPID := snap.You.PID, joined.You.PID

	// Гость не может передать хост.
	status, _ = doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+code+"/transfer-host",
		map[string]string{"pid": guestPID})
	if status != http.StatusForbidden {
		t.Fatalf("guest transfer status = %d, want 403", status)
	}

	// Хост передаёт роль гостю.
	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/transfer-host",
		map[string]string{"pid": guestPID})
	if status != http.StatusNoContent {
		t.Fatalf("transfer status = %d, body = %s", status, data)
	}
	status, data = doJSON(t, guest, http.MethodGet, srv.URL+"/api/rooms/"+code, nil)
	if status != http.StatusOK {
		t.Fatalf("get room status = %d, body = %s", status, data)
	}
	var afterTransfer snapshotDTO
	if err := json.Unmarshal(data, &afterTransfer); err != nil {
		t.Fatal(err)
	}
	if afterTransfer.Room.HostPID != guestPID {
		t.Fatalf("host = %q, want guest %q", afterTransfer.Room.HostPID, guestPID)
	}

	// Новый хост возвращает роль и кикает бывшего хоста.
	status, data = doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+code+"/transfer-host",
		map[string]string{"pid": hostPID})
	if status != http.StatusNoContent {
		t.Fatalf("transfer back status = %d, body = %s", status, data)
	}
	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/kick",
		map[string]string{"pid": guestPID})
	if status != http.StatusNoContent {
		t.Fatalf("kick status = %d, body = %s", status, data)
	}
	status, data = doJSON(t, host, http.MethodGet, srv.URL+"/api/rooms/"+code, nil)
	if status != http.StatusOK {
		t.Fatalf("get room after kick = %d, body = %s", status, data)
	}
	var afterKick snapshotDTO
	if err := json.Unmarshal(data, &afterKick); err != nil {
		t.Fatal(err)
	}
	if len(afterKick.Room.Participants) != 1 || afterKick.Room.Participants[0].PID != hostPID {
		t.Fatalf("participants after kick = %+v", afterKick.Room.Participants)
	}

	// Повторный kick идемпотентен, себя кикнуть нельзя.
	status, _ = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/kick",
		map[string]string{"pid": guestPID})
	if status != http.StatusNoContent {
		t.Fatalf("second kick status = %d, want 204", status)
	}
	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/kick",
		map[string]string{"pid": hostPID})
	if status != http.StatusConflict {
		t.Fatalf("self kick status = %d, body = %s, want 409", status, data)
	}
}

func TestCreateJoinLaunchFlow(t *testing.T) {
	t.Parallel()
	srv, host := newClient(t)
	defer srv.Close()
	guest := &http.Client{Jar: host.Jar}
	guestJar, _ := cookiejar.New(nil)
	guest.Jar = guestJar

	snap := createRoom(t, host, srv, "Аня")
	code := snap.Room.Code
	if code == "" || snap.You.PID == "" {
		t.Fatal("empty code or pid")
	}
	if len(snap.Games) == 0 {
		t.Fatal("games = 0, want non-empty catalog")
	}

	status, data := doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+code+"/join",
		map[string]string{"name": "Боря"})
	if status != http.StatusOK {
		t.Fatalf("join status = %d, body = %s", status, data)
	}
	var joined snapshotDTO
	if err := json.Unmarshal(data, &joined); err != nil {
		t.Fatal(err)
	}
	if len(joined.Room.Participants) != 2 {
		t.Fatalf("participants = %d", len(joined.Room.Participants))
	}

	// гость не может менять игру
	status, data = doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+code+"/game", map[string]any{
		"gameId":          snap.Games[0].ID,
		"expectedVersion": joined.Room.Version,
		"commandId":       "guest-game",
	})
	if status != http.StatusForbidden {
		t.Fatalf("guest game status = %d, body = %s", status, data)
	}

	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/game", map[string]any{
		"gameId":          snap.Games[0].ID,
		"expectedVersion": joined.Room.Version,
		"commandId":       "host-game",
	})
	if status != http.StatusOK {
		t.Fatalf("game status = %d, body = %s", status, data)
	}

	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/ready", map[string]any{
		"ready": true, "commandId": "ready-host",
	})
	if status != http.StatusOK {
		t.Fatalf("host ready = %d, %s", status, data)
	}
	status, data = doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+code+"/ready", map[string]any{
		"ready": true, "commandId": "ready-guest",
	})
	if status != http.StatusOK {
		t.Fatalf("guest ready = %d, %s", status, data)
	}

	status, data = doJSON(t, host, http.MethodGet, srv.URL+"/api/rooms/"+code, nil)
	if status != http.StatusOK {
		t.Fatalf("snapshot = %d", status)
	}
	var current snapshotDTO
	if err := json.Unmarshal(data, &current); err != nil {
		t.Fatal(err)
	}

	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/launch", map[string]any{
		"expectedVersion": current.Room.Version,
		"commandId":       "launch-1",
	})
	if status != http.StatusOK {
		t.Fatalf("launch = %d, %s", status, data)
	}
	var launch struct {
		LaunchID string `json:"launchId"`
		GameURL  string `json:"gameUrl"`
		Version  int64  `json:"version"`
		Seq      int64  `json:"seq"`
	}
	if err := json.Unmarshal(data, &launch); err != nil {
		t.Fatal(err)
	}
	if launch.LaunchID == "" || launch.GameURL == "" {
		t.Fatalf("bad launch: %s", data)
	}

	// повторный вызов с тем же commandId — тот же launch
	status, data = doJSON(t, host, http.MethodPost, srv.URL+"/api/rooms/"+code+"/launch", map[string]any{
		"expectedVersion": current.Room.Version,
		"commandId":       "launch-1",
	})
	if status != http.StatusOK {
		t.Fatalf("duplicate launch = %d, %s", status, data)
	}
	var duplicate struct {
		LaunchID string `json:"launchId"`
	}
	if err := json.Unmarshal(data, &duplicate); err != nil {
		t.Fatal(err)
	}
	if duplicate.LaunchID != launch.LaunchID {
		t.Fatal("duplicate launch changed launchId")
	}
}

func TestStaleVersionReturnsSnapshot(t *testing.T) {
	t.Parallel()
	srv, client := newClient(t)
	defer srv.Close()

	snap := createRoom(t, client, srv, "Аня")
	status, data := doJSON(t, client, http.MethodPost, srv.URL+"/api/rooms/"+snap.Room.Code+"/game", map[string]any{
		"gameId":          snap.Games[0].ID,
		"expectedVersion": 1,
		"commandId":       "g1",
	})
	if len(snap.Games) < 2 {
		t.Fatalf("games = %d, want at least 2", len(snap.Games))
	}
	if status != http.StatusOK {
		t.Fatalf("first game = %d, %s", status, data)
	}
	status, data = doJSON(t, client, http.MethodPost, srv.URL+"/api/rooms/"+snap.Room.Code+"/game", map[string]any{
		"gameId":          snap.Games[1].ID,
		"expectedVersion": 1,
		"commandId":       "g2",
	})
	if status != http.StatusConflict {
		t.Fatalf("stale status = %d, %s", status, data)
	}
	var envelope errorEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Error.Code != "stale_version" || envelope.Error.Snapshot == nil {
		t.Fatalf("bad error: %s", data)
	}
}

func TestSSESnapshotAndJoin(t *testing.T) {
	t.Parallel()
	srv, host := newClient(t)
	defer srv.Close()
	guestJar, _ := cookiejar.New(nil)
	guest := &http.Client{Jar: guestJar}

	snap := createRoom(t, host, srv, "Аня")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sseClient := &http.Client{Jar: host.Jar}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/rooms/"+snap.Room.Code+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := sseClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("sse status = %d", resp.StatusCode)
	}

	reader := bufio.NewReader(resp.Body)
	event, payload := readSSEEvent(t, reader)
	if event != "snapshot" || !strings.Contains(payload, `"reset":true`) {
		t.Fatalf("first event = %q %s", event, payload)
	}

	status, data := doJSON(t, guest, http.MethodPost, srv.URL+"/api/rooms/"+snap.Room.Code+"/join",
		map[string]string{"name": "Боря"})
	if status != http.StatusOK {
		t.Fatalf("join = %d %s", status, data)
	}

	event, payload = readSSEEvent(t, reader)
	if event != "participant_joined" ||
		!strings.Contains(payload, `"type":"participant_joined"`) ||
		!strings.Contains(payload, "Боря") {
		t.Fatalf("join event = %q %s", event, payload)
	}
}

func readSSEEvent(t *testing.T, reader *bufio.Reader) (string, string) {
	t.Helper()
	var event, data string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read sse: %v", err)
		}
		line = strings.TrimRight(line, "\r\n")
		switch {
		case line == "":
			if event != "" {
				return event, data
			}
		case strings.HasPrefix(line, "event:"):
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		}
	}
}
