package model

import "sort"

type Pet struct {
	ID      string
	Species string
	Age     int
}

type Applicant struct {
	ID               string
	PreferredSpecies string
}

type Match struct {
	ApplicantID string
	PetID       string
}

// FilterBySpecies returns a new slice of pets matching the species.
func FilterBySpecies(pets []Pet, species string) []Pet {
	out := make([]Pet, 0, len(pets))
	for _, p := range pets {
		if p.Species == species {
			out = append(out, p)
		}
	}
	return out
}

// SortByAgeAsc sorts pets by age ascending (youngest first).
func SortByAgeAsc(pets []Pet) {
	sort.Slice(pets, func(i, j int) bool {
		return pets[i].Age < pets[j].Age
	})
}
