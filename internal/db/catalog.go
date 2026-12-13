package db

import (
	"database/sql"
	"errors"
	"time"
)

// SaveCatalogSnapshot сохраняет последний распарсенный каталог.
// При рестарте он подставляется до первого сетевого refresh.
func (s *Store) SaveCatalogSnapshot(payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	_, err := s.db.Exec(
		`INSERT INTO catalog_snapshot (id, payload, updated_at) VALUES (1, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET payload=excluded.payload, updated_at=excluded.updated_at`,
		string(payload), time.Now(),
	)
	return err
}

// LoadCatalogSnapshot возвращает nil, если снимка ещё нет.
func (s *Store) LoadCatalogSnapshot() ([]byte, error) {
	var payload string
	err := s.db.QueryRow(`SELECT payload FROM catalog_snapshot WHERE id = 1`).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return []byte(payload), nil
}
