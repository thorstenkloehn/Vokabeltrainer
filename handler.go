package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxAnfrage = 1 << 20 // Bytes

// Ohne Lauterkennung (nil) geht alles außer der Aussprache.
func neuerHandler(s *Speicher, l *Lauterkennung, web fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("GET /api/karten", s.alleKarten)
	mux.HandleFunc("POST /api/karten", s.neueKarte)
	mux.HandleFunc("POST /api/import", s.importiere)
	mux.HandleFunc("DELETE /api/karten/{id}", s.loescheKarte)
	mux.HandleFunc("GET /api/lernen", s.naechsteKarte)
	mux.HandleFunc("POST /api/karten/{id}/bewertung", s.bewerteKarte)
	mux.HandleFunc("POST /api/karten/{id}/aussprache", aussprache(s, l))
	mux.HandleFunc("POST /api/lauterkennung", bereiteVor(l))
	// Verhindert, dass fremde Webseiten im Browser Karten ändern.
	return http.NewCrossOriginProtection().Handler(mux)
}

func (s *Speicher) alleKarten(w http.ResponseWriter, r *http.Request) {
	karten, err := s.Alle()
	if err != nil {
		speicherFehler(w, err)
		return
	}
	ansichten := make([]karteAnsicht, len(karten))
	for i, k := range karten {
		ansichten[i] = ansicht(k)
	}
	antworte(w, http.StatusOK, ansichten)
}

func (s *Speicher) neueKarte(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Vorderseite string `json:"vorderseite"`
		Rueckseite  string `json:"rueckseite"`
		Stapel      string `json:"stapel"`
	}
	if !lies(w, r, &e) {
		return
	}
	vorne, hinten := strings.TrimSpace(e.Vorderseite), strings.TrimSpace(e.Rueckseite)
	if vorne == "" || hinten == "" {
		fehler(w, http.StatusBadRequest, "Vorder- und Rückseite dürfen nicht leer sein")
		return
	}
	k, err := s.Neu(vorne, hinten, strings.TrimSpace(e.Stapel), time.Now())
	if err != nil {
		speicherFehler(w, err)
		return
	}
	antworte(w, http.StatusCreated, ansicht(k))
}

func (s *Speicher) loescheKarte(w http.ResponseWriter, r *http.Request) {
	id, ok := liesID(w, r)
	if !ok {
		return
	}
	if err := s.Loeschen(id); err != nil {
		speicherFehler(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Speicher) naechsteKarte(w http.ResponseWriter, r *http.Request) {
	k, ok, err := s.Naechste(r.URL.Query().Get("stapel"), time.Now())
	if err != nil {
		speicherFehler(w, err)
		return
	}
	if !ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	antworte(w, http.StatusOK, ansicht(k))
}

func (s *Speicher) bewerteKarte(w http.ResponseWriter, r *http.Request) {
	id, ok := liesID(w, r)
	if !ok {
		return
	}
	var e struct {
		Note int `json:"note"`
	}
	if !lies(w, r, &e) {
		return
	}
	if e.Note < Nochmal || e.Note > Einfach {
		fehler(w, http.StatusBadRequest, "Die Note muss zwischen 1 und 4 liegen")
		return
	}
	k, err := s.Bewerten(id, e.Note, time.Now())
	if err != nil {
		speicherFehler(w, err)
		return
	}
	antworte(w, http.StatusOK, ansicht(k))
}

func liesID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fehler(w, http.StatusBadRequest, "Ungültige Karten-ID")
		return 0, false
	}
	return id, true
}

func lies(w http.ResponseWriter, r *http.Request, ziel any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxAnfrage)
	if err := json.NewDecoder(r.Body).Decode(ziel); err != nil {
		fehler(w, http.StatusBadRequest, "Ungültige Anfrage")
		return false
	}
	return true
}

func antworte(w http.ResponseWriter, status int, wert any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(wert); err != nil {
		log.Println("Antwort senden:", err)
	}
}

func fehler(w http.ResponseWriter, status int, text string) {
	antworte(w, status, map[string]string{"fehler": text})
}

func speicherFehler(w http.ResponseWriter, err error) {
	if errors.Is(err, errNichtGefunden) {
		fehler(w, http.StatusNotFound, err.Error())
		return
	}
	log.Println("Datenbank:", err)
	fehler(w, http.StatusInternalServerError, "Zugriff auf die Datenbank fehlgeschlagen")
}

func (s *Speicher) importiere(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Stapel string `json:"stapel"`
		Text   string `json:"text"`
	}
	if !lies(w, r, &e) {
		return
	}
	karten, err := liesText(e.Text, strings.TrimSpace(e.Stapel), time.Now())
	if err != nil {
		fehler(w, http.StatusBadRequest, err.Error())
		return
	}
	neu, err := s.Importieren(karten)
	if err != nil {
		speicherFehler(w, err)
		return
	}
	antworte(w, http.StatusOK, map[string]int{"neu": neu, "uebersprungen": len(karten) - neu})
}
