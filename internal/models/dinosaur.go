package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Dinosaur struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Species        string `json:"species"`
	FoodPreference string `json:"food_preference"`
	CageID         *int   `json:"cage_id,omitempty"`
}

type DinosaurFilter struct {
	Species string
}

func (s *DBStore) GetDinosaur(ctx context.Context, id int) (Dinosaur, error) {
	return s.getDinosaur(ctx, s.db, id)
}

func (s *DBStore) getDinosaur(ctx context.Context, q dbtx, id int) (Dinosaur, error) {
	var dinosaur Dinosaur

	if err := q.QueryRowContext(ctx, `SELECT d.id, d.name, species.name, species.diet, dc.cage_id FROM dinosaurs d JOIN species ON (d.species_id = species.id) LEFT JOIN dinosaurs_in_cages dc ON (d.id = dc.dinosaur_id) WHERE d.id = ?`, id).Scan(&dinosaur.ID, &dinosaur.Name, &dinosaur.Species, &dinosaur.FoodPreference, &dinosaur.CageID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Dinosaur{}, ErrNotFound
		}

		return Dinosaur{}, err
	}

	return dinosaur, nil
}

func (s *DBStore) GetDinosaurs(ctx context.Context) ([]Dinosaur, error) {
	return s.GetDinosaursFiltered(ctx, DinosaurFilter{})
}

func (s *DBStore) GetDinosaursFiltered(ctx context.Context, filter DinosaurFilter) ([]Dinosaur, error) {
	return s.getDinosaurs(ctx, s.db, filter)
}

func (s *DBStore) getDinosaurs(ctx context.Context, q dbtx, filter DinosaurFilter) ([]Dinosaur, error) {
	query := `SELECT d.id, d.name, species.name, species.diet, dc.cage_id FROM dinosaurs d JOIN species ON (d.species_id = species.id) LEFT JOIN dinosaurs_in_cages dc ON (d.id = dc.dinosaur_id)`
	var args []any
	if filter.Species != "" {
		query += ` WHERE lower(species.name) = ?`
		args = append(args, strings.ToLower(filter.Species))
	}
	query += ` ORDER BY d.id ASC`

	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dinosaurs []Dinosaur

	for rows.Next() {
		var d Dinosaur
		if err := rows.Scan(&d.ID, &d.Name, &d.Species, &d.FoodPreference, &d.CageID); err != nil {
			return nil, err
		}
		dinosaurs = append(dinosaurs, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dinosaurs, nil
}

func (s *DBStore) AddDinosaur(ctx context.Context, dinosaur Dinosaur) (Dinosaur, error) {
	return s.addDinosaur(ctx, s.db, dinosaur)
}

func (s *DBStore) addDinosaur(ctx context.Context, q dbtx, dinosaur Dinosaur) (Dinosaur, error) {
	dinosaur.Name = strings.TrimSpace(dinosaur.Name)
	dinosaur.Species = strings.TrimSpace(dinosaur.Species)
	if dinosaur.Name == "" {
		return Dinosaur{}, fmt.Errorf("%w: dinosaur name is required", ErrInvalid)
	}

	speciesID, _, err := s.lookupSpecies(ctx, q, dinosaur.Species)
	if err != nil {
		return Dinosaur{}, err
	}
	res, err := q.ExecContext(ctx, `INSERT INTO dinosaurs (name, species_id) VALUES (?, ?)`, dinosaur.Name, speciesID)
	if err != nil {
		return Dinosaur{}, err
	}
	var id int64
	if id, err = res.LastInsertId(); err != nil {
		return Dinosaur{}, err
	}

	return s.getDinosaur(ctx, q, int(id))
}

func (s *DBStore) UpdateDinosaur(ctx context.Context, dinosaur Dinosaur) (Dinosaur, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Dinosaur{}, err
	}
	defer tx.Rollback()

	updated, err := s.updateDinosaur(ctx, tx, dinosaur)
	if err != nil {
		return Dinosaur{}, err
	}

	return updated, tx.Commit()
}

func (s *DBStore) updateDinosaur(ctx context.Context, q dbtx, dinosaur Dinosaur) (Dinosaur, error) {
	dinosaur.Name = strings.TrimSpace(dinosaur.Name)
	dinosaur.Species = strings.TrimSpace(dinosaur.Species)
	if dinosaur.Name == "" {
		return Dinosaur{}, fmt.Errorf("%w: dinosaur name is required", ErrInvalid)
	}

	speciesID, diet, err := s.lookupSpecies(ctx, q, dinosaur.Species)
	if err != nil {
		return Dinosaur{}, err
	}
	if dinosaur.CageID != nil {
		cage, err := s.getCage(ctx, q, *dinosaur.CageID)
		if err != nil {
			return Dinosaur{}, err
		}
		candidate := dinosaur
		candidate.FoodPreference = diet
		if err := validateDinosaurFitsCage(cage, candidate); err != nil {
			return Dinosaur{}, err
		}
	}
	res, err := q.ExecContext(ctx, `UPDATE dinosaurs SET name = ?, species_id = ? WHERE id = ?`, dinosaur.Name, speciesID, dinosaur.ID)
	if err != nil {
		return Dinosaur{}, fmt.Errorf("updating dinosaur error: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return Dinosaur{}, fmt.Errorf("rows affected error: %w", err)
	}
	if rowsAffected == 0 {
		return Dinosaur{}, ErrNotFound
	}

	updated, err := s.getDinosaur(ctx, q, dinosaur.ID)
	if err != nil {
		return Dinosaur{}, fmt.Errorf("getting dinosaur error: %w", err)
	}

	return updated, nil
}

func (s *DBStore) lookupSpecies(ctx context.Context, q dbtx, species string) (int64, string, error) {
	species = strings.TrimSpace(species)
	row := q.QueryRowContext(ctx, `SELECT id, diet FROM species WHERE lower(name) = ?`, strings.ToLower(species))
	var speciesID int64
	var diet string
	if err := row.Scan(&speciesID, &diet); err != nil {
		return 0, "", fmt.Errorf("%w: unknown species %s", ErrInvalid, species)
	}

	return speciesID, diet, nil
}

func (s *DBStore) DeleteDinosaur(ctx context.Context, id int) error {
	return s.deleteDinosaur(ctx, s.db, id)
}

func (s *DBStore) deleteDinosaur(ctx context.Context, q dbtx, id int) error {
	res, err := q.ExecContext(ctx, `DELETE FROM dinosaurs WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
