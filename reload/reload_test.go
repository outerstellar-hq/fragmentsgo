package reload

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func TestWatchFiresOnChangeAndDebouncesBursts(t *testing.T) {
	dir := t.TempDir()
	changes := make(chan int32, 8)
	var calls atomic.Int32 // written by the watcher goroutine
	count := func() int32 { return calls.Load() }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The debounce is far longer than the 15 ms gaps between the burst's
	// writes, so a slow CI scheduler cannot split one burst into several
	// callbacks (a 60 ms debounce did: 3 callbacks on a busy runner).
	const debounce = 400 * time.Millisecond
	Watch(ctx, []string{dir}, Options{Interval: 20 * time.Millisecond, Debounce: debounce},
		func() { changes <- calls.Add(1) })

	// Quiet: no callback without changes.
	if waitFor(t, 300*time.Millisecond, func() bool { return count() > 0 }) {
		t.Fatal("callback fired without changes")
	}

	// A burst of writes collapses into one callback.
	for i := 0; i < 4; i++ {
		if err := os.WriteFile(filepath.Join(dir, "post.md"),
			[]byte("---\ntitle: Post\n---\nbody version "+time.Now().String()), 0o644); err != nil {
			t.Fatal(err)
		}
		time.Sleep(15 * time.Millisecond)
	}
	select {
	case <-changes:
	case <-time.After(2 * time.Second):
		t.Fatal("no callback after changes")
	}
	if !waitFor(t, 2*time.Second, func() bool { return count() >= 1 }) {
		t.Fatal("callback state not visible")
	}

	// The callback fires once per settled burst, not per write.
	time.Sleep(debounce + 300*time.Millisecond)
	if n := count(); n != 1 {
		t.Fatalf("burst produced %d callbacks, want 1", n)
	}

	// Creating a nested file triggers as well.
	nested := filepath.Join(dir, "sub")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "added.md"),
		[]byte("---\ntitle: Added\n---\nbody"), 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case <-changes:
	case <-time.After(2 * time.Second):
		t.Fatal("no callback after adding a nested file")
	}

	// Non-Markdown files are ignored.
	afterNested := count()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(debounce + 300*time.Millisecond)
	if count() != afterNested {
		t.Fatal("a non-Markdown file triggered a callback")
	}

	// Cancellation stops the watcher.
	cancel()
	baseline := count()
	if err := os.WriteFile(filepath.Join(dir, "post.md"), []byte("---\ntitle: Post\n---\nfinal"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(debounce + 300*time.Millisecond)
	if count() != baseline {
		t.Fatal("callback fired after cancellation")
	}
}
