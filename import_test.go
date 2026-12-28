package main

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLiesText(t *testing.T) {
	text := "\ufeffIm Kurs\r\n{{c1::die Aufgabe, die Aufgaben::task, exercise}}\ttask, exercise – Die Aufgabe ist leicht.\r\n" +
		"{{c1::lernen::to learn}}\n\nZu Hause\n{{c1::abends::in the evening (regularly)}}    x"
	k, err := liesText(text, "S", jetzt)
	if err != nil {
		t.Fatal(err)
	}
	if len(k) != 2 || k[0].Vorderseite != "Im Kurs" || len(k[0].Zeilen) != 2 ||
		k[1].Vorderseite != "Zu Hause" || len(k[1].Zeilen) != 1 || k[1].Stapel != "S" {
		t.Fatalf("%+v", k)
	}
	want := Zeile{"task, exercise", "die Aufgabe, die Aufgaben", "task, exercise – Die Aufgabe ist leicht."}
	if k[0].Zeilen[0] != want {
		t.Errorf("%+v", k[0].Zeilen[0])
	}
}

func TestLiesTextFehler(t *testing.T) {
	for text, want := range map[string]string{
		" \n":                                   "keine Karten",
		"{{c1::a::b}}":                          "Zeile 1: über den Lücken fehlt",
		"Titel":                                 "Zeile 1: unter dem Titel",
		"A\n\nB\n{{c1::a::b}}":                  "Zeile 1: unter dem Titel",
		"A\n{{c1::a}}":                          "Zeile 2: erwartet",
		"A\n{{c1::a::b}}\nkaputt\n{{c1::c::d}}": "Zeile 3: erwartet",
		"A\n{{c1:: :: }}":                       "Zeile 2",
	} {
		if _, err := liesText(text, "", jetzt); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, erwartet %q", text, err, want)
		}
	}
}

func TestImportAPI(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "karten.db")
	s := oeffne(t, pfad, jetzt)
	h := neuerHandler(s, nil, fstest.MapFS{})
	gut := `{"stapel":"Kurs","text":"A\n{{c1::lernen::to learn}}\tx\n\nB\n{{c1::abends::in the evening}}\ty"}`

	schritte := []struct {
		methode, pfad, body string
		status              int
		enthaelt            string
	}{
		{"POST", "/api/import", `{"text":"A\n{{c1::a::b}}\nkaputt"}`, 400, "Zeile 3"},
		{"GET", "/api/karten", "", 200, "[]"}, // Fehler: nichts übernommen
		{"POST", "/api/import", gut, 200, `{"neu":2,"uebersprungen":0}`},
		{"POST", "/api/karten/1/bewertung", `{"note":3}`, 200, `"intervall":1`},
		{"POST", "/api/import", gut, 200, `{"neu":0,"uebersprungen":2}`},
		{"POST", "/api/karten", `{"vorderseite":"a","rueckseite":"b","stapel":"Andere"}`, 201, `"stapel":"Andere"`},
		{"GET", "/api/lernen?stapel=Kurs", "", 200, "abends"},
		{"GET", "/api/lernen?stapel=Andere", "", 200, `"id":3`},
		{"GET", "/api/lernen?stapel=Fehlt", "", 204, ""},
	}
	for _, x := range schritte {
		w := anfrage(h, x.methode, x.pfad, x.body)
		if w.Code != x.status || !strings.Contains(w.Body.String(), x.enthaelt) {
			t.Fatalf("%s %s: %d %s", x.methode, x.pfad, w.Code, w.Body)
		}
	}
	neu := oeffne(t, pfad, jetzt)
	if k := alle(t, neu); len(k) != 3 || k[0].Intervall != 1 || len(k[0].Zeilen) != 1 {
		t.Fatalf("nach Neustart: %+v", k)
	}
}

func TestSprechzeile(t *testing.T) {
	k, err := liesText("Sprechen\n{{sprechen::Hello}}\tHallo\n{{c1::lernen::to learn}}\n{{Sprechen::How are you?}}", "", jetzt)
	if err != nil {
		t.Fatal(err)
	}
	a := ansicht(k[0]).Zeilen
	if len(a) != 3 || !a[0].Sprechen || a[0].Antwort != "Hello" || a[0].Zusatz != "Hallo" ||
		a[1].Sprechen || !a[2].Sprechen || a[2].Antwort != "How are you?" {
		t.Errorf("%+v", a)
	}
	if text, ok := kartentext(k[0], "antwort", "2"); !ok || text != "How are you?" {
		t.Errorf("%q %v", text, ok)
	}
	if _, err := liesText("A\n{{sprechen::(leer)}}", "", jetzt); err == nil {
		t.Error("ohne Text: Fehler erwartet")
	}
}
