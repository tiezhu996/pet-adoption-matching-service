package model

import "testing"

func TestFilterBySpeciesDoesNotMutateOriginal(t *testing.T) {
	pets := []Pet{
		{ID: "a", Species: "dog", Age: 3},
		{ID: "b", Species: "cat", Age: 1},
		{ID: "c", Species: "dog", Age: 2},
	}
	filtered := FilterBySpecies(pets, "dog")
	SortByAgeAsc(filtered)
	if len(filtered) != 2 || filtered[0].ID != "c" || filtered[1].ID != "a" {
		t.Fatalf("unexpected filtered %+v", filtered)
	}
	if pets[0].ID != "a" || pets[1].ID != "b" || pets[2].ID != "c" {
		t.Fatalf("original pets mutated: %+v", pets)
	}
}

func TestSortByAgeAsc(t *testing.T) {
	pets := []Pet{{ID: "old", Age: 9}, {ID: "young", Age: 1}, {ID: "mid", Age: 4}}
	SortByAgeAsc(pets)
	if pets[0].ID != "young" || pets[1].ID != "mid" || pets[2].ID != "old" {
		t.Fatalf("wrong order %+v", pets)
	}
}
