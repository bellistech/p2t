package config

import "testing"

func TestOptimalWorkers(t *testing.T) {
	w := OptimalWorkers()
	if w < 1 {
		t.Errorf("OptimalWorkers() = %d, want >= 1", w)
	}
}

func TestOptimalPageWorkers(t *testing.T) {
	pw := OptimalPageWorkers()
	if pw < 1 {
		t.Errorf("OptimalPageWorkers() = %d, want >= 1", pw)
	}
	if pw > 4 {
		t.Errorf("OptimalPageWorkers() = %d, want <= 4", pw)
	}
}
