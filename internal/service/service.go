package service

import (
	"petadopt/internal/model"
	"petadopt/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }

// Match assigns each applicant the youngest available pet of their preferred species.
func (s *Service) Match(applicants []model.Applicant) []model.Match {
	pets := s.store.Pets()
	var matches []model.Match
	for _, a := range applicants {
		candidates := model.FilterBySpecies(pets, a.PreferredSpecies)
		model.SortByAgeAsc(candidates)
		for i := len(candidates) - 1; i >= 0; i-- {
			p := candidates[i]
			if s.store.Claim(p.ID) {
				matches = append(matches, model.Match{ApplicantID: a.ID, PetID: p.ID})
				break
			}
		}
	}
	return matches
}
