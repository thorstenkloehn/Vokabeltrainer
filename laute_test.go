package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"os"
	"slices"
	"testing"
)

func wav(rate uint32, kanaele uint16, werte []int16) []byte {
	var b bytes.Buffer
	schreibe := func(x any) { binary.Write(&b, binary.LittleEndian, x) }
	b.WriteString("RIFF\x00\x00\x00\x00WAVE")
	b.WriteString("LIST\x03\x00\x00\x00abc\x00") // ungerade Länge mit Füllbyte
	b.WriteString("fmt ")
	schreibe(uint32(16))
	schreibe([]uint16{1, kanaele})
	schreibe([]uint32{rate, rate * 2 * uint32(kanaele)})
	schreibe([]uint16{2 * kanaele, 16})
	b.WriteString("data")
	schreibe(uint32(2 * len(werte)))
	schreibe(werte)
	return b.Bytes()
}

func TestLiesWAV(t *testing.T) {
	ton, err := liesWAV(wav(16000, 1, []int16{0, 16384, -32768}))
	if err != nil || !slices.Equal(ton, []float32{0, 0.5, -1}) {
		t.Fatalf("ton = %v, err = %v", ton, err)
	}
	gut := wav(16000, 1, []int16{1, 2})
	for name, b := range map[string][]byte{
		"leer":          nil,
		"falsche Rate":  wav(44100, 1, []int16{1}),
		"Stereo":        wav(16000, 2, []int16{1, 1}),
		"abgeschnitten": gut[:30],
	} {
		if _, err := liesWAV(b); err == nil {
			t.Errorf("%s: Fehler erwartet", name)
		}
	}
}

func TestNormalisiere(t *testing.T) {
	var summe, quadrate float64
	n := normalisiere([]float32{1, 2, 3, 4})
	for _, x := range n {
		summe += float64(x)
		quadrate += float64(x) * float64(x)
	}
	if math.Abs(summe) > 1e-5 || math.Abs(quadrate/4-1) > 1e-5 {
		t.Errorf("Summe %v, Varianz %v", summe, quadrate/4)
	}
	if still := normalisiere(make([]float32, 3)); !slices.Equal(still, make([]float32, 3)) {
		t.Errorf("Stille = %v", still)
	}
}

func TestDekodiere(t *testing.T) {
	laute := []string{"<pad>", "<s>", "</s>", "<unk>", "t", "ə"}
	var logits [][]float32
	for _, bester := range []int{0, 4, 4, 0, 4, 5, 5, 3, 0} {
		zeile := make([]float32, len(laute))
		zeile[bester] = 1
		logits = append(logits, zeile)
	}
	if g := dekodiere(logits, laute); !slices.Equal(g, []string{"t", "t", "ə"}) {
		t.Errorf("gehört: %v", g)
	}
}

func TestFrage(t *testing.T) {
	antwort := func(teile ...any) *bytes.Buffer {
		var b bytes.Buffer
		for _, x := range teile {
			binary.Write(&b, binary.LittleEndian, x)
		}
		return &b
	}
	var gesendet bytes.Buffer
	ton := make([]float32, 400)
	logits, err := frage(&gesendet, antwort([]uint32{2, 2}, []float32{1, 2, 3, 4}), ton, 2)
	if err != nil || len(logits) != 2 || logits[1][0] != 3 {
		t.Fatalf("logits = %v, err = %v", logits, err)
	}
	if gesendet.Len() != 4+4*400 {
		t.Errorf("%d Bytes gesendet", gesendet.Len())
	}
	var m modellFehler
	if _, err := frage(&gesendet, antwort([]uint32{0, 3}, []byte("abc")), ton, 2); !errors.As(err, &m) || m != "abc" {
		t.Errorf("err = %v", err)
	}
	if _, err := frage(&gesendet, antwort([]uint32{1, 9}), ton, 2); err == nil {
		t.Error("falsche Breite: Fehler erwartet")
	}
}

// Läuft nur, wenn Programm und Modell vorhanden sind.
func TestLauterkennungMitModell(t *testing.T) {
	if testing.Short() {
		t.Skip("lädt das große Modell")
	}
	for _, pfad := range []string{lautProgramm, lautModell, lautVokabular} {
		if _, err := os.Stat(pfad); err != nil {
			t.Skip(err)
		}
	}
	l, err := NeueLauterkennung(lautProgramm, lautModell, lautVokabular)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Schliessen()
	for range 2 { // das Programm muss mehrere Anfragen beantworten
		logits, err := l.Logits(make([]float32, abtastrate))
		if err != nil {
			t.Fatal(err)
		}
		if len(logits) != 49 {
			t.Errorf("%d Zeitschritte für eine Sekunde", len(logits))
		}
	}
	if _, err := l.Logits(nil); err == nil {
		t.Error("leere Aufnahme: Fehler erwartet")
	}
}
