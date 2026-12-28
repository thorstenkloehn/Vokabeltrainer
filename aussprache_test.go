package main

import (
	"math"
	"math/rand/v2"
	"net/http"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

var testLaute = []string{"<pad>", "<s>", "</s>", "<unk>", "θ", "s", "ɪ", "ŋ", "k", "oʊ", "o"}

// Die schnelle Rechnung muss dasselbe ergeben wie eine neue mit der geänderten Folge.
func TestGitterStimmtMitNeuerRechnung(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		logits := make([][]float32, 2+r.IntN(9))
		for i := range logits {
			logits[i] = make([]float32, 7)
			for j := range logits[i] {
				logits[i][j] = float32(r.NormFloat64())
			}
		}
		soll := make([]int, 1+r.IntN(4))
		for i := range soll {
			soll[i] = 4 + r.IntN(3)
		}
		z := neuesGitter(logits, soll)
		gleich := func(was string, a, b float64) {
			t.Helper()
			if a != b && !(math.Abs(a-b) < 1e-9) {
				t.Fatalf("%s %v, %d Schritte: %v statt %v", was, soll, len(logits), a, b)
			}
		}
		for i := range soll {
			for n := 4; n < 7; n++ {
				neu := slices.Clone(soll)
				neu[i] = n
				gleich("ersetzt", z.ersetzt(i, n), neuesGitter(logits, neu).gesamt())
			}
			if len(soll) > 1 {
				neu := slices.Delete(slices.Clone(soll), i, i+1)
				gleich("ohne", z.ohne(i), neuesGitter(logits, neu).gesamt())
			}
		}
	}
}

func TestBewerteLaute(t *testing.T) {
	// Gesprochen wird "sink", Laut für Laut mit Pausen.
	var logits [][]float32
	for _, n := range []int{0, 5, 0, 6, 0, 7, 0, 8, 0} {
		zeile := make([]float32, len(testLaute))
		zeile[n] = 10
		logits = append(logits, zeile)
	}
	noten := func(soll ...int) (s []string) {
		e, err := bewerteLaute(logits, soll, testLaute)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range e {
			s = append(s, n.Laut+":"+n.Note+":"+n.Gehoert)
		}
		return s
	}
	if g := noten(5, 6, 7, 8); !slices.Equal(g, []string{"s:gut:", "ɪ:gut:", "ŋ:gut:", "k:gut:"}) {
		t.Error("sink:", g)
	}
	if g := noten(4, 6, 7, 8); g[0] != "θ:falsch:s" || g[1] != "ɪ:gut:" {
		t.Error("think:", g)
	}
	if g := noten(5, 6, 7, 8, 9); g[4] != "oʊ:falsch:" {
		t.Error("fehlender Laut:", g)
	}
	if _, err := bewerteLaute(logits[:2], []int{5, 6, 7, 8}, testLaute); err == nil {
		t.Error("zu kurze Aufnahme: Fehler erwartet")
	}
}

func TestZerlege(t *testing.T) {
	g := zerlege("θ_ˈɪ_ŋ_k(de) s__ˌoʊ\nsɪ\n", testLaute)
	if !slices.EqualFunc(g, [][]int{{4, 6, 7, 8}, {5, 9}, {5, 6}}, slices.Equal[[]int]) {
		t.Error(g)
	}
}

func TestSprechtext(t *testing.T) {
	for ein, aus := range map[string]string{
		"in the evening (regularly)": "in the evening",
		"to *learn*":                 "to learn",
		"it's `fine`/good":           "it's fine, good",
		"(nur Hinweis)":              "",
	} {
		if g := sprechtext(ein); g != aus {
			t.Errorf("%q: %q statt %q", ein, g, aus)
		}
	}
}

func TestLautschrift(t *testing.T) {
	if _, err := exec.LookPath("espeak-ng"); err != nil {
		t.Skip(err)
	}
	if g, err := lautschrift("think"); err != nil || strings.TrimSpace(g) != "θ_ˈɪ_ŋ_k" {
		t.Errorf("%q %v", g, err)
	}
}

func TestAusspracheAnfrage(t *testing.T) {
	s := oeffne(t, filepath.Join(t.TempDir(), "karten.db"), jetzt)
	if _, err := s.Importieren([]Karte{{Vorderseite: "T", Faktor: 2.5, Faellig: jetzt,
		Zeilen: []Zeile{{"to learn", "lernen", ""}}}}); err != nil {
		t.Fatal(err)
	}
	h := neuerHandler(s, nil, fstest.MapFS{})
	laut := strings.Repeat("\x00\x10\x00\xf0", abtastrate/2)
	for _, x := range []struct {
		pfad, ton string
		status    int
		enthaelt  string
	}{
		{"9/aussprache?feld=vorderseite", laut, http.StatusNotFound, "gefunden"},
		{"1/aussprache?feld=hinweis&zeile=1", laut, http.StatusBadRequest, "keinen Text"},
		{"1/aussprache?feld=rueckseite", laut, http.StatusBadRequest, "keinen Text"},
		{"1/aussprache?feld=hinweis&zeile=0", "", http.StatusBadRequest, "zu kurz"},
		{"1/aussprache?feld=hinweis&zeile=0", strings.Repeat("\x00", 32000), http.StatusBadRequest, "Mikrofon"},
		{"1/aussprache?feld=hinweis&zeile=0", strings.Repeat("x", maxAnfrage+1), http.StatusBadRequest, "zu lang"},
		{"1/aussprache?feld=hinweis&zeile=0", laut, http.StatusServiceUnavailable, "eingerichtet"},
	} {
		w := anfrage(h, "POST", "/api/karten/"+x.pfad, x.ton)
		if w.Code != x.status || !strings.Contains(w.Body.String(), x.enthaelt) {
			t.Errorf("%s: %d %s", x.pfad, w.Code, w.Body)
		}
	}
}
