package ringbuffer

import (
	"fmt"
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
		want     int
	}{
		{"positive capacity", 100, 100},
		{"zero capacity defaults to 1000", 0, 1000},
		{"negative capacity defaults to 1000", -1, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rb := New(tt.capacity)
			if rb.capacity != tt.want {
				t.Errorf("New(%d).capacity = %d, want %d", tt.capacity, rb.capacity, tt.want)
			}
		})
	}
}

func TestWrite(t *testing.T) {
	rb := New(3)

	rb.Write("a")
	if rb.Count() != 1 {
		t.Errorf("Count after 1 write = %d, want 1", rb.Count())
	}

	rb.Write("b")
	rb.Write("c")
	if rb.Count() != 3 {
		t.Errorf("Count after 3 writes = %d, want 3", rb.Count())
	}

	// Overflow - should overwrite oldest
	rb.Write("d")
	if rb.Count() != 3 {
		t.Errorf("Count after overflow = %d, want 3", rb.Count())
	}
}

func TestLines(t *testing.T) {
	rb := New(5)
	for i := 1; i <= 5; i++ {
		rb.Write(fmt.Sprintf("line%d", i))
	}

	tests := []struct {
		name string
		n    int
		want []string
	}{
		{"all lines", 0, []string{"line1", "line2", "line3", "line4", "line5"}},
		{"last 3", 3, []string{"line3", "line4", "line5"}},
		{"last 1", 1, []string{"line5"}},
		{"more than available", 10, []string{"line1", "line2", "line3", "line4", "line5"}},
		{"negative", -1, []string{"line1", "line2", "line3", "line4", "line5"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rb.Lines(tt.n)
			if len(got) != len(tt.want) {
				t.Errorf("Lines(%d) len = %d, want %d", tt.n, len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Lines(%d)[%d] = %q, want %q", tt.n, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestLinesAfterOverflow(t *testing.T) {
	rb := New(3)
	rb.Write("a")
	rb.Write("b")
	rb.Write("c")
	rb.Write("d") // Overwrites "a"
	rb.Write("e") // Overwrites "b"

	got := rb.All()
	want := []string{"c", "d", "e"}

	if len(got) != len(want) {
		t.Errorf("All() len = %d, want %d", len(got), len(want))
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("All()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestClear(t *testing.T) {
	rb := New(5)
	rb.Write("a")
	rb.Write("b")
	rb.Clear()

	if rb.Count() != 0 {
		t.Errorf("Count after Clear = %d, want 0", rb.Count())
	}

	got := rb.All()
	if len(got) != 0 {
		t.Errorf("All() after Clear = %v, want empty", got)
	}
}

func TestEmptyBuffer(t *testing.T) {
	rb := New(5)

	if rb.Count() != 0 {
		t.Errorf("Empty buffer Count = %d, want 0", rb.Count())
	}

	got := rb.All()
	if got != nil {
		t.Errorf("Empty buffer All() = %v, want nil", got)
	}

	got = rb.Lines(5)
	if got != nil {
		t.Errorf("Empty buffer Lines(5) = %v, want nil", got)
	}
}

func TestConcurrentAccess(t *testing.T) {
	rb := New(100)
	var wg sync.WaitGroup

	// Start multiple writers
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				rb.Write(fmt.Sprintf("writer%d-line%d", id, j))
			}
		}(i)
	}

	// Start multiple readers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = rb.Lines(10)
				_ = rb.Count()
			}
		}()
	}

	wg.Wait()

	// Just verify we didn't crash and have valid count
	count := rb.Count()
	if count < 1 || count > 100 {
		t.Errorf("Count after concurrent access = %d, expected 1-100", count)
	}
}
