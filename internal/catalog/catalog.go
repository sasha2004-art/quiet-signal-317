package catalog

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed games.json
var gamesJSON embed.FS

type Game struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	CoverURL    string   `json:"coverUrl,omitempty"`
	LaunchURL   string   `json:"launchUrl"`
}

type Catalog struct {
	games []Game
	byID  map[string]Game
}

func New() (*Catalog, error) {
	raw, err := gamesJSON.ReadFile("games.json")
	if err != nil {
		return nil, fmt.Errorf("read games.json: %w", err)
	}
	var games []Game
	if err := json.Unmarshal(raw, &games); err != nil {
		return nil, fmt.Errorf("parse games.json: %w", err)
	}
	if len(games) == 0 {
		return nil, fmt.Errorf("catalog is empty")
	}
	byID := make(map[string]Game, len(games))
	for _, game := range games {
		if game.ID == "" || game.Title == "" || game.LaunchURL == "" {
			return nil, fmt.Errorf("invalid game entry: %+v", game)
		}
		if _, exists := byID[game.ID]; exists {
			return nil, fmt.Errorf("duplicate game id %q", game.ID)
		}
		byID[game.ID] = game
	}
	return &Catalog{games: games, byID: byID}, nil
}

func (c *Catalog) Games() []Game {
	out := make([]Game, len(c.games))
	copy(out, c.games)
	return out
}

func (c *Catalog) Get(id string) (Game, bool) {
	game, ok := c.byID[id]
	return game, ok
}
