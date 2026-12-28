package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var errNichtGefunden = errors.New("Karte nicht gefunden")

const (
	dbVersion       = 1 // steht als user_version in der Datenbank
	maxSicherungen  = 30
	datumsformat    = "2006-01-02"
	sicherungOrdner = "sicherung"
)

// Zeitpunkte sind Millisekunden seit 1970 (UTC).
const schema = `
CREATE TABLE karten (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  stapel       TEXT    NOT NULL,
  vorderseite  TEXT    NOT NULL,
  rueckseite   TEXT    NOT NULL,
  faktor       REAL    NOT NULL,
  intervall    INTEGER NOT NULL,
  wiederholung INTEGER NOT NULL,
  faellig      INTEGER NOT NULL
);
CREATE INDEX karten_faellig ON karten(faellig);
CREATE TABLE zeilen (
  karte   INTEGER NOT NULL REFERENCES karten(id) ON DELETE CASCADE,
  nr      INTEGER NOT NULL,
  hinweis TEXT    NOT NULL,
  antwort TEXT    NOT NULL,
  zusatz  TEXT    NOT NULL,
  PRIMARY KEY (karte, nr)
);
-- Bleibt auch nach dem Löschen einer Karte erhalten, IDs werden nie neu vergeben.
CREATE TABLE verlauf (
  id    INTEGER PRIMARY KEY,
  karte INTEGER NOT NULL,
  note  INTEGER NOT NULL,
  zeit  INTEGER NOT NULL
);`

// Speicher sichert Karten und Lernverlauf in einer SQLite-Datenbank.
type Speicher struct {
	db *sql.DB
}

// OeffneSpeicher öffnet die Datenbank oder legt sie an. Eine vorhandene wird
// zuvor einmal am Tag gesichert.
func OeffneSpeicher(pfad string, jetzt time.Time) (*Speicher, error) {
	pfad, err := filepath.Abs(pfad)
	if err != nil {
		return nil, err
	}
	// Selbst anlegen, damit nur der eigene Benutzer sie lesen darf.
	f, err := os.OpenFile(pfad, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}

	optionen := url.Values{
		"_pragma": {"busy_timeout(5000)", "foreign_keys(1)"},
		"_txlock": {"immediate"},
	}
	quelle := "file:" + (&url.URL{Path: pfad}).EscapedPath() + "?" + optionen.Encode()
	db, err := sql.Open("sqlite", quelle)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Speicher{db}
	if err := s.vorbereiten(pfad, jetzt); err != nil {
		return nil, errors.Join(fmt.Errorf("%s: %w", pfad, err), db.Close())
	}
	return s, nil
}

func (s *Speicher) Schliessen() error { return s.db.Close() }

func (s *Speicher) vorbereiten(pfad string, jetzt time.Time) error {
	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch {
	case version > dbVersion:
		return fmt.Errorf("die Datenbank hat Version %d, dieses Programm kennt nur %d", version, dbVersion)
	case version == 0:
		return s.aendern(func(tx *sql.Tx) error {
			_, err := tx.Exec(schema + fmt.Sprintf("PRAGMA user_version = %d;", dbVersion))
			return err
		})
	}
	if err := s.sichere(pfad, jetzt); err != nil {
		log.Println("WARNUNG: Sicherung fehlgeschlagen:", err)
	}
	return nil
}

