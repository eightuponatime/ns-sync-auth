package storage

import (
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteKeyStore struct {
	db *sql.DB
}

func NewSQLiteKeyStore(dbPath string) (*SQLiteKeyStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	store := &SQLiteKeyStore{db: db}
	if err := store.initDatabase(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *SQLiteKeyStore) initDatabase() error {
	query := `
    CREATE TABLE IF NOT EXISTS client_keys (
        client_id TEXT PRIMARY KEY,
        key_data BLOB NOT NULL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    )`

	_, err := s.db.Exec(query)
	return err
}

func (s *SQLiteKeyStore) GetClientKey(clientID string) ([]byte, error) {
	var key []byte
	err := s.db.QueryRow(
		"SELECT key_data FROM client_keys WHERE client_id = ?",
		clientID,
	).Scan(&key)

	if err == sql.ErrNoRows {
		return nil, errors.New("client not found")
	}

	return key, err
}

func (s *SQLiteKeyStore) AddClient(clientID string, key []byte) error {
	_, err := s.db.Exec(
		"INSERT OR REPLACE INTO client_keys (client_id, key_data) VALUES (?, ?)",
		clientID, key,
	)
	return err
}

func (s *SQLiteKeyStore) ClientExists(clientID string) bool {
	var exists bool
	_ = s.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM client_keys WHERE client_id = ?)",
		clientID,
	).Scan(&exists)
	return exists
}

func (s *SQLiteKeyStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
