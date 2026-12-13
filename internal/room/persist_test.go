package room

import (
	"sync"
	"testing"
	"time"
)

type memPersister struct {
	mu      sync.Mutex
	states  map[string]State
	deleted []string
}

func newMemPersister() *memPersister {
	return &memPersister{states: make(map[string]State)}
}

func (p *memPersister) Save(state State) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.states[state.Code] = state
}

func (p *memPersister) Delete(code string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.states, code)
	p.deleted = append(p.deleted, code)
}

func (p *memPersister) records() []StateRecord {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]StateRecord, 0, len(p.states))
	for _, state := range p.states {
		out = append(out, StateRecord{State: state, UpdatedAt: time.Now()})
	}
	return out
}

func TestRoomRestoredAfterRestart(t *testing.T) {
	t.Parallel()

	persist := newMemPersister()
	mgr := NewManager(time.Hour, 8)
	mgr.SetPersister(persist)

	rm, err := mgr.Create("pid-host-000000000000", "Аня", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rm.Join("pid-guest-000000000000", "Боря"); err != nil {
		t.Fatal(err)
	}
	state := rm.Snapshot()
	if _, err := rm.ChangeGame("pid-host-000000000000", "game-1", "245574", state.Version); err != nil {
		t.Fatal(err)
	}
	state = rm.Snapshot()
	if _, err := rm.SetReady("pid-host-000000000000", "ready-host", true); err != nil {
		t.Fatal(err)
	}
	if _, err := rm.SetReady("pid-guest-000000000000", "ready-guest", true); err != nil {
		t.Fatal(err)
	}
	launch, err := rm.LaunchGame("pid-host-000000000000", "launch-1", rm.Snapshot().Version, "https://yandex.ru/games/app/test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rm.SendChatMessage("pid-guest-000000000000", "привет"); err != nil {
		t.Fatal(err)
	}

	// Новый процесс: поднимаем менеджер и комнату из сохранённых данных.
	restarted := NewManager(time.Hour, 8)
	if n := restarted.RestoreStates(persist.records()); n != 1 {
		t.Fatalf("restored = %d, want 1", n)
	}
	restored, err := restarted.Get(rm.Code())
	if err != nil {
		t.Fatalf("Get restored: %v", err)
	}
	got := restored.Snapshot()

	if got.Code != state.Code || got.GameID == nil || *got.GameID != "245574" {
		t.Fatalf("game lost: %+v", got)
	}
	if got.Launch == nil || got.Launch.LaunchID != launch.Data.(Launch).LaunchID {
		t.Fatalf("launch lost: %+v", got.Launch)
	}
	if len(got.Participants) != 2 {
		t.Fatalf("participants = %d, want 2", len(got.Participants))
	}
	for _, p := range got.Participants {
		if p.Status != StatusLost {
			t.Fatalf("participant %s status = %s, want lost", p.PID, p.Status)
		}
		if p.Ready {
			t.Fatalf("participant %s must not be ready after restart", p.PID)
		}
	}
	if len(got.ChatMessages) != 1 || got.ChatMessages[0].Text != "привет" {
		t.Fatalf("chat lost: %+v", got.ChatMessages)
	}
	if got.Seq < state.Seq {
		t.Fatalf("seq went backwards: %d < %d", got.Seq, state.Seq)
	}

	// Подписка возвращает участника в online и разрешает ready.
	_, _, _, _, cancel, err := restored.Subscribe("pid-host-000000000000", got.Seq)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer cancel()
	after := restored.Snapshot()
	for _, p := range after.Participants {
		if p.PID == "pid-host-000000000000" && p.Status != StatusConnected {
			t.Fatalf("host status = %s, want connected", p.Status)
		}
	}
	if _, err := restored.SetReady("pid-host-000000000000", "ready-after-restart", true); err != nil {
		t.Fatalf("SetReady after restart: %v", err)
	}
}

func TestRestoreSkipsExpiredRoom(t *testing.T) {
	t.Parallel()

	rm, err := NewManager(time.Hour, 8).Create("pid-host-000000000000", "Аня", false)
	if err != nil {
		t.Fatal(err)
	}
	state := rm.Snapshot()
	restarted := NewManager(time.Hour, 8)
	n := restarted.RestoreStates([]StateRecord{{
		State:     state,
		UpdatedAt: time.Now().Add(-2 * time.Hour),
	}})
	if n != 0 {
		t.Fatalf("restored = %d, want 0", n)
	}
	if _, err := restarted.Get(state.Code); err == nil {
		t.Fatal("expired room must not be restored")
	}
}

func TestRestoreKeepsPersistentEmptyRoom(t *testing.T) {
	t.Parallel()

	restarted := NewManager(time.Hour, 8)
	state := State{
		Code:         "ABCD2345",
		Version:      3,
		HostPID:      "pid-host-000000000000",
		CreatedAt:    time.Now().Add(-48 * time.Hour),
		IsPersistent: true,
		Seq:          5,
	}
	n := restarted.RestoreStates([]StateRecord{{
		State:     state,
		UpdatedAt: time.Now().Add(-48 * time.Hour),
	}})
	if n != 1 {
		t.Fatalf("restored = %d, want 1", n)
	}
	got, err := restarted.Get(state.Code)
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsPersistent() || got.IsEmpty() != true {
		t.Fatalf("persistent room lost: persistent=%v empty=%v", got.IsPersistent(), got.IsEmpty())
	}
}

func TestSnapshotCopiesGameTimes(t *testing.T) {
	t.Parallel()

	rm, err := NewManager(time.Hour, 8).Create("pid-host-000000000000", "Аня", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rm.UpdateGameTime("pid-host-000000000000", 10); err != nil {
		t.Fatal(err)
	}
	snap := rm.Snapshot()
	before := snap.Participants[0].GameTimes["default"]
	if _, err := rm.UpdateGameTime("pid-host-000000000000", 5); err != nil {
		t.Fatal(err)
	}
	after := snap.Participants[0].GameTimes["default"]
	if before != after {
		t.Fatalf("snapshot shares GameTimes map: %d -> %d", before, after)
	}
}

func TestSnapshotConcurrentWithGameTime(t *testing.T) {
	t.Parallel()

	rm, err := NewManager(time.Hour, 8).Create("pid-host-000000000000", "Аня", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rm.Join("pid-guest-000000000000", "Боря"); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		defer close(done)
		for i := 0; i < 200; i++ {
			_, _ = rm.UpdateGameTime("pid-host-000000000000", 3)
		}
	}()
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
				state := rm.Snapshot()
				for _, p := range state.Participants {
					_ = p.GameTimes
				}
			}
		}
	}()
	wg.Wait()
}

func TestManagerDeleteRemovesPersistedState(t *testing.T) {
	t.Parallel()

	persist := newMemPersister()
	mgr := NewManager(time.Hour, 8)
	mgr.SetPersister(persist)
	rm, err := mgr.Create("pid-host-000000000000", "Аня", false)
	if err != nil {
		t.Fatal(err)
	}
	mgr.Delete(rm.Code())

	persist.mu.Lock()
	defer persist.mu.Unlock()
	if _, ok := persist.states[rm.Code()]; ok {
		t.Fatal("state must be deleted from persister")
	}
	if len(persist.deleted) != 1 || persist.deleted[0] != rm.Code() {
		t.Fatalf("deleted = %v", persist.deleted)
	}
}
