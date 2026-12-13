package db

import (
	"testing"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
)

func TestAuthAccountsAndSessionsPersist(t *testing.T) {
	t.Parallel()

	store, err := New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Now()
	account := auth.Account{
		ID:        "1000034426",
		Login:     "ivan",
		Name:      "Иван",
		AvatarURL: "https://avatars.yandex.net/get-yapic/1/islands-200",
		CreatedAt: now,
	}
	if err := store.SaveAccount(account); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.GetAccount(account.ID)
	if err != nil || !ok {
		t.Fatalf("GetAccount = %+v, %v, %v", got, ok, err)
	}
	if got.Login != "ivan" || got.AvatarURL != account.AvatarURL {
		t.Fatalf("account mismatch: %+v", got)
	}

	session := auth.Session{ID: "token-123", AccountID: account.ID, ExpiresAt: now.Add(time.Hour)}
	if err := store.SaveSession(session); err != nil {
		t.Fatal(err)
	}
	stored, ok, err := store.GetSession(session.ID)
	if err != nil || !ok {
		t.Fatalf("GetSession = %+v, %v, %v", stored, ok, err)
	}
	if stored.AccountID != account.ID || !stored.ExpiresAt.Equal(session.ExpiresAt) {
		t.Fatalf("session mismatch: %+v", stored)
	}

	accounts, err := store.ListAccounts()
	if err != nil || len(accounts) != 1 {
		t.Fatalf("ListAccounts = %+v, %v", accounts, err)
	}
	sessions, err := store.ListSessions()
	if err != nil || len(sessions) != 1 {
		t.Fatalf("ListSessions = %+v, %v", sessions, err)
	}

	if err := store.DeleteSession(session.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := store.GetSession(session.ID); err != nil || ok {
		t.Fatalf("session still exists: %v, %v", ok, err)
	}
}

func TestDeleteExpiredSessions(t *testing.T) {
	t.Parallel()

	store, err := New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	now := time.Now()
	if err := store.SaveSession(auth.Session{ID: "old", AccountID: "1", ExpiresAt: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveSession(auth.Session{ID: "new", AccountID: "1", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteExpiredSessions(now); err != nil {
		t.Fatal(err)
	}
	sessions, err := store.ListSessions()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || sessions[0].ID != "new" {
		t.Fatalf("sessions = %+v", sessions)
	}
}
