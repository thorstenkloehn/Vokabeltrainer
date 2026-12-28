package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"
	"time"
)

var errNichtGefunden = errors.New("Karte nicht gefunden")

type daten struct {
	NaechsteID int     `json:"naechsteId"`
	Karten     []Karte `json:"karten"`
}

// Speicher hält alle Karten im Arbeitsspeicher und sichert sie als JSON-Datei.
type Speicher struct {
	mu   sync.Mutex
	pfad string
	d    daten
}

// LadeSpeicher liest die Datei. Fehlt sie, beginnt eine leere Sammlung.
func LadeSpeicher(pfad string) (*Speicher, error) {
	s := &Speicher{pfad: pfad, d: daten{NaechsteID: 1, Karten: []Karte{}}}
	inhalt, err := os.ReadFile(pfad)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(inhalt, &s.d); err != nil {
		return nil, fmt.Errorf("%s ist beschädigt: %w", pfad, err)
	}
	if s.d.Karten == nil {
		s.d.Karten = []Karte{}
	}
	for _, k := range s.d.Karten {
		s.d.NaechsteID = max(s.d.NaechsteID, k.ID+1)
	}
	return s, nil
}

// aendern wendet f auf eine Kopie an. Erst wenn sie sicher auf der
// Platte liegt, wird sie übernommen.
func (s *Speicher) aendern(f func(*daten) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	neu := daten{NaechsteID: s.d.NaechsteID, Karten: slices.Clone(s.d.Karten)}
	if err := f(&neu); err != nil {
		return err
	}
	if err := schreibe(s.pfad, neu); err != nil {
		return err
	}
	s.d = neu
	return nil
}

// schreibe ersetzt die Datei atomar.
func schreibe(pfad string, d daten) error {
	inhalt, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := pfad + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(inhalt)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(tmp, pfad)
}

func (s *Speicher) Alle() []Karte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.d.Karten)
}

func (s *Speicher) Neu(vorne, hinten, stapel string, jetzt time.Time) (Karte, error) {
	var k Karte
	err := s.aendern(func(d *daten) error {
		k = Karte{ID: d.NaechsteID, Vorderseite: vorne, Rueckseite: hinten, Stapel: stapel,
			Faktor: startFaktor, Faellig: jetzt}
		d.NaechsteID++
		d.Karten = append(d.Karten, k)
		return nil
	})
	return k, err
}

func (s *Speicher) Loeschen(id int) error {
	return s.aendern(func(d *daten) error {
		i := index(d.Karten, id)
		if i < 0 {
			return errNichtGefunden
		}
		d.Karten = slices.Delete(d.Karten, i, i+1)
		return nil
	})
}

func (s *Speicher) Bewerten(id, note int, jetzt time.Time) (Karte, error) {
	var k Karte
	err := s.aendern(func(d *daten) error {
		i := index(d.Karten, id)
		if i < 0 {
			return errNichtGefunden
		}
		d.Karten[i].Bewerten(note, jetzt)
		k = d.Karten[i]
		return nil
	})
	return k, err
}

// Naechste liefert die am längsten fällige Karte.
// Ein leerer Stapelname steht für alle Stapel.
func (s *Speicher) Naechste(stapel string, jetzt time.Time) (Karte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	beste := -1
	for i, k := range s.d.Karten {
		if k.Faellig.After(jetzt) || (stapel != "" && k.Stapel != stapel) {
			continue
		}
		if beste < 0 || k.Faellig.Before(s.d.Karten[beste].Faellig) {
			beste = i
		}
	}
	if beste < 0 {
		return Karte{}, false
	}
	return s.d.Karten[beste], true
}

func index(karten []Karte, id int) int {
	return slices.IndexFunc(karten, func(k Karte) bool { return k.ID == id })
}

// Importieren fügt alle Karten auf einmal hinzu. Karten mit gleichem Inhalt
// werden übersprungen und behalten ihren Lernstand.
func (s *Speicher) Importieren(karten []Karte) (neu int, err error) {
	err = s.aendern(func(d *daten) error {
		for _, k := range karten {
			if slices.ContainsFunc(d.Karten, k.gleicherInhalt) {
				continue
			}
			k.ID = d.NaechsteID
			d.NaechsteID++
			d.Karten = append(d.Karten, k)
			neu++
		}
		return nil
	})
	return neu, err
}

func (k Karte) gleicherInhalt(b Karte) bool {
	return k.Stapel == b.Stapel && k.Vorderseite == b.Vorderseite &&
		k.Rueckseite == b.Rueckseite && slices.Equal(k.Zeilen, b.Zeilen)
}
