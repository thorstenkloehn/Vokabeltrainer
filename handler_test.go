package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func anfrage(h http.Handler, methode, pfad, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(methode, pfad, strings.NewReader(body)))
	return w
}

func TestAPI(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "karten.db")
	s := oeffne(t, pfad, jetzt)
	h := neuerHandler(s, nil, fstest.MapFS{})

	schritte := []struct {
		methode, pfad, body string
		status              int
		enthaelt            string
	}{
		{"GET", "/api/karten", "", 200, "[]"},
		{"GET", "/api/lernen", "", 204, ""},
		{"POST", "/api/karten", `{"vorderseite":" ","rueckseite":"x"}`, 400, "leer"},
		{"POST", "/api/karten", `kaputt`, 400, "Ungültige"},
		{"POST", "/api/karten", `{"vorderseite":"house","rueckseite":"Haus"}`, 201, `"id":1`},
		{"GET", "/api/lernen", "", 200, "house"},
		{"POST", "/api/karten/1/bewertung", `{"note":5}`, 400, "Note"},
		{"POST", "/api/karten/9/bewertung", `{"note":3}`, 404, "gefunden"},
		{"POST", "/api/karten/1/bewertung", `{"note":3}`, 200, `"intervall":1`},
		{"GET", "/api/lernen", "", 204, ""},
	}
	for _, x := range schritte {
		w := anfrage(h, x.methode, x.pfad, x.body)
		if w.Code != x.status || !strings.Contains(w.Body.String(), x.enthaelt) {
			t.Fatalf("%s %s: %d %s", x.methode, x.pfad, w.Code, w.Body)
		}
	}

	neu := oeffne(t, pfad, jetzt)
	if k := alle(t, neu); len(k) != 1 || k[0].Intervall != 1 {
		t.Fatalf("nach Neustart: %+v", k)
	}

	if w := anfrage(h, "DELETE", "/api/karten/1", ""); w.Code != 204 {
		t.Fatalf("Löschen: %d", w.Code)
	}
	if w := anfrage(h, "DELETE", "/api/karten/1", ""); w.Code != 404 {
		t.Fatalf("Zweites Löschen: %d", w.Code)
	}
}

func TestFremdeWebseiteAbgelehnt(t *testing.T) {
	s := oeffne(t, filepath.Join(t.TempDir(), "karten.db"), jetzt)
	r := httptest.NewRequest("POST", "/api/karten", strings.NewReader(`{"vorderseite":"a","rueckseite":"b"}`))
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	neuerHandler(s, nil, fstest.MapFS{}).ServeHTTP(w, r)
	if w.Code != 403 || len(alle(t, s)) != 0 {
		t.Fatalf("Status %d", w.Code)
	}
}
