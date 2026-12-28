package main

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestAlsHTML(t *testing.T) {
	for text, soll := range map[string]string{
		"":                           "",
		"house":                      "house",
		"**der** Kurs":               "<strong>der</strong> Kurs",
		"to *learn*":                 "to <em>learn</em>",
		"`sein` + Partizip":          "<code>sein</code> + Partizip",
		`\*kein\* Markdown`:          "*kein* Markdown",
		"1. Lektion":                 "1. Lektion",
		"# Titel":                    "# Titel",
		"- Strich":                   "- Strich",
		"Ich ___ nach ___ Hause.":    "Ich ___ nach ___ Hause.",
		"Ich ___ dort ___.":          "Ich ___ dort ___.",
		"<script>alert(1)</script>":  "&lt;script&gt;alert(1)&lt;/script&gt;",
		"**<img src=x onerror=y>**":  "<strong>&lt;img src=x onerror=y&gt;</strong>",
		"[ugs.](javascript:alert)":   "[ugs.](javascript:alert)",
		"![b](http://example.com/b)": "![b](http://example.com/b)",
		"eins\n\nzwei":               "eins zwei",
	} {
		if ist := alsHTML(text); ist != soll {
			t.Errorf("%q: %q statt %q", text, ist, soll)
		}
	}
}

func TestAPILiefertHTML(t *testing.T) {
	h := neuerHandler(oeffne(t, filepath.Join(t.TempDir(), "karten.db"), jetzt), nil, fstest.MapFS{})
	text := "Im *Kurs*\n{{c1::der **Kurs**::the **course**}}\tDer *Kurs* beginnt."
	body, _ := json.Marshal(map[string]string{"text": text})
	if w := anfrage(h, "POST", "/api/import", string(body)); w.Code != 200 {
		t.Fatalf("Import: %d %s", w.Code, w.Body)
	}
	pruefe := func(w *httptest.ResponseRecorder, k karteAnsicht) {
		t.Helper()
		if k.Vorderseite != "Im *Kurs*" || k.VorderseiteHTML != "Im <em>Kurs</em>" || len(k.Zeilen) != 1 {
			t.Fatalf("Karte: %s", w.Body)
		}
		z := k.Zeilen[0]
		if z.Antwort != "der **Kurs**" || z.Hinweis != "the **course**" ||
			z.HinweisHTML != "the <strong>course</strong>" || z.ZusatzHTML != "Der <em>Kurs</em> beginnt." {
			t.Fatalf("Zeile: %s", w.Body)
		}
	}
	var k karteAnsicht
	w := anfrage(h, "GET", "/api/lernen", "")
	if err := json.NewDecoder(strings.NewReader(w.Body.String())).Decode(&k); err != nil {
		t.Fatal(err)
	}
	pruefe(w, k)
	var alle []karteAnsicht
	w = anfrage(h, "GET", "/api/karten", "")
	if err := json.NewDecoder(strings.NewReader(w.Body.String())).Decode(&alle); err != nil || len(alle) != 1 {
		t.Fatalf("%v %s", err, w.Body)
	}
	pruefe(w, alle[0])
}
