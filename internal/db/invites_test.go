package db

import (
	"testing"
	"time"
)

func TestInvitesDismissAndAccept(t *testing.T) {
	t.Parallel()

	store, err := New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	inv := &Invite{
		ID:         "inv-1",
		RoomCode:   "ABCD2345",
		FromPID:    "pid-host-000000000000",
		FromName:   "Аня",
		ToUsername: "Ivan",
		Status:     "pending",
		CreatedAt:  time.Now(),
	}
	if err := store.SaveInvite(inv); err != nil {
		t.Fatal(err)
	}

	// Чужой пользователь не может закрыть инвайт.
	ok, err := store.DismissInviteForUser(inv.ID, "petr")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("invite dismissed by wrong user")
	}

	ok, err = store.DismissInviteForUser(inv.ID, "IVAN")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("invite not dismissed by recipient")
	}
	pending, err := store.GetPendingInvites("ivan")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending = %+v, want empty", pending)
	}

	second := &Invite{
		ID:         "inv-2",
		RoomCode:   "WXYZ2345",
		FromPID:    "pid-host-000000000000",
		FromName:   "Аня",
		ToUsername: "ivan",
		Status:     "pending",
		CreatedAt:  time.Now(),
	}
	if err := store.SaveInvite(second); err != nil {
		t.Fatal(err)
	}
	if err := store.AcceptInvitesForRoom("ivan", "wxyz2345"); err != nil {
		t.Fatal(err)
	}
	pending, err = store.GetPendingInvites("ivan")
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending after accept = %+v, want empty", pending)
	}
}
