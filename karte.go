package main

import (
	"math"
	"time"
)

const (
	startFaktor  = 2.5
	minFaktor    = 1.3
	maxIntervall = 36500 // Tage
)

// Bewertungen einer Antwort.
const (
	Nochmal = 1
	Schwer  = 2
	Gut     = 3
	Einfach = 4
)

// Zeile ist eine einzutippende Lücke einer Karte. Ohne Hinweis ist sie ein
// englischer Text, den man sprechen soll.
type Zeile struct {
	Hinweis string `json:"hinweis"`
	Antwort string `json:"antwort"`
	Zusatz  string `json:"zusatz,omitempty"` // erst nach dem Prüfen sichtbar
}

func (z Zeile) Sprechen() bool { return z.Hinweis == "" }

// Karte ist eine Vokabel oder ein Lückentext mit ihrem Lernstand.
type Karte struct {
	ID           int       `json:"id"`
	Vorderseite  string    `json:"vorderseite"`
	Rueckseite   string    `json:"rueckseite"`
	Zeilen       []Zeile   `json:"zeilen,omitempty"` // bei Lückentexten, dann ist die Vorderseite der Titel
	Stapel       string    `json:"stapel,omitempty"`
	Faktor       float64   `json:"faktor"`
	Intervall    int       `json:"intervall"` // in Tagen
	Wiederholung int       `json:"wiederholung"`
	Faellig      time.Time `json:"faellig"`
}

// Bewerten plant die nächste Abfrage nach einem vereinfachten SM-2.
// Die Note muss zwischen Nochmal und Einfach liegen.
func (k *Karte) Bewerten(note int, jetzt time.Time) {
	if note == Nochmal {
		k.Wiederholung, k.Intervall = 0, 0
		k.Faktor = max(minFaktor, k.Faktor-0.2)
		k.Faellig = jetzt.Add(10 * time.Minute)
		return
	}

	alt := float64(k.Intervall)
	neu := 0.0
	switch {
	case k.Wiederholung == 0 && note == Einfach:
		neu = 4
	case k.Wiederholung == 0:
		neu = 1
	case note == Schwer:
		neu = math.Ceil(alt * 1.2)
	case note == Gut && k.Wiederholung == 1:
		neu = 6
	case note == Gut:
		neu = math.Round(alt * k.Faktor)
	default:
		neu = math.Round(alt * k.Faktor * 1.3)
		if k.Wiederholung == 1 {
			neu = max(neu, 8) // nie kürzer als bei Gut
		}
	}
	k.Intervall = int(min(neu, maxIntervall))

	switch note {
	case Schwer:
		k.Faktor = max(minFaktor, k.Faktor-0.15)
	case Einfach:
		k.Faktor += 0.15
	}
	k.Wiederholung++

	// Fällig ab Tagesbeginn, damit die Uhrzeit des Lernens keine Rolle spielt.
	j, m, t := jetzt.Date()
	k.Faellig = time.Date(j, m, t+k.Intervall, 0, 0, 0, 0, jetzt.Location())
}
