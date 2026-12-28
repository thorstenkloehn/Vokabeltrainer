package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"math"
	"net/http"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Grenzen für die Wahrscheinlichkeit eines Lauts, gemessen an Aufnahmen
// amerikanischer Sprecher (siehe README).
const (
	grenzeGut      = 0.5
	grenzeUnsicher = 0.1
	minLautstaerke = 0.002 // Effektivwert, darunter ist es praktisch still
)

// verwechselbar sind die Laute, die statt des erwarteten gesprochen worden sein
// könnten: die amerikanischen und die, die Deutsche oft dafür einsetzen.
var verwechselbar = strings.Fields(`p b t d k ɡ f v θ ð s z ʃ ʒ tʃ dʒ h m n ŋ l ɹ w j ɾ ʔ
	i iː ɪ ᵻ e eɪ ɛ æ ə ɐ ʌ ɚ ɜː ɑː ɑ ɔ ɔː ɒ oʊ ʊ u uː aɪ aʊ ɔɪ
	ɑːɹ ɔːɹ oːɹ ɛɹ ɪɹ ʊɹ aɪɚ əl n̩ ʁ r x ç ts pf a aː ɛː eː oː y yː øː œ`)

// gleichwertig nennt zu einem erwarteten Laut Varianten, die im
// amerikanischen Englisch auch richtig sind oder nur anders geschrieben werden.
var gleichwertig = map[string][]string{
	"i": {"iː", "ɪ"}, "iː": {"i"}, "u": {"uː", "ʊ"}, "uː": {"u"},
	"ɪ": {"ᵻ"}, "ᵻ": {"ɪ", "ə", "ɐ", "i"},
	"ə": {"ɐ", "ʌ", "ᵻ", "ɪ"}, "ɐ": {"ə", "ʌ", "eɪ"}, "ʌ": {"ɐ", "ə"},
	"ɚ": {"ɜː"}, "ɜː": {"ɚ"},
	"ɑː": {"ɑ", "ɔ", "ɔː", "ɒ"}, "ɑ": {"ɑː", "ɔ", "ɔː", "ɒ"},
	"ɔ": {"ɔː", "ɑː", "ɑ", "ɒ"}, "ɔː": {"ɔ", "ɑː", "ɑ", "ɒ"},
	"eɪ": {"e"}, "oʊ": {"o"},
	"ɾ": {"t", "d"}, "ʔ": {"t"}, "t": {"ɾ", "ʔ"}, "d": {"ɾ"},
	"ɔːɹ": {"oːɹ"}, "oːɹ": {"ɔːɹ"}, "ʊɹ": {"ɔːɹ", "oːɹ", "ɜː", "ʊ", "uː"},
	"əl": {"l", "l̩"}, "n̩": {"n"},
}

// Lautnote ist das Ergebnis für einen erwarteten Laut.
type Lautnote struct {
	Laut    string  `json:"laut"`
	Wert    float64 `json:"wert"`              // Wahrscheinlichkeit von 0 bis 1
	Note    string  `json:"note"`              // gut, unsicher oder falsch
	Gehoert string  `json:"gehoert,omitempty"` // wahrscheinlichster anderer Laut, leer: fehlt
}

var errUnpassend = errors.New("Die Aufnahme passt nicht zum Text. Sprich ihn ganz und deutlich")

// bewerteLaute vergleicht für jeden Laut, wie gut die Aufnahme zur Lautfolge
// passt, wenn dort der richtige Laut, ein anderer oder gar keiner steht.
// Dabei zählen alle zeitlichen Zuordnungen (CTC), es gibt also keine festen Grenzen.
func bewerteLaute(logits [][]float32, soll []int, laute []string) ([]Lautnote, error) {
	z := neuesGitter(logits, soll)
	if math.IsInf(z.gesamt(), -1) {
		return nil, errUnpassend
	}
	nummer := make(map[string]int, len(laute))
	for i, l := range laute {
		nummer[l] = i
	}
	noten := make([]Lautnote, len(soll))
	for i, n := range soll {
		laut := laute[n]
		richtig := z.ersetzt(i, n)
		falsch := z.ohne(i)
		bester, gehoert := falsch, ""
		for _, v := range gleichwertig[laut] {
			if m, ok := nummer[v]; ok {
				richtig = logSumme(richtig, z.ersetzt(i, m))
			}
		}
		for _, v := range verwechselbar {
			m, ok := nummer[v]
			if !ok || v == laut || slices.Contains(gleichwertig[laut], v) {
				continue
			}
			x := z.ersetzt(i, m)
			falsch = logSumme(falsch, x)
			if x > bester {
				bester, gehoert = x, v
			}
		}
		e := Lautnote{Laut: laut, Wert: math.Exp(richtig - logSumme(richtig, falsch)), Note: "gut"}
		if e.Wert < grenzeGut {
			e.Note, e.Gehoert = "unsicher", gehoert
		}
		if e.Wert < grenzeUnsicher {
			e.Note = "falsch"
		}
		noten[i] = e
	}
	return noten, nil
}

