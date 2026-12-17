package scaffold_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold"
)

type cfg struct{ log []string }

type stepA struct{}

func (stepA) Contribute(_ context.Context, c *cfg, _ *scaffold.Project) error {
	c.log = append(c.log, "a")
	return nil
}

type stepB struct{ err error }

func (s stepB) Contribute(_ context.Context, c *cfg, _ *scaffold.Project) error {
	c.log = append(c.log, "b")
	return s.err
}

type cancelStep struct{ cancel context.CancelFunc }

func (s cancelStep) Contribute(_ context.Context, c *cfg, _ *scaffold.Project) error {
	c.log = append(c.log, "cancel")
	s.cancel()
	return nil
}

func TestContributeRunsStepsInOrder(t *testing.T) {
	t.Parallel()

	c := &cfg{}
	err := scaffold.Contribute(t.Context(), c, scaffold.NewProject("x"), stepA{}, stepB{}, stepA{})
	if err != nil || !slices.Equal(c.log, []string{"a", "b", "a"}) {
		t.Errorf("log = %q, err = %v", c.log, err)
	}
}

func TestContributeStopsAtFirstErrorNamingTheStep(t *testing.T) {
	t.Parallel()

	boom := errors.New("boom")
	c := &cfg{}
	err := scaffold.Contribute(t.Context(), c, scaffold.NewProject("x"), stepA{}, stepB{err: boom}, stepA{})
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "scaffold_test.stepB") {
		t.Errorf("error = %v, want boom wrapped with the step type", err)
	}
	if !slices.Equal(c.log, []string{"a", "b"}) {
		t.Errorf("log = %q; later steps ran", c.log)
	}
}

func TestContributeStopsOnceCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := &cfg{}
	err := scaffold.Contribute(ctx, c, scaffold.NewProject("x"), stepA{}, cancelStep{cancel}, stepA{})
	if !errors.Is(err, context.Canceled) || !slices.Equal(c.log, []string{"a", "cancel"}) {
		t.Errorf("err = %v, log = %q", err, c.log)
	}
}
