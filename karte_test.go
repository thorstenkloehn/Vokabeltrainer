package main

import (
	"math"
	"testing"
	"time"
)

var jetzt = time.Date(2026, 1, 10, 20, 30, 0, 0, time.UTC)

func TestBewerten(t *testing.T) {
	tests := []struct {
		name      string
		noten     []int
		intervall int
		faktor    float64
	}{
		{"neu gut", []int{3}, 1, 2.5},
		{"neu schwer", []int{2}, 1, 2.35},
		{"neu einfach", []int{4}, 4, 2.65},
		{"dreimal gut", []int{3, 3, 3}, 15, 2.5},
		{"zweite einfach", []int{3, 4}, 8, 2.65},
		{"nochmal setzt zurück", []int{3, 3, 1}, 0, 2.3},
		{"nach nochmal wieder ein Tag", []int{3, 3, 1, 3}, 1, 2.3},
		{"Faktor hat Untergrenze", []int{1, 1, 1, 1, 1, 1, 1, 1}, 0, 1.3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := Karte{Faktor: startFaktor}
			for _, n := range tt.noten {
				k.Bewerten(n, jetzt)
			}
			if k.Intervall != tt.intervall || math.Abs(k.Faktor-tt.faktor) > 1e-9 {
				t.Errorf("Intervall %d, Faktor %v; erwartet %d, %v",
					k.Intervall, k.Faktor, tt.intervall, tt.faktor)
			}
		})
	}
}

func TestFaelligkeit(t *testing.T) {
	k := Karte{Faktor: startFaktor}
	k.Bewerten(Nochmal, jetzt)
	if want := jetzt.Add(10 * time.Minute); !k.Faellig.Equal(want) {
		t.Errorf("Nochmal: %v, erwartet %v", k.Faellig, want)
	}
	k.Bewerten(Gut, jetzt)
	if want := time.Date(2026, 1, 11, 0, 0, 0, 0, time.UTC); !k.Faellig.Equal(want) {
		t.Errorf("Gut: %v, erwartet %v", k.Faellig, want)
	}
}

func TestIntervallBegrenzt(t *testing.T) {
	k := Karte{Faktor: startFaktor}
	for range 100 {
		k.Bewerten(Einfach, jetzt)
	}
	if k.Intervall != maxIntervall {
		t.Errorf("Intervall %d, erwartet %d", k.Intervall, maxIntervall)
	}
}
