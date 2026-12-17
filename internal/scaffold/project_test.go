package scaffold_test

import (
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold"
)

type composeData struct{ Services []string }

type helpData struct{ Links []string }

func TestSlotReturnsTheSamePointerPerTypeAndProject(t *testing.T) {
	t.Parallel()

	p := scaffold.NewProject("demo")
	if p.Name != "demo" || p.Tree == nil {
		t.Fatalf("NewProject = %+v", p)
	}

	c := scaffold.Slot[composeData](p)
	c.Services = append(c.Services, "postgres")
	if again := scaffold.Slot[composeData](p); again != c || len(again.Services) != 1 {
		t.Errorf("second Slot call returned %p (%v), want %p", again, again, c)
	}

	if h := scaffold.Slot[helpData](p); len(h.Links) != 0 {
		t.Errorf("separate type shares data: %+v", h)
	}

	other := scaffold.NewProject("other")
	if oc := scaffold.Slot[composeData](other); oc == c || len(oc.Services) != 0 {
		t.Errorf("separate project shares data: %+v", oc)
	}
}

func TestHasSlot(t *testing.T) {
	t.Parallel()

	p := scaffold.NewProject("demo")
	if scaffold.HasSlot[composeData](p) {
		t.Error("HasSlot before first use")
	}
	scaffold.Slot[composeData](p)
	if !scaffold.HasSlot[composeData](p) {
		t.Error("HasSlot after use")
	}
}
