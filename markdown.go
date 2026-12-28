package main

import (
	"bytes"
	"html"
	"log"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/util"
)

// Die Felder einer Karte sind einzeilig. Deshalb gibt es nur fett, kursiv und
// Code, und "1. Lektion" wird nicht zur Liste. HTML, Links und Bilder bleiben
// gewöhnlicher Text, damit eine Karte weder Skripte noch fremde Inhalte lädt.
var markdown = goldmark.New(goldmark.WithParser(parser.NewParser(
	parser.WithBlockParsers(util.Prioritized(parser.NewParagraphParser(), 100)),
	parser.WithInlineParsers(
		util.Prioritized(parser.NewCodeSpanParser(), 100),
		util.Prioritized(parser.NewEmphasisParser(), 200),
	),
)))

// alsHTML wandelt einen Kartentext in HTML ohne umgebenden Absatz um.
func alsHTML(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	var b bytes.Buffer
	if err := markdown.Convert([]byte(text), &b); err != nil {
		log.Println("Markdown:", err)
		return html.EscapeString(text)
	}
	aus := strings.TrimSpace(b.String())
	return strings.TrimSuffix(strings.TrimPrefix(aus, "<p>"), "</p>")
}

// karteAnsicht ergänzt eine Karte für den Browser um fertiges HTML.
// Antworten bleiben reiner Text, weil sie mit der Eingabe verglichen werden.
type karteAnsicht struct {
	Karte
	VorderseiteHTML string         `json:"vorderseiteHtml"`
	Zeilen          []zeileAnsicht `json:"zeilen,omitempty"` // ersetzt Karte.Zeilen
}

type zeileAnsicht struct {
	Zeile
	HinweisHTML string `json:"hinweisHtml"`
	ZusatzHTML  string `json:"zusatzHtml,omitempty"`
	Sprechen    bool   `json:"sprechen,omitempty"`
}

func ansicht(k Karte) karteAnsicht {
	a := karteAnsicht{Karte: k, VorderseiteHTML: alsHTML(k.Vorderseite)}
	for _, z := range k.Zeilen {
		a.Zeilen = append(a.Zeilen, zeileAnsicht{z, alsHTML(z.Hinweis), alsHTML(z.Zusatz), z.Sprechen()})
	}
	return a
}
