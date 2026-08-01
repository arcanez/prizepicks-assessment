package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Cage struct {
	ID              int        `json:"id"`
	PowerStatus     string     `json:"power_status"`
	MaximumCapacity int        `json:"maximum_capacity"`
	Dinosaurs       []Dinosaur `json:"dinosaurs"`
}

type CageFilter struct {
	PowerStatus string
}

func (s *DBStore) GetCage(ctx context.Context, id int) (Cage, error) {
	return s.getCage(ctx, s.db, id)
}

func (s *DBStore) getCage(ctx context.Context, q dbtx, id int) (Cage, error) {
	var cage Cage
	if err := q.QueryRowContext(ctx, `SELECT id, power_status, maximum_capacity FROM cages WHERE id = ?`, id).Scan(&cage.ID, &cage.PowerStatus, &cage.MaximumCapacity); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Cage{}, ErrNotFound
		}

		return Cage{}, err
	}

	rows, err := q.QueryContext(ctx, `SELECT d.id, d.name, species.name, species.diet FROM dinosaurs d JOIN species ON (d.species_id = species.id) JOIN dinosaurs_in_cages dc ON (d.id = dc.dinosaur_id) WHERE dc.cage_id = ?`, id)
	if err != nil {
		return Cage{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var d Dinosaur
		if err := rows.Scan(&d.ID, &d.Name, &d.Species, &d.FoodPreference); err != nil {
			return Cage{}, err
		}
		cage.Dinosaurs = append(cage.Dinosaurs, d)
	}

	if err := rows.Err(); err != nil {
		return Cage{}, err
	}

	return cage, nil
}

func (s *DBStore) GetCages(ctx context.Context) ([]Cage, error) {
	return s.GetCagesFiltered(ctx, CageFilter{})
}

func (s *DBStore) GetCagesFiltered(ctx context.Context, filter CageFilter) ([]Cage, error) {
	return s.getCages(ctx, s.db, filter)
}

