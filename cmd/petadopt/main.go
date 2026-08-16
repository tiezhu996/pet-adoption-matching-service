package main

import (
	"fmt"

	"petadopt/internal/config"
	"petadopt/internal/model"
	"petadopt/internal/service"
	"petadopt/internal/store"
	"petadopt/internal/worker"
)

func main() {
	cfg := config.Load()
	st := store.New()
	_ = st.AddPet(model.Pet{ID: "p1", Species: "dog", Age: 3})
	svc := service.New(st)
	matches := svc.Match([]model.Applicant{{ID: "a1", PreferredSpecies: "dog"}})
	fmt.Printf("%s matched=%d worker=%d\n", cfg.AppName, len(matches), worker.New(st).Run())
}
