package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// {{c1::Antwort::Hinweis}}, danach ein Tabulator und der Zusatz.
var luecke = regexp.MustCompile(`^\{\{c1::(.+?)::(.+?)\}\}(?:\s+(.*))?$`)

func liesZeile(zeile string) (Zeile, error) {
	t := luecke.FindStringSubmatch(zeile)
	if t == nil {
		return Zeile{}, errors.New("erwartet {{c1::Antwort::Hinweis}}, Tabulator, Zusatz")
	}
	z := Zeile{
		Hinweis: strings.TrimSpace(t[2]),
		Antwort: strings.TrimSpace(t[1]),
		Zusatz:  strings.TrimSpace(t[3]),
	}
	if z.Hinweis == "" || z.Antwort == "" {
		return Zeile{}, errors.New("Antwort oder Hinweis ist leer")
	}
	return z, nil
}

// liesText liest Karten aus einer Titelzeile und den Lücken darunter.
// Vor jedem weiteren Titel steht eine Leerzeile. Fehler nennen die Zeilennummer.
func liesText(text, stapel string, jetzt time.Time) ([]Karte, error) {
	var karten []Karte
	titelNr, nr := 0, 0
	neuerTitel := true // am Anfang und nach einer Leerzeile

	pruefeLetzte := func() error {
		if n := len(karten); n > 0 && len(karten[n-1].Zeilen) == 0 {
			return fmt.Errorf("Zeile %d: unter dem Titel „%s“ stehen keine Lücken",
				titelNr, karten[n-1].Vorderseite)
		}
		return nil
	}

	for zeile := range strings.Lines(strings.TrimPrefix(text, "\ufeff")) {
		nr++
		zeile = strings.TrimSpace(zeile)
		if zeile == "" {
			neuerTitel = true
			continue
		}
		if neuerTitel && !strings.Contains(zeile, "{{") {
			if err := pruefeLetzte(); err != nil {
				return nil, err
			}
			karten = append(karten, Karte{Vorderseite: zeile, Stapel: stapel,
				Faktor: startFaktor, Faellig: jetzt})
			titelNr, neuerTitel = nr, false
			continue
		}
		neuerTitel = false
		z, err := liesZeile(zeile)
		if err != nil {
			return nil, fmt.Errorf("Zeile %d: %w", nr, err)
		}
		if len(karten) == 0 {
			return nil, fmt.Errorf("Zeile %d: über den Lücken fehlt der Titel", nr)
		}
		k := &karten[len(karten)-1]
		k.Zeilen = append(k.Zeilen, z)
	}
	if len(karten) == 0 {
		return nil, errors.New("Der Text enthält keine Karten")
	}
	return karten, pruefeLetzte()
}
