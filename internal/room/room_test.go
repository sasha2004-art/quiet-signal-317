package room

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSanitizeName(t *testing.T) {
	t.Parallel()

	got, err := SanitizeName("  Аня \n")
	if err != nil || got != "Аня" {
		t.Fatalf("got %q, err %v", got, err)
	}
	if _, err := SanitizeName("   "); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("empty name err = %v", err)
	}
	long := strings.Repeat("а", 25)
	if _, err := SanitizeName(long); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("long name err = %v", err)
	}
}

func TestJoinAndCapacity(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 2, false, time.Now)

	state, err := r.Join("p2", "Боря")
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Participants) != 2 {
		t.Fatalf("participants = %d, want 2", len(state.Participants))
	}

	// повторный join с тем же pid не создаёт дубликат
	state, err = r.Join("p2", "Боря")
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Participants) != 2 {
		t.Fatalf("duplicate join -> %d participants", len(state.Participants))
	}

	if _, err := r.Join("p3", "Вера"); !errors.Is(err, ErrRoomFull) {
		t.Fatalf("err = %v, want ErrRoomFull", err)
	}
}

func TestChangeGameOnlyHostAndResetsReady(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	_, _ = r.Join("p2", "Боря")
	_, _ = r.SetReady("p1", "r1", true)
	_, _ = r.SetReady("p2", "r2", true)

	v := r.Snapshot().Version
	if _, err := r.ChangeGame("p2", "g1", "dark-lands", v); !errors.Is(err, ErrNotHost) {
		t.Fatalf("guest change err = %v", err)
	}

	res, err := r.ChangeGame("p1", "g2", "dark-lands", v)
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != v+1 {
		t.Fatalf("version = %d, want %d", res.Version, v+1)
	}
	state := r.Snapshot()
	if state.GameID == nil || *state.GameID != "dark-lands" {
		t.Fatalf("game = %v", state.GameID)
	}
	for _, p := range state.Participants {
		if p.Ready {
			t.Fatalf("%s still ready after game change", p.PID)
		}
	}

	if _, err := r.ChangeGame("p1", "g3", "other", v); !errors.Is(err, ErrStaleVersion) {
		t.Fatalf("stale err = %v", err)
	}
}

func TestReadyIdempotency(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)

	first, err := r.SetReady("p1", "cmd-ready", true)
	if err != nil {
		t.Fatal(err)
	}
	v := first.Version

	for i := 0; i < 99; i++ {
		res, err := r.SetReady("p1", "cmd-ready", true)
		if err != nil {
			t.Fatal(err)
		}
		if res.Version != v {
			t.Fatalf("duplicate changed version: %d -> %d", v, res.Version)
		}
	}
	if got := r.Snapshot().Version; got != v {
		t.Fatalf("version = %d, want %d", got, v)
	}

	dups := 0
	for _, ev := range r.LastEvents(1000) {
		if ev.Type == EventDuplicateIgnored {
			dups++
		}
	}
	if dups != 99 {
		t.Fatalf("duplicate events = %d, want 99", dups)
	}
}

func TestLaunchRulesAndIdempotency(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	_, _ = r.Join("p2", "Боря")
	r.mu.Lock()
	r.gameID = "dark-lands"
	r.version++
	r.mu.Unlock()

	s := r.Snapshot()
	if _, err := r.LaunchGame("p1", "l1", s.Version, "https://example.test/game"); !errors.Is(err, ErrNotAllReady) {
		t.Fatalf("not ready err = %v", err)
	}

	_, _ = r.SetReady("p1", "r1", true)
	_, _ = r.SetReady("p2", "r2", true)
	s = r.Snapshot()
	res, err := r.LaunchGame("p1", "l2", s.Version, "https://example.test/game")
	if err != nil {
		t.Fatal(err)
	}
	launch, ok := res.Data.(Launch)
	if !ok || launch.LaunchID == "" || launch.GameURL == "" {
		t.Fatalf("bad launch result: %#v", res.Data)
	}

	// повтор того же commandId — тот же launch
	dup, err := r.LaunchGame("p1", "l2", s.Version, "https://example.test/game")
	if err != nil {
		t.Fatal(err)
	}
	if dup.Data.(Launch).LaunchID != launch.LaunchID {
		t.Fatal("duplicate command created new launch")
	}

	// новая команда при том же состоянии — существующий launch, без новой вкладки
	same, err := r.LaunchGame("p1", "l3", r.Snapshot().Version, "https://example.test/game")
	if err != nil {
		t.Fatal(err)
	}
	if same.Data.(Launch).LaunchID != launch.LaunchID {
		t.Fatal("second launch with same version must return existing launch")
	}
}

