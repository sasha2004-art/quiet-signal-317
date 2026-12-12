package catalog

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

//go:embed games.json
var gamesJSON embed.FS

// Game — карточка игры, контракт с web/src/api/types.ts.
type Game struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	CoverURL    string   `json:"coverUrl,omitempty"`
	LaunchURL   string   `json:"launchUrl"`
}

// Source отдаёт свежий снимок каталога. Реализации обязаны уважать ctx.
type Source interface {
	Games(ctx context.Context) ([]Game, error)
	Name() string
}

// Catalog — потокобезопасный каталог: встроенный snapshot плюс опциональный
// внешний источник. Источник не вызывается под мьютексом: сначала загружаем
// снимок, потом атомарно подменяем.
type Catalog struct {
	mu         sync.RWMutex
	games      []Game
	byID       map[string]Game
	source     Source
	sourceName string

	refreshMu   sync.Mutex
	lastRefresh time.Time
	lastErr     error
}

// New загружает встроенный snapshot (internal/catalog/games.json).
func New() (*Catalog, error) {
	raw, err := gamesJSON.ReadFile("games.json")
	if err != nil {
		return nil, fmt.Errorf("read games.json: %w", err)
	}
	var games []Game
	if err := json.Unmarshal(raw, &games); err != nil {
		return nil, fmt.Errorf("parse games.json: %w", err)
	}
	return newCatalog(games)
}

func newCatalog(games []Game) (*Catalog, error) {
	byID, err := indexGames(games)
	if err != nil {
		return nil, err
	}
	return &Catalog{
		games:      games,
		byID:       byID,
		sourceName: "static",
	}, nil
}

func indexGames(games []Game) (map[string]Game, error) {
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
	return byID, nil
}

// Games возвращает копию текущего снимка; безопасно для конкурентных чтений.
func (c *Catalog) Games() []Game {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Game, len(c.games))
	copy(out, c.games)
	return out
}

func (c *Catalog) Get(id string) (Game, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	game, ok := c.byID[id]
	return game, ok
}

// EnableSource включает внешний источник. До первого Refresh продолжает
// действовать встроенный snapshot, поэтому демо не зависит от сети.
func (c *Catalog) EnableSource(src Source) {
	if src == nil {
		return
	}
	c.mu.Lock()
	c.source = src
	c.sourceName = src.Name()
	c.mu.Unlock()
}

// Refresh загружает снимок из источника и атомарно подменяет каталог.
// При ошибке предыдущий снимок сохраняется.
func (c *Catalog) Refresh(ctx context.Context) error {
	c.mu.RLock()
	src := c.source
	c.mu.RUnlock()
	if src == nil {
		return nil
	}

	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	games, err := src.Games(ctx)
	if err != nil {
		c.mu.Lock()
		c.lastErr = err
		c.mu.Unlock()
		return err
	}
	byID, err := indexGames(games)
	if err != nil {
		c.mu.Lock()
		c.lastErr = err
		c.mu.Unlock()
		return err
	}

	c.mu.Lock()
	// byID — объединение всех когда-либо увиденных игр: активная комната
	// должна суметь дозапустить игру, даже если она выпала из топ-N
	// после очередного refresh. games остаётся текущей витриной.
	known := make(map[string]Game, len(c.byID)+len(byID))
	for id, game := range c.byID {
		known[id] = game
	}
	for id, game := range byID {
		known[id] = game
	}
	c.games = games
	c.byID = known
	c.lastRefresh = time.Now()
	c.lastErr = nil
	c.mu.Unlock()
	return nil
}

// Stats отдаёт состояние каталога для /api/healthz и логов.
func (c *Catalog) Stats() (games int, source string, lastRefresh time.Time, lastErr error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.games), c.sourceName, c.lastRefresh, c.lastErr
}
