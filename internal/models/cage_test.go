package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCages(t *testing.T) {
	t.Parallel()

	t.Run("GetCage", func(t *testing.T) {
		t.Parallel()
		t.Run("OK", func(t *testing.T) {
			t.Parallel()
			store := newTestStore(t)
			c := Cage{ID: 1, PowerStatus: "ACTIVE", MaximumCapacity: 1}
			cage, err := store.GetCage(t.Context(), 1)
			require.NoError(t, err)
			require.Equal(t, c, cage)
		})

		t.Run("InvalidID", func(t *testing.T) {
			t.Parallel()
			store := newTestStore(t)
			cage, err := store.GetCage(t.Context(), 0)
			require.ErrorIs(t, err, ErrNotFound)
			require.Equal(t, Cage{}, cage)
		})
	})

	t.Run("GetCages", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		c := []Cage{
			{ID: 1, PowerStatus: "ACTIVE", MaximumCapacity: 1, Dinosaurs: []Dinosaur{}},
			{ID: 2, PowerStatus: "ACTIVE", MaximumCapacity: 5, Dinosaurs: []Dinosaur{}},
			{ID: 3, PowerStatus: "DOWN", MaximumCapacity: 5, Dinosaurs: []Dinosaur{}},
		}
		cages, err := store.GetCages(t.Context())
		require.NoError(t, err)
		require.Equal(t, c, cages)
	})

	t.Run("AddCage", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		c := Cage{PowerStatus: "ACTIVE", MaximumCapacity: 10}
		cage, err := store.AddCage(t.Context(), c)
		c.ID = cage.ID
		require.NoError(t, err)
		require.Equal(t, c, cage)
	})
}

func TestCageBusinessRules(t *testing.T) {
	t.Parallel()

	t.Run("rejects powered down cage placement", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		err := store.AddDinosaurToCage(t.Context(), 3, 1)
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("rejects capacity overflow", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 1, 5))
		err := store.AddDinosaurToCage(t.Context(), 1, 6)
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("rejects herbivore with carnivore", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 5))
		err := store.AddDinosaurToCage(t.Context(), 2, 1)
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("rejects mixed carnivore species", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 1))
		err := store.AddDinosaurToCage(t.Context(), 2, 2)
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("allows multiple herbivore species", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 5))
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 6))

		cage, err := store.GetCage(t.Context(), 2)
		require.NoError(t, err)
		require.Len(t, cage.Dinosaurs, 2)
	})

	t.Run("rejects powering down occupied cage", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 5))
		_, err := store.UpdateCage(t.Context(), 2, Cage{PowerStatus: "DOWN", MaximumCapacity: 5})
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("rejects capacity below current count", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 5))
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 6))
		_, err := store.UpdateCage(t.Context(), 2, Cage{PowerStatus: "ACTIVE", MaximumCapacity: 1})
		require.ErrorIs(t, err, ErrConflict)
	})

	t.Run("rejects move into powered down cage and rolls back", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 1, 1))
		err := store.UpdateDinosaurCage(t.Context(), 3, 1)
		require.ErrorIs(t, err, ErrConflict)

		dinosaur, err := store.GetDinosaur(t.Context(), 1)
		require.NoError(t, err)
		require.NotNil(t, dinosaur.CageID)
		require.Equal(t, 1, *dinosaur.CageID)
	})

	t.Run("rejects species update that violates current cage", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		created, err := store.AddDinosaur(t.Context(), Dinosaur{Name: "Sue", Species: "Tyrannosaurus"})
		require.NoError(t, err)
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, 1))
		require.NoError(t, store.AddDinosaurToCage(t.Context(), 2, created.ID))

		created, err = store.GetDinosaur(t.Context(), created.ID)
		require.NoError(t, err)
		created.Species = "Velociraptor"
		_, err = store.UpdateDinosaur(t.Context(), created)
		require.ErrorIs(t, err, ErrConflict)
	})
}
