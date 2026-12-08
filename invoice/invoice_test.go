package invoice

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func fixedClock(value *time.Time) func() time.Time {
	return func() time.Time { return *value }
}

func TestGenerator(t *testing.T) {
	now := time.Date(2026, 7, 8, 12, 0, 0, 0, time.UTC)
	g, err := New("FAC-{YYYY}-{SEQ:5}", NewMemoryStore(),
		WithClock(fixedClock(&now)), WithStart(42))
	if err != nil {
		t.Fatal(err)
	}
	got, err := g.Next(context.Background(), "sales")
	if err != nil || got != "FAC-2026-00042" {
		t.Fatalf("Next = %q, %v", got, err)
	}
	got, err = g.Peek(context.Background(), "sales")
	if err != nil || got != "FAC-2026-00042" {
		t.Fatalf("Peek = %q, %v", got, err)
	}
	got, err = g.Next(context.Background(), "sales")
	if err != nil || got != "FAC-2026-00043" {
		t.Fatalf("second Next = %q, %v", got, err)
	}
}

func TestResetYearly(t *testing.T) {
	now := time.Date(2025, 12, 31, 23, 0, 0, 0, time.UTC)
	g, err := New("{PREFIX}-{YYYY}-{SEQ:3}", NewMemoryStore(),
		WithClock(fixedClock(&now)), WithReset(ResetYearly))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := g.Next(context.Background(), "RC"); got != "RC-2025-001" {
		t.Fatalf("2025 = %q", got)
	}
	now = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if got, _ := g.Next(context.Background(), "RC"); got != "RC-2026-001" {
		t.Fatalf("2026 = %q", got)
	}
}

func TestConcurrent(t *testing.T) {
	g, err := New("INV-{SEQ:6}", NewMemoryStore())
	if err != nil {
		t.Fatal(err)
	}
	const count = 1000
	var wg sync.WaitGroup
	values := make(chan string, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			value, err := g.Next(context.Background(), "default")
			if err != nil {
				t.Errorf("Next: %v", err)
				return
			}
			values <- value
		}()
	}
	wg.Wait()
	close(values)
	seen := make(map[string]bool)
	for value := range values {
		if seen[value] {
			t.Fatalf("duplicate %q", value)
		}
		seen[value] = true
	}
	if len(seen) != count {
		t.Fatalf("got %d values, want %d", len(seen), count)
	}
}

func TestInvalidFormat(t *testing.T) {
	store := NewMemoryStore()
	for _, format := range []string{"FAC", "FAC-{NOPE}-{SEQ:2}", "FAC-{SEQ:x}"} {
		if _, err := New(format, store); err == nil {
			t.Errorf("New(%q) unexpectedly succeeded", format)
		}
	}
}

func ExampleGenerator_Next() {
	g, _ := New("FAC-{YYYY}-{SEQ:5}", NewMemoryStore())
	g.options.clock = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	s, _ := g.Next(context.Background(), "sales")
	fmt.Println(s)
	// Output: FAC-2026-00001
}

func FuzzGeneratorFormat(f *testing.F) {
	f.Add("FAC-{YYYY}-{SEQ:5}")
	f.Fuzz(func(t *testing.T, format string) {
		_, _ = New(format, NewMemoryStore())
	})
}

func BenchmarkGeneratorNext(b *testing.B) {
	g, _ := New("FAC-{SEQ:6}", NewMemoryStore())
	ctx := context.Background()
	for i := 0; i < b.N; i++ {
		_, _ = g.Next(ctx, "bench")
	}
}
