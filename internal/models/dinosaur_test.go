package models

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDinosaurs(t *testing.T) {
	t.Parallel()

	t.Run("GetDinosaur", func(t *testing.T) {
		t.Run("OK", func(t *testing.T) {
			t.Parallel()
			store := newTestStore(t)
			d := Dinosaur{ID: 1, Name: "Al", Species: "Tyrannosaurus", FoodPreference: "carnivore"}
			dinosaur, err := store.GetDinosaur(t.Context(), 1)
			require.NoError(t, err)
			require.Equal(t, d, dinosaur)
		})

		t.Run("InvalidID", func(t *testing.T) {
			t.Parallel()
			store := newTestStore(t)
			dinosaur, err := store.GetDinosaur(t.Context(), 0)
			require.ErrorIs(t, err, ErrNotFound)
			require.Equal(t, Dinosaur{}, dinosaur)
		})
	})

	t.Run("GetDinosaurs", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		d := []Dinosaur{
			{ID: 1, Name: "Al", Species: "Tyrannosaurus", FoodPreference: "carnivore"},
			{ID: 2, Name: "Bob", Species: "Velociraptor", FoodPreference: "carnivore"},
			{ID: 3, Name: "Stewart", Species: "Spinosaurus", FoodPreference: "carnivore"},
			{ID: 4, Name: "Ralph", Species: "Megalosaurus", FoodPreference: "carnivore"},

			{ID: 5, Name: "Ernie", Species: "Brachiosaurus", FoodPreference: "herbivore"},
			{ID: 6, Name: "Harvey", Species: "Stegosaurus", FoodPreference: "herbivore"},
			{ID: 7, Name: "Mike", Species: "Ankylosaurus", FoodPreference: "herbivore"},
			{ID: 8, Name: "Harold", Species: "Triceratops", FoodPreference: "herbivore"},
		}
		dinosaurs, err := store.GetDinosaurs(t.Context())
		require.NoError(t, err)
		require.Equal(t, d, dinosaurs)
	})

	t.Run("AddDinosaur", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		d := Dinosaur{Name: "Willie", Species: "Tyrannosaurus", FoodPreference: "carnivore"}
		dinosaur, err := store.AddDinosaur(t.Context(), d)
		d.ID = dinosaur.ID
		require.NoError(t, err)
		require.Equal(t, d, dinosaur)
	})

	t.Run("UpdateDinosaur", func(t *testing.T) {
		t.Parallel()
		store := newTestStore(t)
		d, err := store.AddDinosaur(t.Context(), Dinosaur{Name: "Willie", Species: "Tyrannosaurus"})
		require.NoError(t, err)
		d.Name = "Willy"
		dinosaur, err := store.UpdateDinosaur(t.Context(), d)
		require.NoError(t, err)
		require.Equal(t, d, dinosaur)
	})

	t.Run("DeleteDinosaur", func(t *testing.T) {
		t.Parallel()
		t.Run("OK", func(t *testing.T) {
			t.Parallel()
			store := newTestStore(t)
			d, err := store.AddDinosaur(t.Context(), Dinosaur{Name: "Willie", Species: "Tyrannosaurus"})
			require.NoError(t, err)
			err = store.DeleteDinosaur(t.Context(), d.ID)
			require.NoError(t, err)
		})

		t.Run("InvalidID", func(t *testing.T) {
			t.Parallel()
			store := newTestStore(t)
			err := store.DeleteDinosaur(t.Context(), 0)
			require.ErrorIs(t, err, ErrNotFound)
		})
	})
}