func (s *DBStore) getCages(ctx context.Context, q dbtx, filter CageFilter) ([]Cage, error) {
	query := `SELECT id, power_status, maximum_capacity FROM cages`
	var args []any
	if filter.PowerStatus != "" {
		query += ` WHERE power_status = ?`
		args = append(args, filter.PowerStatus)
	}
	query += ` ORDER BY id ASC`

	cageRows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer cageRows.Close()

	var cages []Cage

	for cageRows.Next() {
		var cage Cage
		if err := cageRows.Scan(&cage.ID, &cage.PowerStatus, &cage.MaximumCapacity); err != nil {
			return nil, err
		}
		cage.Dinosaurs = []Dinosaur{}
		cages = append(cages, cage)
	}

	if err := cageRows.Err(); err != nil {
		return nil, err
	}

	for i := range cages {
		rows, err := q.QueryContext(ctx, `SELECT d.id, d.name, species.name, species.diet FROM dinosaurs d JOIN species ON (d.species_id = species.id) JOIN dinosaurs_in_cages dc ON (d.id = dc.dinosaur_id) WHERE dc.cage_id = ?`, cages[i].ID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var d Dinosaur
			if err := rows.Scan(&d.ID, &d.Name, &d.Species, &d.FoodPreference); err != nil {
				return nil, err
			}
			cages[i].Dinosaurs = append(cages[i].Dinosaurs, d)
		}

		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	return cages, nil
}

func (s *DBStore) AddCage(ctx context.Context, cage Cage) (Cage, error) {
	return s.addCage(ctx, s.db, cage)
}

func (s *DBStore) addCage(ctx context.Context, q dbtx, cage Cage) (Cage, error) {
	res, err := q.ExecContext(ctx, `INSERT INTO cages (power_status, maximum_capacity) VALUES (?, ?)`, cage.PowerStatus, cage.MaximumCapacity)
	if err != nil {
		return Cage{}, err
	}
	var id int64
	if id, err = res.LastInsertId(); err != nil {
		return Cage{}, err
	}

	return s.getCage(ctx, q, int(id))
}

func (s *DBStore) UpdateCage(ctx context.Context, id int, cage Cage) (Cage, error) {
	return s.updateCage(ctx, s.db, id, cage)
}

func (s *DBStore) updateCage(ctx context.Context, q dbtx, id int, cage Cage) (Cage, error) {
	current, err := s.getCage(ctx, q, id)
	if err != nil {
		return Cage{}, err
	}
	dinosaurCount := len(current.Dinosaurs)
	if dinosaurCount > 0 && cage.PowerStatus == "DOWN" {
		return Cage{}, fmt.Errorf("%w: unable to update cage power status to DOWN while it contains dinosaurs", ErrConflict)
	}
	if dinosaurCount > cage.MaximumCapacity {
		return Cage{}, fmt.Errorf("%w: unable to set cage maximum capacity to %d while it contains %d dinosaurs", ErrConflict, cage.MaximumCapacity, dinosaurCount)
	}

	res, err := q.ExecContext(ctx, `UPDATE cages SET power_status = ?, maximum_capacity = ? WHERE id = ?`, cage.PowerStatus, cage.MaximumCapacity, id)
	if err != nil {
		return Cage{}, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return Cage{}, err
	}
	if rowsAffected == 0 {
		return Cage{}, ErrNotFound
	}

	return s.getCage(ctx, q, id)
}

func (s *DBStore) DeleteCage(ctx context.Context, id int) error {
	return s.deleteCage(ctx, s.db, id)
}

func (s *DBStore) deleteCage(ctx context.Context, q dbtx, id int) error {
	res, err := q.ExecContext(ctx, `DELETE FROM cages WHERE id = ?`, id)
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

func (s *DBStore) AddDinosaurToCage(ctx context.Context, cageID int, dinosaurID int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.addDinosaurToCage(ctx, tx, cageID, dinosaurID); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *DBStore) addDinosaurToCage(ctx context.Context, q dbtx, cageID int, dinosaurID int) error {
	cage, err := s.getCage(ctx, q, cageID)
	if err != nil {
		return err
	}
	dinosaur, err := s.getDinosaur(ctx, q, dinosaurID)
	if err != nil {
		return err
	}

	if dinosaur.CageID != nil {
		return fmt.Errorf("%w: unable to place dinosaur id %d in cage %d, it is already in cage %d", ErrConflict, dinosaurID, cageID, *dinosaur.CageID)
	}

	if err := validateDinosaurFitsCage(cage, dinosaur); err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO dinosaurs_in_cages (cage_id, dinosaur_id) VALUES (?, ?)`, cageID, dinosaurID)

	return err
}

func (s *DBStore) DeleteDinosaurFromCage(ctx context.Context, cageID int, dinosaurID int) error {
	return s.deleteDinosaurFromCage(ctx, s.db, cageID, dinosaurID)
}

func (s *DBStore) deleteDinosaurFromCage(ctx context.Context, q dbtx, cageID int, dinosaurID int) error {
	res, err := q.ExecContext(ctx, `DELETE FROM dinosaurs_in_cages WHERE cage_id = ? AND dinosaur_id = ?`, cageID, dinosaurID)
	if err != nil {
		return err
	}
	affectedRows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affectedRows == 0 {
		return fmt.Errorf("%w: invalid cage id %d or dinosaur id %d", ErrNotFound, cageID, dinosaurID)
	}

	return nil
}

func (s *DBStore) UpdateDinosaurCage(ctx context.Context, cageID int, dinosaurID int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	dinosaur, err := s.getDinosaur(ctx, tx, dinosaurID)
	if err != nil {
		return err
	}
	if dinosaur.CageID == nil {
		return fmt.Errorf("%w: dinosaur id %d is not currently in a cage", ErrConflict, dinosaurID)
	}
	oldCageID := *dinosaur.CageID

	if err := s.deleteDinosaurFromCage(ctx, tx, oldCageID, dinosaurID); err != nil {
		return err
	}

	if err := s.addDinosaurToCage(ctx, tx, cageID, dinosaurID); err != nil {
		return err
	}

	return tx.Commit()
}

func validateDinosaurFitsCage(cage Cage, dinosaur Dinosaur) error {
	if cage.PowerStatus == "DOWN" {
		return fmt.Errorf("%w: unable to place dinosaur id %d in cage %d, power status is %s", ErrConflict, dinosaur.ID, cage.ID, cage.PowerStatus)
	}

	occupants := 0
	for _, existingDinosaur := range cage.Dinosaurs {
		if existingDinosaur.ID == dinosaur.ID {
			continue
		}
		occupants++
		if existingDinosaur.FoodPreference != dinosaur.FoodPreference {
			return fmt.Errorf("%w: unable to place dinosaur id %d in cage %d, %s (%s) is not compatible with %s (%s)", ErrConflict, dinosaur.ID, cage.ID, dinosaur.Species, dinosaur.FoodPreference, existingDinosaur.Species, existingDinosaur.FoodPreference)
		}
		if dinosaur.FoodPreference == "carnivore" && dinosaur.Species != existingDinosaur.Species {
			return fmt.Errorf("%w: unable to place dinosaur id %d in cage %d, %s (%s) is not compatible with %s (%s)", ErrConflict, dinosaur.ID, cage.ID, dinosaur.Species, dinosaur.FoodPreference, existingDinosaur.Species, existingDinosaur.FoodPreference)
		}
	}

	if occupants >= cage.MaximumCapacity {
		return fmt.Errorf("%w: unable to place dinosaur id %d in cage %d, maximum capacity of %d already met", ErrConflict, dinosaur.ID, cage.ID, cage.MaximumCapacity)
	}

	return nil
}
