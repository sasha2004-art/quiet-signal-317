package catalog

import "testing"

func TestCatalog(t *testing.T) {
	t.Parallel()
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	games := c.Games()
	if len(games) < 3 {
		t.Fatalf("games = %d, want >= 3", len(games))
	}
	for _, game := range games {
		if game.ID == "" || game.LaunchURL == "" || game.Title == "" {
			t.Fatalf("invalid game: %+v", game)
		}
		if _, ok := c.Get(game.ID); !ok {
			t.Fatalf("Get(%q) not found", game.ID)
		}
	}
	if _, ok := c.Get("nope"); ok {
		t.Fatal("unexpected game")
	}
}