// sichere legt höchstens eine Sicherung pro Tag an und behält die neuesten.
func (s *Speicher) sichere(pfad string, jetzt time.Time) error {
	ordner := filepath.Join(filepath.Dir(pfad), sicherungOrdner)
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		return err
	}
	name := strings.TrimSuffix(filepath.Base(pfad), filepath.Ext(pfad)) + "-"
	ziel := filepath.Join(ordner, name+jetzt.Format(datumsformat)+".db")
	if _, err := os.Stat(ziel); err == nil {
		return nil
	}
	tmp := ziel + ".tmp"
	if err := os.Remove(tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := s.db.Exec("VACUUM INTO ?", tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, ziel); err != nil {
		return err
	}

	eintraege, err := os.ReadDir(ordner) // nach Namen und damit nach Datum sortiert
	if err != nil {
		return err
	}
	var alte []string
	for _, e := range eintraege {
		rest, ok := strings.CutPrefix(e.Name(), name)
		datum, istDB := strings.CutSuffix(rest, ".db")
		if _, err := time.Parse(datumsformat, datum); ok && istDB && err == nil {
			alte = append(alte, e.Name())
		}
	}
	for len(alte) > maxSicherungen {
		if err := os.Remove(filepath.Join(ordner, alte[0])); err != nil {
			return err
		}
		alte = alte[1:]
	}
	return nil
}

