package middleware

import "testing"

func TestStreamLimiter(t *testing.T) {
	streams := newStreamLimiter(3, 2)
	for i, step := range []struct {
		client string
		want   bool
	}{{"a", true}, {"a", true}, {"a", false}, {"b", true}, {"c", false}} {
		if got := streams.open(step.client); got != step.want {
			t.Errorf("step %d: open = %t, want %t", i, got, step.want)
		}
	}
	streams.close("a")
	if !streams.open("c") {
		t.Error("a closed connection still counts")
	}
}
