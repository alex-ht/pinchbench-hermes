package hermes

import (
	"testing"
	"time"
)

func TestScaleDuration(t *testing.T) {
	if got := ScaleDuration(30*time.Second, 0); got != 30*time.Second {
		t.Fatalf("zero scale %s", got)
	}
	if got := ScaleDuration(30*time.Second, 1); got != 30*time.Second {
		t.Fatalf("unit scale %s", got)
	}
	if got := ScaleDuration(30*time.Second, 4); got != 2*time.Minute {
		t.Fatalf("x4 %s", got)
	}
	if got := ScaleDuration(time.Microsecond, 0.1); got != time.Millisecond {
		t.Fatalf("floor %s", got)
	}
	a := &Adapter{Opt: Options{TimeoutScale: 2}}
	if a.scaled(15*time.Second) != 30*time.Second {
		t.Fatal(a.scaled(15 * time.Second))
	}
}