// gitter enthält die CTC-Wahrscheinlichkeiten einer Lautfolge als Logarithmen.
// Zustand 2i+1 ist der Laut i, die geraden Zustände sind die Pausen dazwischen.
type gitter struct {
	soll []int
	p    [][]float64 // je Zeitschritt und Laut
	vor  [][]float64 // alles bis zum Zeitschritt, der im Zustand endet
	nach [][]float64 // alles ab dem Zeitschritt, der im Zustand beginnt
}

func neuesGitter(logits [][]float32, soll []int) *gitter {
	z := &gitter{soll: soll, p: make([][]float64, len(logits)),
		vor: make([][]float64, len(logits)), nach: make([][]float64, len(logits))}
	for t, zeile := range logits {
		z.p[t] = logSoftmax(zeile)
	}
	zustaende := 2*len(soll) + 1
	ende := len(logits) - 1
	for t := range logits {
		z.vor[t] = make([]float64, zustaende)
		for s := range z.vor[t] {
			x := math.Inf(-1)
			if t == 0 {
				if s <= 1 {
					x = 0
				}
			} else {
				x = z.vor[t-1][s]
				if s >= 1 {
					x = logSumme(x, z.vor[t-1][s-1])
				}
				if s >= 3 && s%2 == 1 && soll[s/2] != soll[s/2-1] {
					x = logSumme(x, z.vor[t-1][s-2])
				}
			}
			z.vor[t][s] = x + z.p[t][z.laut(s)]
		}
	}
	for t := ende; t >= 0; t-- {
		z.nach[t] = make([]float64, zustaende)
		for s := range z.nach[t] {
			x := math.Inf(-1)
			if t == ende {
				if s >= zustaende-2 {
					x = 0
				}
			} else {
				x = z.nach[t+1][s]
				if s+1 < zustaende {
					x = logSumme(x, z.nach[t+1][s+1])
				}
				if s+2 < zustaende && s%2 == 1 && soll[s/2] != soll[s/2+1] {
					x = logSumme(x, z.nach[t+1][s+2])
				}
			}
			z.nach[t][s] = x + z.p[t][z.laut(s)]
		}
	}
	return z
}

func (z *gitter) laut(zustand int) int {
	if zustand%2 == 0 {
		return leerLaut
	}
	return z.soll[zustand/2]
}

func (z *gitter) gesamt() float64 {
	return logSumme(z.nach[0][0], z.nach[0][1])
}

// ersetzt bewertet die Folge mit dem Laut n an der Stelle i.
func (z *gitter) ersetzt(i, n int) float64 {
	s, ende := 2*i+1, len(z.p)-1
	summe, hier := math.Inf(-1), math.Inf(-1)
	for t := range z.p {
		// hier: alles bis t, wobei t den neuen Laut enthält
		if t == 0 {
			if i == 0 {
				hier = 0
			}
		} else {
			hier = logSumme(hier, z.vor[t-1][s-1])
			if i > 0 && z.soll[i-1] != n {
				hier = logSumme(hier, z.vor[t-1][s-2])
			}
		}
		hier += z.p[t][n]
		weiter := math.Inf(-1)
		if t == ende {
			if i == len(z.soll)-1 {
				weiter = 0
			}
		} else {
			weiter = z.nach[t+1][s+1]
			if i+1 < len(z.soll) && z.soll[i+1] != n {
				weiter = logSumme(weiter, z.nach[t+1][s+2])
			}
		}
		summe = logSumme(summe, hier+weiter)
	}
	return summe
}

