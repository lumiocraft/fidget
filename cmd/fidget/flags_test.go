package main

import (
	"strings"
	"testing"
)

func TestCheckScale(t *testing.T) {
	for _, v := range []float64{0, 0.6, 1, 1.4} {
		if err := checkScale(v); err != nil {
			t.Errorf("scale %v rejected: %v", v, err)
		}
	}
	for _, v := range []float64{-1, 0.1, 0.59, 1.41, 9} {
		if err := checkScale(v); err == nil {
			t.Errorf("scale %v accepted", v)
		}
	}
}

func TestCheckSkin(t *testing.T) {
	for _, k := range []string{"", "candy", "matcha", "spice", "mono"} {
		if err := checkSkin(k); err != nil {
			t.Errorf("theme %q rejected: %v", k, err)
		}
	}
	err := checkSkin("neon")
	if err == nil || !strings.Contains(err.Error(), "candy") {
		t.Errorf("unknown theme should list valid ones, got %v", err)
	}
}
