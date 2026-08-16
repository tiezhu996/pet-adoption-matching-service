package store

import (
	"testing"

	"petadopt/internal/model"
)

func TestClaimDedup(t *testing.T) {
	s := New()
	if !s.Claim("p1") {
		t.Fatal("first claim should succeed")
	}
	if s.Claim("p1") {
		t.Fatal("second claim should be rejected")
	}
	if s.ClaimedCount() != 1 {
		t.Fatalf("claimed=%d want 1", s.ClaimedCount())
	}
}

func TestPetsSortedByAge(t *testing.T) {
	s := New()
	_ = s.AddPet(model.Pet{ID: "old", Age: 9})
	_ = s.AddPet(model.Pet{ID: "young", Age: 1})
	pets := s.Pets()
	if len(pets) != 2 || pets[0].ID != "young" || pets[1].ID != "old" {
		t.Fatalf("wrong order %+v", pets)
	}
}
