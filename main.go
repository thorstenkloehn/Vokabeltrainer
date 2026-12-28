// Vokabeltrainer mit zeitversetzter Wiederholung und Weboberfläche.
package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"time"
)

//go:embed web
var webDateien embed.FS

func main() {
	adresse := flag.String("adresse", "127.0.0.1:8080", "Adresse des Servers")
	datei := flag.String("datei", "karten.json", "Datei mit den Karten")
	flag.Parse()

	s, err := LadeSpeicher(*datei)
	if err != nil {
		log.Fatal(err)
	}
	web, err := fs.Sub(webDateien, "web")
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr:              *adresse,
		Handler:           neuerHandler(s, web),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Printf("Vokabeltrainer läuft auf http://%s", *adresse)
	log.Fatal(srv.ListenAndServe())
}