func TestHostKickConnectedAndLost(t *testing.T) {
	t.Parallel()

	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	_, _, _, ch, cancel, err := r.Subscribe("p2", r.Snapshot().Seq)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()

	if err := r.Kick("p2", "p1"); !errors.Is(err, ErrNotHost) {
		t.Fatalf("non-host kick = %v, want ErrNotHost", err)
	}
	if err := r.Kick("p1", "p1"); !errors.Is(err, ErrCannotKickSelf) {
		t.Fatalf("self kick = %v, want ErrCannotKickSelf", err)
	}

	// Connected-участник сначала получает participant_left, потом поток закрывается.
	if err := r.Kick("p1", "p2"); err != nil {
		t.Fatalf("kick connected: %v", err)
	}
	select {
	case ev, open := <-ch:
		if !open {
			t.Fatal("stream closed before participant_left")
		}
		if ev.Type != EventParticipantLeft {
			t.Fatalf("event = %s, want participant_left", ev.Type)
		}
		var payload struct {
			PID    string `json:"pid"`
			Reason string `json:"reason"`
		}
		if err := json.Unmarshal(ev.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.PID != "p2" || payload.Reason != "removed_by_host" {
			t.Fatalf("payload = %+v", payload)
		}
	case <-time.After(time.Second):
		t.Fatal("no participant_left for kicked participant")
	}
	if _, open := <-ch; open {
		t.Fatal("kicked participant stream is still open")
	}

	state := r.Snapshot()
	if len(state.Participants) != 1 || state.Participants[0].PID != "p1" {
		t.Fatalf("participants = %+v", state.Participants)
	}
	// Повторный kick идемпотентен.
	if err := r.Kick("p1", "p2"); err != nil {
		t.Fatalf("second kick: %v", err)
	}

	// Lost-место освобождается тем же вызовом.
	if _, err := r.Join("p3", "Вера"); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	r.byPID["p3"].Status = StatusLost
	r.mu.Unlock()
	if err := r.Kick("p1", "p3"); err != nil {
		t.Fatalf("kick lost: %v", err)
	}
	if got := len(r.Snapshot().Participants); got != 1 {
		t.Fatalf("participants after lost kick = %d, want 1", got)
	}
}

func TestHostCanTransferHost(t *testing.T) {
	t.Parallel()

	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	_, _, _, ch, cancel, err := r.Subscribe("p2", r.Snapshot().Seq)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()

	if err := r.TransferHost("p2", "p1"); !errors.Is(err, ErrNotHost) {
		t.Fatalf("non-host transfer = %v, want ErrNotHost", err)
	}

	before := r.Snapshot().Version
	if err := r.TransferHost("p1", "p2"); err != nil {
		t.Fatalf("transfer: %v", err)
	}
	state := r.Snapshot()
	if state.HostPID != "p2" {
		t.Fatalf("host = %q, want p2", state.HostPID)
	}
	if state.Version != before+1 {
		t.Fatalf("version = %d, want %d", state.Version, before+1)
	}
	select {
	case ev := <-ch:
		if ev.Type != EventHostChanged {
			t.Fatalf("event = %s, want host_changed", ev.Type)
		}
		var payload struct {
			HostPID     string `json:"hostPid"`
			PrevHostPID string `json:"prevHostPid"`
		}
		if err := json.Unmarshal(ev.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if payload.HostPID != "p2" || payload.PrevHostPID != "p1" {
			t.Fatalf("payload = %+v", payload)
		}
	case <-time.After(time.Second):
		t.Fatal("no host_changed event")
	}

	// Повторная передача самому себе — no-op без роста версии.
	before = r.Snapshot().Version
	if err := r.TransferHost("p2", "p2"); err != nil {
		t.Fatalf("self transfer: %v", err)
	}
	if got := r.Snapshot().Version; got != before {
		t.Fatalf("self transfer changed version: %d -> %d", before, got)
	}

	// Lost-участнику роль не передаётся.
	if _, err := r.Join("p3", "Вера"); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	r.byPID["p3"].Status = StatusLost
	r.mu.Unlock()
	if err := r.TransferHost("p2", "p3"); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("transfer to lost = %v, want ErrNotConnected", err)
	}
}

func TestVoteDoesNotBumpVersionAndSurvivesGameChangeAndLaunch(t *testing.T) {
	t.Parallel()

	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	before := r.Snapshot().Version
	if _, err := r.Vote("p2", "vote-1", "game-1"); err != nil {
		t.Fatal(err)
	}
	state := r.Snapshot()
	if state.Version != before {
		t.Fatalf("vote bumped version: %d -> %d", before, state.Version)
	}

	voteOf := func(pid string) string {
		for _, p := range r.Snapshot().Participants {
			if p.PID == pid {
				return p.Vote
			}
		}
		return ""
	}
	if vote := voteOf("p2"); vote != "game-1" {
		t.Fatalf("guest vote = %q, want game-1", vote)
	}

	// Хост пролистывает карточки: смена игры не должна стирать голоса.
	if _, err := r.ChangeGame("p1", "game-change", "game-2", r.Snapshot().Version); err != nil {
		t.Fatal(err)
	}
	if vote := voteOf("p2"); vote != "game-1" {
		t.Fatalf("vote after game change = %q, want game-1", vote)
	}

	// Запуск игры тоже не трогает голоса.
	for _, pid := range []string{"p1", "p2"} {
		if _, err := r.SetReady(pid, "ready-"+pid, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.LaunchGame("p1", "launch-1", r.Snapshot().Version, "https://example.test/game"); err != nil {
		t.Fatal(err)
	}
	if vote := voteOf("p2"); vote != "game-1" {
		t.Fatalf("vote after launch = %q, want game-1", vote)
	}
}

func TestLaunchMarksEveryoneInGame(t *testing.T) {
	t.Parallel()

	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ChangeGame("p1", "g1", "game-1", r.Snapshot().Version); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetReady("p1", "r1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetReady("p2", "r2", true); err != nil {
		t.Fatal(err)
	}
	if _, err := r.LaunchGame("p1", "l1", r.Snapshot().Version, "https://yandex.ru/games/app/test"); err != nil {
		t.Fatal(err)
	}

	for _, p := range r.Snapshot().Participants {
		if !p.InGame {
			t.Fatalf("participant %s inGame = false, want true after launch", p.PID)
		}
	}
}

func TestChatAndTimerDoNotBumpVersion(t *testing.T) {
	t.Parallel()

	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	before := r.Snapshot().Version

	if _, err := r.SendChatMessage("p2", "привет"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.UpdateGameTime("p2", 3); err != nil {
		t.Fatal(err)
	}
	if got := r.Snapshot().Version; got != before {
		t.Fatalf("version = %d, want %d: chat/timer must not lock state", got, before)
	}
}

func TestHostTransferOnDisconnect(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	r.lostGrace = 20 * time.Millisecond
	_, _ = r.Join("p2", "Боря")

	_, _, _, _, cancelHost, err := r.Subscribe("p1", 0)
	if err != nil {
		t.Fatal(err)
	}
	cancelHost()

	state := waitForHost(t, r, "p2")
	var host *Participant
	for i := range state.Participants {
		if state.Participants[i].PID == "p1" {
			host = &state.Participants[i]
		}
	}
	if host == nil || host.Status != StatusLost || host.Ready {
		t.Fatalf("lost host state = %#v", host)
	}

	// Переподключение возвращает connected и не забирает роль назад.
	_, _, _, ch, cancel, err := r.Subscribe("p1", state.Seq)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	select {
	case ev := <-ch:
		if ev.Type != EventStatusChanged {
			t.Fatalf("first event = %s, want status_changed", ev.Type)
		}
	default:
		t.Fatal("no reconnect event")
	}
	if got := r.Snapshot().HostPID; got != "p2" {
		t.Fatalf("host after reconnect = %q, want p2", got)
	}
}

func TestReconnectWithinGraceKeepsHost(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	r.lostGrace = 200 * time.Millisecond
	_, _ = r.Join("p2", "Боря")

	_, _, _, _, cancel, err := r.Subscribe("p1", 0)
	if err != nil {
		t.Fatal(err)
	}
	cancel()

	// F5: новая страница подключается почти сразу.
	time.Sleep(20 * time.Millisecond)
	_, _, _, _, cancelAgain, err := r.Subscribe("p1", r.Snapshot().Seq)
	if err != nil {
		t.Fatal(err)
	}
	defer cancelAgain()

	time.Sleep(300 * time.Millisecond)
	state := r.Snapshot()
	if state.HostPID != "p1" {
		t.Fatalf("host after F5 = %q, want p1", state.HostPID)
	}
	for _, p := range state.Participants {
		if p.PID == "p1" && p.Status != StatusConnected {
			t.Fatalf("host status = %s", p.Status)
		}
	}
}

func waitForHost(t *testing.T, r *Room, want string) State {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	var state State
	for time.Now().Before(deadline) {
		state = r.Snapshot()
		if state.HostPID == want {
			return state
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("host never became %q, last = %q", want, state.HostPID)
	return state
}

func TestChangeGameClearsLaunch(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	_, _ = r.Join("p2", "Боря")

	initial := r.Snapshot().Version
	if _, err := r.ChangeGame("p1", "g1", "dark-lands", initial); err != nil {
		t.Fatal(err)
	}
	_, _ = r.SetReady("p1", "r1", true)
	_, _ = r.SetReady("p2", "r2", true)

	v := r.Snapshot().Version
	if _, err := r.LaunchGame("p1", "l1", v, "https://example.test/game"); err != nil {
		t.Fatal(err)
	}
	if r.Snapshot().Launch == nil {
		t.Fatal("launch not set")
	}

	v = r.Snapshot().Version
	if _, err := r.ChangeGame("p1", "g2", "battle-arena", v); err != nil {
		t.Fatal(err)
	}
	state := r.Snapshot()
	if state.Launch != nil {
		t.Fatalf("launch must be cleared on game change, got %+v", state.Launch)
	}
	for _, p := range state.Participants {
		if p.Ready {
			t.Fatalf("%s still ready", p.PID)
		}
	}
}

func TestReplayWindow(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)

	for i := 0; i < 300; i++ {
		_, err := r.SetReady("p1", "cmd-"+string(rune('A'+i%26))+"-"+itoa(i), i%2 == 0)
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(r.LastEvents(1000)) != 256 {
		t.Fatalf("journal = %d, want 256", len(r.LastEvents(1000)))
	}

	seq := r.Snapshot().Seq
	_, events, reset, _, cancel, err := r.Subscribe("p1", seq-10)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	if reset {
		t.Fatal("recent replay must not reset")
	}
	if len(events) != 10 {
		t.Fatalf("replayed = %d, want 10", len(events))
	}

	_, _, reset, _, cancel2, err := r.Subscribe("p1", 1)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel2()
	if !reset {
		t.Fatal("old replay must reset")
	}
}

func TestLeaveLastParticipant(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	empty, err := r.Leave("p1")
	if err != nil {
		t.Fatal(err)
	}
	if !empty || !r.IsEmpty() {
		t.Fatal("room should be empty")
	}
}

func TestAvatarsInSnapshotAndUpdate(t *testing.T) {
	t.Parallel()
	r := newRoomWithAvatar("TESTCODE", "p1", "Аня", "https://cdn/anya.png", 8, false, time.Now)
	state := r.Snapshot()
	if got := state.Participants[0].AvatarURL; got != "https://cdn/anya.png" {
		t.Fatalf("host avatar = %q", got)
	}

	state, err := r.JoinWithAvatar("p2", "Боря", "https://cdn/borya.png")
	if err != nil {
		t.Fatal(err)
	}
	if got := state.Participants[1].AvatarURL; got != "https://cdn/borya.png" {
		t.Fatalf("guest avatar = %q", got)
	}

	before := state.Version
	state, err = r.JoinWithAvatar("p2", "Боря", "https://cdn/borya-2.png")
	if err != nil {
		t.Fatal(err)
	}
	if state.Version != before+1 {
		t.Fatalf("version = %d, want %d", state.Version, before+1)
	}
	if got := state.Participants[1].AvatarURL; got != "https://cdn/borya-2.png" {
		t.Fatalf("updated avatar = %q", got)
	}
}

func TestLaunchIgnoresLostParticipants(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Join("p3", "Вера"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ChangeGame("p1", "g1", "dark-lands", r.Snapshot().Version); err != nil {
		t.Fatal(err)
	}

	// Боря закрыл вкладку: его готовность больше не блокирует запуск.
	r.mu.Lock()
	r.byPID["p2"].Status = StatusLost
	r.byPID["p2"].Ready = false
	r.mu.Unlock()

	for _, pid := range []string{"p1", "p3"} {
		if _, err := r.SetReady(pid, "ready-"+pid, true); err != nil {
			t.Fatal(err)
		}
	}
	res, err := r.LaunchGame("p1", "launch-1", r.Snapshot().Version, "https://example.test/game")
	if err != nil {
		t.Fatalf("launch without lost participant: %v", err)
	}
	if launch, ok := res.Data.(Launch); !ok || launch.LaunchID == "" {
		t.Fatalf("bad launch result: %#v", res.Data)
	}

	state := r.Snapshot()
	if len(state.Participants) != 3 {
		t.Fatalf("participants = %d, want 3", len(state.Participants))
	}
	for _, p := range state.Participants {
		if p.PID == "p2" {
			if p.InGame {
				t.Fatal("offline participant must not enter game on launch")
			}
			continue
		}
		if !p.InGame {
			t.Fatalf("connected participant %s inGame = false", p.PID)
		}
	}

	// Возврат во время игры: снапшот сразу содержит inGame и приходит game_entered.
	state, _, _, ch, cancel, err := r.Subscribe("p2", state.Seq)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	if !participantInGame(state, "p2") {
		t.Fatal("reconnected participant must be in game")
	}

	seenEntered := false
	for i := 0; i < 2; i++ {
		select {
		case ev := <-ch:
			if ev.Type == EventGameEntered {
				seenEntered = true
			}
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for reconnect events")
		}
	}
	if !seenEntered {
		t.Fatal("game_entered event not broadcast on reconnect")
	}
}

func TestLaunchNeedsTwoConnectedPlayers(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ChangeGame("p1", "g1", "dark-lands", r.Snapshot().Version); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetReady("p1", "r1", true); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	r.byPID["p2"].Status = StatusLost
	r.byPID["p2"].Ready = false
	r.mu.Unlock()

	if _, err := r.LaunchGame("p1", "l1", r.Snapshot().Version, "https://example.test/game"); !errors.Is(err, ErrNotAllReady) {
		t.Fatalf("launch with one connected player = %v, want ErrNotAllReady", err)
	}
}

func TestJoinDuringLaunchStartsInGame(t *testing.T) {
	t.Parallel()
	r := newRoom("TESTCODE", "p1", "Аня", 8, false, time.Now)
	if _, err := r.Join("p2", "Боря"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ChangeGame("p1", "g1", "dark-lands", r.Snapshot().Version); err != nil {
		t.Fatal(err)
	}
	for _, pid := range []string{"p1", "p2"} {
		if _, err := r.SetReady(pid, "ready-"+pid, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.LaunchGame("p1", "l1", r.Snapshot().Version, "https://example.test/game"); err != nil {
		t.Fatal(err)
	}

	state, err := r.Join("p3", "Вера")
	if err != nil {
		t.Fatal(err)
	}
	if !participantInGame(state, "p3") {
		t.Fatal("participant joined during launch must be in game")
	}
}

func participantInGame(state State, pid string) bool {
	for _, p := range state.Participants {
		if p.PID == pid {
			return p.InGame
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