// ohne bewertet die Folge ohne den Laut an der Stelle i.
func (z *gitter) ohne(i int) float64 {
	s, ende := 2*i+1, len(z.p)-1
	letzter := i == len(z.soll)-1
	// bis: alles bis t, das vor dem ausgelassenen Laut endet
	bis := func(t int) float64 {
		x := z.vor[t][s-1]
		if i > 0 && (letzter || z.soll[i-1] != z.soll[i+1]) {
			x = logSumme(x, z.vor[t][s-2])
		}
		return x
	}
	if letzter {
		return bis(ende)
	}
	summe := math.Inf(-1)
	if i == 0 {
		summe = z.nach[0][s+2]
	}
	for t := range ende {
		summe = logSumme(summe, bis(t)+z.nach[t+1][s+2])
	}
	return summe
}

func logSumme(a, b float64) float64 {
	if a < b {
		a, b = b, a
	}
	if math.IsInf(b, -1) {
		return a
	}
	return a + math.Log1p(math.Exp(b-a))
}

func logSoftmax(zeile []float32) []float64 {
	groesster := float64(slices.Max(zeile))
	var summe float64
	for _, x := range zeile {
		summe += math.Exp(float64(x) - groesster)
	}
	neu := make([]float64, len(zeile))
	for i, x := range zeile {
		neu[i] = float64(x) - groesster - math.Log(summe)
	}
	return neu
}

var (
	htmlTag       = regexp.MustCompile(`<[^>]*>`)
	klammer       = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)
	sprachwechsel = regexp.MustCompile(`\([a-z-]+\)`)
	betonung      = strings.NewReplacer("ˈ", "", "ˌ", "", "\u200d", "")
)

// sprechtext entfernt aus einem Kartentext, was man nicht mitspricht:
// Markdown und Anmerkungen in Klammern.
func sprechtext(text string) string {
	text = html.UnescapeString(htmlTag.ReplaceAllString(alsHTML(text), ""))
	text = klammer.ReplaceAllString(text, " ")
	text = strings.NewReplacer("/", ", ", ";", ", ").Replace(text)
	return strings.Join(strings.Fields(text), " ")
}

// lautschrift lässt eSpeak NG die amerikanische Aussprache bestimmen.
func lautschrift(text string) (string, error) {
	// Der Text kommt über die Standardeingabe, damit er nie als Option gilt.
	cmd := exec.Command("espeak-ng", "-b", "1", "-v", "en-us", "-q", "--ipa", "--sep=_", "--stdin")
	cmd.Stdin = strings.NewReader(text)
	aus, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("espeak-ng: %w", err)
	}
	return string(aus), nil
}

// zerlege teilt die Ausgabe von eSpeak NG in Wörter aus Lautnummern.
func zerlege(schrift string, laute []string) [][]int {
	nummer := make(map[string]int, len(laute))
	laengster := 0
	for i, l := range laute {
		if i > letztesExtra {
			nummer[l] = i
			laengster = max(laengster, len([]rune(l)))
		}
	}
	schrift = betonung.Replace(sprachwechsel.ReplaceAllString(schrift, ""))
	var woerter [][]int
	for _, wort := range strings.Fields(schrift) {
		var w []int
		for teil := range strings.SplitSeq(wort, "_") {
			// Meist ist der Teil genau ein Laut, sonst zählt der längste passende Anfang.
			for r := []rune(teil); len(r) > 0; {
				n := min(laengster, len(r))
				for n > 0 && nummer[string(r[:n])] == 0 {
					n--
				}
				if n == 0 {
					log.Printf("Lautzeichen %q ist dem Modell unbekannt", r[0])
					n = 1
				} else {
					w = append(w, nummer[string(r[:n])])
				}
				r = r[n:]
			}
		}
		if len(w) > 0 {
			woerter = append(woerter, w)
		}
	}
	return woerter
}

type ausspracheErgebnis struct {
	Text    string       `json:"text"`
	Woerter [][]Lautnote `json:"woerter"`
	Gehoert []string     `json:"gehoert"` // erkannte Laute, unabhängig vom Text
}

