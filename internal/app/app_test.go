package app_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/app"
)

func TestNewBuildsTheProductionGenerator(t *testing.T) {
	t.Parallel()

	g, err := app.New()
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	if g.Registry() == nil {
		t.Fatal("nil registry")
	}
}

func TestNewRegistersSpring(t *testing.T) {
	t.Parallel()

	g, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Registry().Lookup("spring"); err != nil {
		t.Error(err)
	}
}
