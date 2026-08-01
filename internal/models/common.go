package models

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	_ "modernc.org/sqlite"
)

type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type DBStore struct {
	db *sql.DB
}

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid input")
)

func open(path string, configure func(*sql.DB)) (*DBStore, error) {
	// PRAGMA is per-connection, and database/sql pools multiple physical
	// connections, so setting it via a one-off Exec only affects whichever
	// connection happens to run it. Setting it via the DSN applies it to
	// every connection the pool opens.
	dsn := path + "?_pragma=foreign_keys(1)"
	if strings.Contains(path, "?") {
		dsn = path + "&_pragma=foreign_keys(1)"
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	if configure != nil {
		configure(db)
	}

	store := &DBStore{db: db}
	if err := store.init(context.Background()); err != nil {
		db.Close()

		return nil, err
	}

	return store, nil
}

func Open(path string) (*DBStore, error) {
	return open(path, nil)
}

func OpenTest() (*DBStore, error) {
	return open(":memory:", func(db *sql.DB) {
		db.SetMaxOpenConns(1)
	})
}

func (s *DBStore) init(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS species (id integer NOT NULL PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, diet TEXT NOT NULL CHECK (diet IN ('herbivore', 'carnivore')))`,
		`CREATE TABLE IF NOT EXISTS dinosaurs (id integer NOT NULL PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL CHECK (length(trim(name)) > 0), species_id integer NOT NULL REFERENCES species(id))`,
		`CREATE TABLE IF NOT EXISTS cages (id integer NOT NULL PRIMARY KEY AUTOINCREMENT, power_status TEXT CHECK (power_status IN ('ACTIVE', 'DOWN')) NOT NULL DEFAULT 'DOWN', maximum_capacity integer NOT NULL DEFAULT 1)`,
		`CREATE TABLE IF NOT EXISTS dinosaurs_in_cages (cage_id integer NOT NULL, dinosaur_id integer NOT NULL UNIQUE, PRIMARY KEY (cage_id, dinosaur_id), CONSTRAINT cage_id_fk FOREIGN KEY (cage_id) REFERENCES cages (id), CONSTRAINT dinosaurs_id_fk FOREIGN KEY (dinosaur_id) REFERENCES dinosaurs (id) ON DELETE CASCADE)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS dinosaurs_in_cages_dinosaur_id_unique ON dinosaurs_in_cages (dinosaur_id)`,
		`INSERT OR IGNORE INTO species (name, diet) VALUES ('Tyrannosaurus','carnivore'),('Velociraptor','carnivore'),('Spinosaurus','carnivore'),('Megalosaurus','carnivore'),('Brachiosaurus','herbivore'),('Stegosaurus','herbivore'),('Ankylosaurus','herbivore'),('Triceratops','herbivore')`,
		`INSERT OR IGNORE INTO dinosaurs (name, species_id) VALUES ('Al', (SELECT id FROM species WHERE name = 'Tyrannosaurus')), ('Bob', (SELECT id FROM species WHERE name = 'Velociraptor')), ('Stewart', (SELECT id FROM species WHERE name = 'Spinosaurus')), ('Ralph', (SELECT id FROM species WHERE name = 'Megalosaurus')),
	('Ernie', (SELECT id FROM species WHERE name = 'Brachiosaurus')), ('Harvey', (SELECT id FROM species WHERE name = 'Stegosaurus')), ('Mike', (SELECT id FROM species WHERE name = 'Ankylosaurus')), ('Harold', (SELECT id FROM species WHERE name = 'Triceratops'))`,
		`INSERT OR IGNORE INTO cages (power_status, maximum_capacity) VALUES ('ACTIVE', 1), ('ACTIVE', 5), ('DOWN', 5)`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
