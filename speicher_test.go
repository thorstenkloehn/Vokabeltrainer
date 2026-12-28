package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func oeffne(t *testing.T, pfad string, wann time.Time) *Speicher {
	t.Helper()
	s, err := OeffneSpeicher(pfad, wann)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Schliessen() })
	return s
}

func alle(t *testing.T, s *Speicher) []Karte {
	t.Helper()
	k, err := s.Alle()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestVerlaufBleibtNachLoeschen(t *testing.T) {
	s := oeffne(t, filepath.Join(t.TempDir(), "k.db"), jetzt)
	k, err := s.Importieren([]Karte{{Vorderseite: "T", Faktor: 2.5, Faellig: jetzt, Zeilen: []Zeile{{"a", "b", ""}}}})
	if err != nil || k != 1 {
		t.Fatal(k, err)
	}
	for _, note := range []int{1, 3} {
		if _, err := s.Bewerten(1, note, jetzt); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Loeschen(1); err != nil {
		t.Fatal(err)
	}
	var zeilen, verlauf int
	if err := s.db.QueryRow("SELECT (SELECT count(*) FROM zeilen), (SELECT count(*) FROM verlauf)").Scan(&zeilen, &verlauf); err != nil {
		t.Fatal(err)
	}
	if zeilen != 0 || verlauf != 2 {
		t.Errorf("%d Zeilen, %d Verlauf; erwartet 0 und 2", zeilen, verlauf)
	}
	if neu, err := s.Neu("x", "y", "", jetzt); err != nil || neu.ID != 2 {
		t.Errorf("ID wiederverwendet: %+v, %v", neu, err)
	}
}

func TestSicherung(t *testing.T) {
	ordner := filepath.Join(t.TempDir(), "Ordner mit % und ?")
	if err := os.Mkdir(ordner, 0o700); err != nil {
		t.Fatal(err)
	}
	pfad := filepath.Join(ordner, "karten.db")
	s := oeffne(t, pfad, jetzt)
	if _, err := s.Neu("house", "Haus", "", jetzt); err != nil {
		t.Fatal(err)
	}
	s.Schliessen()
	fremd := filepath.Join(ordner, sicherungOrdner, "karten-wichtig.db")
	for tag := range 35 {
		for range 2 { // zweiter Start am selben Tag
			oeffne(t, pfad, jetzt.AddDate(0, 0, tag)).Schliessen()
		}
		if tag == 0 {
			if err := os.WriteFile(fremd, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	dateien, err := os.ReadDir(filepath.Join(ordner, sicherungOrdner))
	if err != nil {
		t.Fatal(err)
	}
	if len(dateien) != maxSicherungen+1 {
		t.Fatalf("%d Dateien", len(dateien))
	}
	if _, err := os.Stat(fremd); err != nil {
		t.Error("fremde Datei gelöscht")
	}
	letzte := filepath.Join(ordner, sicherungOrdner, "karten-"+jetzt.AddDate(0, 0, 34).Format(datumsformat)+".db")
	if k := alle(t, oeffne(t, letzte, jetzt)); len(k) != 1 || k[0].Rueckseite != "Haus" {
		t.Errorf("Sicherung: %+v", k)
	}
}

func TestUebernehmeJSON(t *testing.T) {
	ordner := t.TempDir()
	quelle := filepath.Join(ordner, "karten.json")
	inhalt := `{"naechsteId":11,"karten":[
	 {"id":1,"vorderseite":"start","rueckseite":"start","faktor":2.65,"intervall":4,"wiederholung":1,"faellig":"2027-01-01T00:00:00+01:00"},
	 {"id":10,"vorderseite":"T","rueckseite":"","zeilen":[{"hinweis":"a","antwort":"b","zusatz":"c"},{"hinweis":"d","antwort":"e"}],"faktor":2.5,"intervall":0,"wiederholung":0,"faellig":"2026-12-28T04:04:06.4+01:00"}]}`
	if err := os.WriteFile(quelle, []byte(inhalt), 0o600); err != nil {
		t.Fatal(err)
	}
	s := oeffne(t, filepath.Join(ordner, "k.db"), jetzt)
	if n, err := s.UebernehmeJSON(quelle); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	k := alle(t, s)
	faellig, _ := time.Parse(time.RFC3339, "2027-01-01T00:00:00+01:00")
	if len(k) != 2 || k[0].Faktor != 2.65 || k[0].Intervall != 4 || !k[0].Faellig.Equal(faellig) ||
		k[1].ID != 10 || fmt.Sprint(k[1].Zeilen) != "[{a b c} {d e }]" {
		t.Fatalf("%+v", k)
	}
	if _, err := s.UebernehmeJSON(quelle); err == nil {
		t.Error("zweite Übernahme muss abgelehnt werden")
	}
}

func TestUngeeigneteDatei(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "k.db")
	if err := os.WriteFile(pfad, []byte(strings.Repeat("{kaputt}", 200)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := OeffneSpeicher(pfad, jetzt); err == nil {
		t.Error("beschädigte Datei: Fehler erwartet")
	}

	pfad = filepath.Join(t.TempDir(), "neu.db")
	s := oeffne(t, pfad, jetzt)
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	s.Schliessen()
	if _, err := OeffneSpeicher(pfad, jetzt); err == nil || !strings.Contains(err.Error(), "Version 99") {
		t.Errorf("neuere Version: %v", err)
	}
}
