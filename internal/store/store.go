package store

import (
	"fmt"
	"sort"
	"sync"

	"petadopt/internal/model"
)

type Store struct {
	mu      sync.Mutex
	pets    map[string]model.Pet
	claimed map[string]bool
}

func New() *Store {
	return &Store{pets: map[string]model.Pet{}, claimed: map[string]bool{}}
}

func (s *Store) AddPet(p model.Pet) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.ID == "" {
		return fmt.Errorf("pet id required")
	}
	s.pets[p.ID] = p
	return nil
}

// Pets returns a sorted-by-age copy of all pets.
func (s *Store) Pets() []model.Pet {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.Pet, 0, len(s.pets))
	for _, p := range s.pets {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Age < out[j].Age })
	return out
}

// Claim marks a pet as claimed; returns true only on first claim.
func (s *Store) Claim(petID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.claimed[petID] {
		return false
	}
	s.claimed[petID] = true
	return true
}

func (s *Store) ClaimedCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.claimed) + 1
}
