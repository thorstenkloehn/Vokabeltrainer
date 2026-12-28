// Vokabeltrainer mit zeitversetzter Wiederholung und Weboberfläche.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Dateien der Lauterkennung, siehe README.
const (
	lautProgramm  = "lauterkennung/lauterkennung"
	lautModell    = "modelle/model.onnx"
	lautVokabular = "modelle/vocab.json"
)

//go:embed web
var webDateien embed.FS

func main() {
	adresse := flag.String("adresse", "127.0.0.1:8080", "Adresse des Servers")
	datei := flag.String("datei", "karten.db", "SQLite-Datenbank mit den Karten")
	uebernehmen := flag.String("uebernehmen", "", "frühere karten.json in eine leere Datenbank einlesen und beenden")
	aufnahme := flag.String("laute", "", "Laute einer WAV-Datei (16 kHz, mono, 16 Bit) ausgeben und beenden")
	flag.Parse()

	if *aufnahme != "" {
		if err := zeigeLaute(*aufnahme); err != nil {
			log.Fatal(err)
		}
		return
	}

	s, err := OeffneSpeicher(*datei, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	if *uebernehmen != "" {
		n, err := s.UebernehmeJSON(*uebernehmen)
		if err != nil {
			log.Fatal(err)
		}
		if err := s.Schliessen(); err != nil {
			log.Fatal(err)
		}
		log.Printf("%d Karten aus %s nach %s übernommen", n, *uebernehmen, *datei)
		return
	}

	web, err := fs.Sub(webDateien, "web")
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:              *adresse,
		Handler:           neuerHandler(s, findeLauterkennung(), web),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Printf("Vokabeltrainer läuft auf http://%s", *adresse)
	log.Fatal(srv.ListenAndServe())
}

func zeigeLaute(datei string) error {
	b, err := os.ReadFile(datei)
	if err != nil {
		return err
	}
	ton, err := liesWAV(b)
	if err != nil {
		return err
	}
	l, err := NeueLauterkennung(lautProgramm, lautModell, lautVokabular)
	if err != nil {
		return err
	}
	defer l.Schliessen()
	laute, err := l.Erkenne(ton)
	if err != nil {
		return err
	}
	fmt.Println(strings.Join(laute, " "))
	return nil
}

// findeLauterkennung liefert nil, wenn die Lauterkennung nicht eingerichtet ist.
func findeLauterkennung() *Lauterkennung {
	for _, datei := range []string{lautProgramm, lautModell} {
		if _, err := os.Stat(datei); err != nil {
			log.Println("Ohne Lauterkennung:", err)
			return nil
		}
	}
	l, err := NeueLauterkennung(lautProgramm, lautModell, lautVokabular)
	if err != nil {
		log.Println("Ohne Lauterkennung:", err)
		return nil
	}
	return l
}
