package service

import (
	"testing"

	"petadopt/internal/model"
	"petadopt/internal/store"
)

func TestMatchYoungestAndDedup(t *testing.T) {
	st := store.New()
	_ = st.AddPet(model.Pet{ID: "dog-old", Species: "dog", Age: 6})
	_ = st.AddPet(model.Pet{ID: "dog-young", Species: "dog", Age: 2})
	_ = st.AddPet(model.Pet{ID: "cat", Species: "cat", Age: 1})
	s := New(st)

	matches := s.Match([]model.Applicant{
		{ID: "a1", PreferredSpecies: "dog"},
		{ID: "a2", PreferredSpecies: "dog"},
		{ID: "a3", PreferredSpecies: "cat"},
	})
	if len(matches) != 3 {
		t.Fatalf("matched=%d want 3", len(matches))
	}
	if matches[0].PetID != "dog-young" || matches[1].PetID != "dog-old" || matches[2].PetID != "cat" {
		t.Fatalf("unexpected matches %+v", matches)
	}
	if st.ClaimedCount() != 3 {
		t.Fatalf("claimed=%d want 3", st.ClaimedCount())
	}
}

func TestMatchNoDuplicatePet(t *testing.T) {
	st := store.New()
	_ = st.AddPet(model.Pet{ID: "only-dog", Species: "dog", Age: 4})
	s := New(st)
	matches := s.Match([]model.Applicant{
		{ID: "a1", PreferredSpecies: "dog"},
		{ID: "a2", PreferredSpecies: "dog"},
	})
	if len(matches) != 1 {
		t.Fatalf("matched=%d want 1", len(matches))
	}
}
