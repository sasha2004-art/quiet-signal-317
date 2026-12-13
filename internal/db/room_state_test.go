package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

func TestRoomStatesSurviveReopen(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "test.db")
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}

	gameID := "245574"
	state := room.State{
		Code:    "ABCD2345",
		Version: 7,
		HostPID: "pid-host-000000000000",
		GameID:  &gameID,
		Participants: []room.Participant{
			{PID: "pid-host-000000000000", Name: "Аня", Status: room.StatusConnected, Ready: true},
			{PID: "pid-guest-000000000000", Name: "Боря", Status: room.StatusLost},
		},
		ChatMessages: []room.ChatMessage{{ID: "m1", PID: "pid-host-000000000000", Text: "привет"}},
		Seq:          9,
		CreatedAt:    time.Now().Add(-time.Minute),
	}
	if err := store.SaveRoomStates([]room.State{state}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	records, err := reopened.LoadRoomStates()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	got := records[0].State
	if got.Code != state.Code || got.Version != state.Version || got.Seq != state.Seq {
		t.Fatalf("state mismatch: %+v", got)
	}
	if got.GameID == nil || *got.GameID != gameID {
		t.Fatalf("game lost: %+v", got.GameID)
	}
	if len(got.Participants) != 2 || got.Participants[0].Name != "Аня" {
		t.Fatalf("participants lost: %+v", got.Participants)
	}
	if len(got.ChatMessages) != 1 || got.ChatMessages[0].Text != "привет" {
		t.Fatalf("chat lost: %+v", got.ChatMessages)
	}

	if err := reopened.DeleteRoomState(state.Code); err != nil {
		t.Fatal(err)
	}
	records, err = reopened.LoadRoomStates()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("records after delete = %d, want 0", len(records))
	}
}

func TestRoomStateWriterFlushesOnClose(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "test.db")
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := NewRoomStateWriter(store, nil)
	writer.Save(room.State{Code: "ABCD2345", HostPID: "pid-host-000000000000"})
	writer.Close()

	records, err := store.LoadRoomStates()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].State.Code != "ABCD2345" {
		t.Fatalf("records = %+v", records)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogSnapshotRoundTrip(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "test.db")
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	raw, err := store.LoadCatalogSnapshot()
	if err != nil || raw != nil {
		t.Fatalf("empty snapshot = %q, %v", raw, err)
	}
	payload := []byte(`[{"id":"1","title":"Game","launchUrl":"https://example.com"}]`)
	if err := store.SaveCatalogSnapshot(payload); err != nil {
		t.Fatal(err)
	}
	raw, err = store.LoadCatalogSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(payload) {
		t.Fatalf("snapshot = %s, want %s", raw, payload)
	}
}