// aendern führt f ganz oder gar nicht aus.
func (s *Speicher) aendern(f func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // nach Commit wirkungslos
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

type abfrager interface {
	Query(string, ...any) (*sql.Rows, error)
}

// ladeKarten liest Karten samt Zeilen. auswahl ist der SQL-Teil nach "FROM karten".
func ladeKarten(q abfrager, auswahl string, werte ...any) ([]Karte, error) {
	karten := []Karte{}
	stelle := map[int]int{}
	err := jede(q, func(r *sql.Rows) error {
		var k Karte
		var faellig int64
		if err := r.Scan(&k.ID, &k.Stapel, &k.Vorderseite, &k.Rueckseite,
			&k.Faktor, &k.Intervall, &k.Wiederholung, &faellig); err != nil {
			return err
		}
		k.Faellig = time.UnixMilli(faellig)
		stelle[k.ID] = len(karten)
		karten = append(karten, k)
		return nil
	}, `SELECT id, stapel, vorderseite, rueckseite, faktor, intervall, wiederholung, faellig
		FROM karten `+auswahl, werte...)
	if err != nil || len(karten) == 0 {
		return karten, err
	}
	err = jede(q, func(r *sql.Rows) error {
		var id int
		var z Zeile
		if err := r.Scan(&id, &z.Hinweis, &z.Antwort, &z.Zusatz); err != nil {
			return err
		}
		if i, ok := stelle[id]; ok {
			karten[i].Zeilen = append(karten[i].Zeilen, z)
		}
		return nil
	}, `SELECT karte, hinweis, antwort, zusatz FROM zeilen
		WHERE karte IN (SELECT id FROM karten `+auswahl+`) ORDER BY karte, nr`, werte...)
	return karten, err
}

func jede(q abfrager, f func(*sql.Rows) error, abfrage string, werte ...any) error {
	r, err := q.Query(abfrage, werte...)
	if err != nil {
		return err
	}
	defer r.Close()
	for r.Next() {
		if err := f(r); err != nil {
			return err
		}
	}
	return r.Err()
}

// fuegeEin speichert eine Karte. Mit ID 0 vergibt die Datenbank eine neue.
func fuegeEin(tx *sql.Tx, k *Karte) error {
	var id any
	if k.ID != 0 {
		id = k.ID
	}
	erg, err := tx.Exec(`INSERT INTO karten
		(id, stapel, vorderseite, rueckseite, faktor, intervall, wiederholung, faellig)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, k.Stapel, k.Vorderseite, k.Rueckseite, k.Faktor, k.Intervall, k.Wiederholung,
		k.Faellig.UnixMilli())
	if err != nil {
		return err
	}
	neu, err := erg.LastInsertId()
	if err != nil {
		return err
	}
	k.ID = int(neu)
	for nr, z := range k.Zeilen {
		if _, err := tx.Exec("INSERT INTO zeilen (karte, nr, hinweis, antwort, zusatz) VALUES (?, ?, ?, ?, ?)",
			k.ID, nr, z.Hinweis, z.Antwort, z.Zusatz); err != nil {
			return err
		}
	}
	return nil
}

func (s *Speicher) Alle() ([]Karte, error) {
	return ladeKarten(s.db, "ORDER BY id")
}

func (s *Speicher) Karte(id int) (Karte, error) {
	karten, err := ladeKarten(s.db, "WHERE id = ?", id)
	if err != nil {
		return Karte{}, err
	}
	if len(karten) == 0 {
		return Karte{}, errNichtGefunden
	}
	return karten[0], nil
}

func (s *Speicher) Neu(vorne, hinten, stapel string, jetzt time.Time) (Karte, error) {
	k := Karte{Vorderseite: vorne, Rueckseite: hinten, Stapel: stapel,
		Faktor: startFaktor, Faellig: jetzt}
	err := s.aendern(func(tx *sql.Tx) error { return fuegeEin(tx, &k) })
	return k, err
}

func (s *Speicher) Loeschen(id int) error {
	erg, err := s.db.Exec("DELETE FROM karten WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := erg.RowsAffected()
	if err == nil && n == 0 {
		return errNichtGefunden
	}
	return err
}

// Bewerten plant die Karte neu und hält die Bewertung im Verlauf fest.
func (s *Speicher) Bewerten(id, note int, jetzt time.Time) (Karte, error) {
	var k Karte
	err := s.aendern(func(tx *sql.Tx) error {
		karten, err := ladeKarten(tx, "WHERE id = ?", id)
		if err != nil {
			return err
		}
		if len(karten) == 0 {
			return errNichtGefunden
		}
		k = karten[0]
		k.Bewerten(note, jetzt)
		if _, err := tx.Exec("UPDATE karten SET faktor = ?, intervall = ?, wiederholung = ?, faellig = ? WHERE id = ?",
			k.Faktor, k.Intervall, k.Wiederholung, k.Faellig.UnixMilli(), id); err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO verlauf (karte, note, zeit) VALUES (?, ?, ?)", id, note, jetzt.UnixMilli())
		return err
	})
	return k, err
}

// Naechste liefert die am längsten fällige Karte.
// Ein leerer Stapelname steht für alle Stapel.
func (s *Speicher) Naechste(stapel string, jetzt time.Time) (Karte, bool, error) {
	karten, err := ladeKarten(s.db,
		"WHERE faellig <= ?1 AND (?2 = '' OR stapel = ?2) ORDER BY faellig, id LIMIT 1",
		jetzt.UnixMilli(), stapel)
	if err != nil || len(karten) == 0 {
		return Karte{}, false, err
	}
	return karten[0], true, nil
}

// Importieren fügt alle Karten auf einmal hinzu. Karten mit gleichem Inhalt
// werden übersprungen und behalten ihren Lernstand.
func (s *Speicher) Importieren(karten []Karte) (neu int, err error) {
	err = s.aendern(func(tx *sql.Tx) error {
		vorhanden, err := ladeKarten(tx, "")
		if err != nil {
			return err
		}
		for _, k := range karten {
			if slices.ContainsFunc(vorhanden, k.gleicherInhalt) {
				continue
			}
			if err := fuegeEin(tx, &k); err != nil {
				return err
			}
			vorhanden = append(vorhanden, k)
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

// UebernehmeJSON liest die frühere karten.json samt Lernstand in eine noch
// leere Datenbank ein. Die JSON-Datei bleibt unverändert.
func (s *Speicher) UebernehmeJSON(pfad string) (int, error) {
	inhalt, err := os.ReadFile(pfad)
	if err != nil {
		return 0, err
	}
	var alt struct {
		Karten []Karte `json:"karten"`
	}
	if err := json.Unmarshal(inhalt, &alt); err != nil {
		return 0, fmt.Errorf("%s: %w", pfad, err)
	}
	err = s.aendern(func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM karten").Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errors.New("die Datenbank enthält schon Karten")
		}
		for _, k := range alt.Karten {
			if err := fuegeEin(tx, &k); err != nil {
				return err
			}
		}
		return nil
	})
	return len(alt.Karten), err
}