// bewerteAussprache vergleicht eine Aufnahme mit dem englischen Text.
func (l *Lauterkennung) bewerteAussprache(text string, ton []float32) (ausspracheErgebnis, error) {
	e := ausspracheErgebnis{Text: text}
	schrift, err := lautschrift(text)
	if err != nil {
		return e, err
	}
	woerter := zerlege(schrift, l.laute)
	if len(woerter) == 0 {
		return e, errUnpassend
	}
	logits, err := l.Logits(ton)
	if err != nil {
		return e, err
	}
	e.Gehoert = dekodiere(logits, l.laute)
	noten, err := bewerteLaute(logits, slices.Concat(woerter...), l.laute)
	if err != nil {
		return e, err
	}
	for _, w := range woerter {
		e.Woerter = append(e.Woerter, noten[:len(w)])
		noten = noten[len(w):]
	}
	return e, nil
}

// kartentext liefert den Text, der gesprochen werden soll.
func kartentext(k Karte, feld, zeile string) (string, bool) {
	switch feld {
	case "vorderseite":
		return k.Vorderseite, true
	case "rueckseite":
		return k.Rueckseite, true
	}
	i, err := strconv.Atoi(zeile)
	if err != nil || i < 0 || i >= len(k.Zeilen) {
		return "", false
	}
	switch feld {
	case "hinweis":
		return k.Zeilen[i].Hinweis, true
	case "antwort":
		return k.Zeilen[i].Antwort, true
	}
	return "", false
}

// aussprache bewertet eine Aufnahme zu einer Karte. Der Rumpf ist roher Ton:
// 16 kHz, mono, 16 Bit, little endian. ?feld= und ?zeile= wählen den Text.
func aussprache(s *Speicher, l *Lauterkennung) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := liesID(w, r)
		if !ok {
			return
		}
		k, err := s.Karte(id)
		if err != nil {
			speicherFehler(w, err)
			return
		}
		text, ok := kartentext(k, r.URL.Query().Get("feld"), r.URL.Query().Get("zeile"))
		if text = sprechtext(text); !ok || text == "" {
			fehler(w, http.StatusBadRequest, "Hier gibt es keinen Text zum Sprechen")
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAnfrage))
		if err != nil {
			fehler(w, http.StatusBadRequest, "Die Aufnahme ist zu lang")
			return
		}
		ton := liesPCM(b)
		if len(ton) < abtastrate/5 {
			fehler(w, http.StatusBadRequest, "Die Aufnahme ist zu kurz")
			return
		}
		if lautstaerke(ton) < minLautstaerke {
			fehler(w, http.StatusBadRequest, "Es ist kaum etwas zu hören. Prüfe dein Mikrofon")
			return
		}
		if l == nil {
			fehler(w, http.StatusServiceUnavailable, "Die Lauterkennung ist nicht eingerichtet. Die Anleitung steht in der README.md")
			return
		}
		e, err := l.bewerteAussprache(text, ton)
		if errors.Is(err, errUnpassend) {
			fehler(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if err != nil {
			log.Println("Aussprache:", err)
			fehler(w, http.StatusInternalServerError, "Die Lauterkennung hat nicht funktioniert. Der Grund steht im Terminal")
			return
		}
		antworte(w, http.StatusOK, e)
	}
}

func liesPCM(b []byte) []float32 {
	werte := make([]int16, len(b)/2)
	binary.Read(bytes.NewReader(b), binary.LittleEndian, werte)
	ton := make([]float32, len(werte))
	for i, x := range werte {
		ton[i] = float32(x) / 32768
	}
	return ton
}

func lautstaerke(ton []float32) float64 {
	var summe float64
	for _, x := range ton {
		summe += float64(x) * float64(x)
	}
	return math.Sqrt(summe / float64(len(ton)))
}

// bereiteVor lädt das Modell, damit die erste Aufnahme nicht darauf wartet.
func bereiteVor(l *Lauterkennung) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if l != nil {
			if _, err := l.Logits(make([]float32, abtastrate/5)); err != nil {
				log.Println("Lauterkennung laden:", err)
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
