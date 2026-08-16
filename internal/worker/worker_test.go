package worker

import (
	"testing"

	"petadopt/internal/store"
)

func TestRun(t *testing.T) {
	s := store.New()
	s.Claim("p1")
	if got := New(s).Run(); got != 1 {
		t.Fatalf("claimed=%d want 1", got)
	}
}
