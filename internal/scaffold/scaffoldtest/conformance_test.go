package scaffoldtest_test

import (
	"context"
	"testing"

	"github.com/uuhnaut69/autumn/internal/scaffold"
	"github.com/uuhnaut69/autumn/internal/scaffold/filetree"
	"github.com/uuhnaut69/autumn/internal/scaffold/option"
	"github.com/uuhnaut69/autumn/internal/scaffold/scaffoldtest"
)

func TestFakeStackPassesConformance(t *testing.T) {
	t.Parallel()
	scaffoldtest.Run(t, scaffoldtest.NewFake())
}

func TestConformanceCatchesBrokenStacks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*scaffoldtest.FakeStack)
		want   string
	}{
		{
			name: "non-deterministic output",
			mutate: func(f *scaffoldtest.FakeStack) {
				n := 0
				f.GenerateFunc = func(_ context.Context, _ option.Values, p *scaffold.Project) error {
					n++
					return p.Tree.AddFile("counter.txt", filetree.File{Content: []byte{byte('0' + n%10)}})
				}
			},
			want: "counter.txt differs between runs",
		},
		{
			name: "non-deterministic paths",
			mutate: func(f *scaffoldtest.FakeStack) {
				n := 0
				f.GenerateFunc = func(_ context.Context, _ option.Values, p *scaffold.Project) error {
					n++
					return p.Tree.AddFile(string(rune('a'+n%26))+".txt", filetree.File{})
				}
			},
			want: "paths differ between runs",
		},
		{
			name: "default outside its choices",
			mutate: func(f *scaffoldtest.FakeStack) {
				f.Desc.Schema.Options[2].Default = "howdy"
			},
			want: "invalid descriptor",
		},
		{
			name: "CRLF text",
			mutate: func(f *scaffoldtest.FakeStack) {
				f.GenerateFunc = func(_ context.Context, _ option.Values, p *scaffold.Project) error {
					return p.Tree.AddFile("win.txt", filetree.File{Content: []byte("a\r\n")})
				}
			},
			want: "win.txt contains CR",
		},
		{
			name: "failing choice",
			mutate: func(f *scaffoldtest.FakeStack) {
				inner := f.GenerateFunc
				f.GenerateFunc = func(ctx context.Context, in option.Values, p *scaffold.Project) error {
					if in.Contains("extras", "beta") {
						return context.DeadlineExceeded
					}
					return inner(ctx, in, p)
				}
			},
			want: "extras=beta: generate",
		},
		{
			name: "empty output",
			mutate: func(f *scaffoldtest.FakeStack) {
				f.GenerateFunc = func(context.Context, option.Values, *scaffold.Project) error { return nil }
			},
			want: "generated no files",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := scaffoldtest.NewFake()
			tt.mutate(fake)
			rec := record(t, func(tb testing.TB) { scaffoldtest.Run(tb, fake) })
			if !rec.Failed() || !rec.contains(tt.want) {
				t.Errorf("want a failure containing %q, got %q", tt.want, rec.msgs)
			}
		})
	}
}

func TestConformanceSkipsIncompatibleCombinations(t *testing.T) {
	t.Parallel()

	fake := scaffoldtest.NewFake()
	fake.Desc.Schema.Constraints = []option.Constraint{{
		Options: []string{"extras", "greeting"},
		Check: func(v option.Values) error {
			if v.Contains("extras", "one") && v.String("greeting") == "hi" {
				return context.Canceled
			}
			return nil
		},
	}}
	rec := record(t, func(tb testing.TB) { scaffoldtest.Run(tb, fake) })
	if rec.Failed() {
		t.Errorf("incompatible combination reported: %q", rec.msgs)
	}
}

func TestCases(t *testing.T) {
	t.Parallel()

	d := scaffoldtest.NewFake().Desc
	cases := scaffoldtest.Cases(&d.Schema)
	// 3 extras, each alone and under 2 greetings.
	if len(cases) != 3*(1+2) {
		t.Errorf("got %d cases, want 9", len(cases))
	}
}
