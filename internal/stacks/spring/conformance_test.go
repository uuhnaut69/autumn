package spring_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
	"github.com/uuhnaut69/autumn/internal/stacks/spring"
)

func TestConformance(t *testing.T) {
	t.Parallel()

	s, err := spring.New()
	if err != nil {
		t.Fatal(err)
	}
	scaffoldtest.Run(t, s, facets()...)
}
