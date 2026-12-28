package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"sync"
)

const (
	abtastrate   = 16000           // Hz, vom Modell vorgegeben
	minTonwerte  = 400             // kleinstes Fenster des Modells
	maxTonwerte  = abtastrate * 60 // eine Minute
	leerLaut     = 0               // <pad>, das Leerzeichen beim CTC-Verfahren
	letztesExtra = 3               // 0 bis 3 sind <pad>, <s>, </s> und <unk>
)

// Lauterkennung startet das C++-Programm beim ersten Gebrauch und lässt es
// weiterlaufen, damit das große Modell nur einmal geladen wird.
type Lauterkennung struct {
	programm, modell string
	laute            []string // Nummer im Modell -> Lautzeichen

	mu      sync.Mutex // immer nur eine Aufnahme gleichzeitig
	cmd     *exec.Cmd
	eingabe io.WriteCloser
	ausgabe io.ReadCloser
}

func NeueLauterkennung(programm, modell, vokabular string) (*Lauterkennung, error) {
	b, err := os.ReadFile(vokabular)
	if err != nil {
		return nil, err
	}
	laute, err := liesVokabular(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", vokabular, err)
	}
	return &Lauterkennung{programm: programm, modell: modell, laute: laute}, nil
}

func liesVokabular(b []byte) ([]string, error) {
	var nummern map[string]int
	if err := json.Unmarshal(b, &nummern); err != nil {
		return nil, err
	}
	laute := make([]string, len(nummern))
	for laut, n := range nummern {
		if n < 0 || n >= len(laute) || laute[n] != "" {
			return nil, fmt.Errorf("ungültige Nummer %d", n)
		}
		laute[n] = laut
	}
	return laute, nil
}

// Erkenne liefert die gehörten Laute. ton enthält 16 kHz mono.
func (l *Lauterkennung) Erkenne(ton []float32) ([]string, error) {
	logits, err := l.Logits(ton)
	if err != nil {
		return nil, err
	}
	return dekodiere(logits, l.laute), nil
}

// Logits liefert je Zeitschritt (etwa 20 ms) einen Wert für jeden Laut.
func (l *Lauterkennung) Logits(ton []float32) ([][]float32, error) {
	if len(ton) < minTonwerte || len(ton) > maxTonwerte {
		return nil, errors.New("die Aufnahme ist zu kurz oder länger als eine Minute")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cmd == nil {
		if err := l.starte(); err != nil {
			return nil, err
		}
	}
	logits, err := frage(l.eingabe, l.ausgabe, normalisiere(ton), len(l.laute))
	var m modellFehler
	if err != nil && !errors.As(err, &m) {
		l.beende() // Zustand unklar, beim nächsten Mal neu starten
	}
	return logits, err
}

func (l *Lauterkennung) Schliessen() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beende()
}

func (l *Lauterkennung) starte() error {
	cmd := exec.Command(l.programm, l.modell)
	cmd.Stderr = os.Stderr
	eingabe, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	ausgabe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("Lauterkennung starten: %w", err)
	}
	l.cmd, l.eingabe, l.ausgabe = cmd, eingabe, ausgabe
	return nil
}

func (l *Lauterkennung) beende() {
	if l.cmd == nil {
		return
	}
	l.eingabe.Close()
	l.cmd.Process.Kill()
	l.cmd.Wait()
	l.cmd = nil
}

// modellFehler hat das C++-Programm gemeldet, es läuft danach weiter.
type modellFehler string

func (m modellFehler) Error() string { return "Lauterkennung: " + string(m) }

// frage schickt eine Aufnahme und liest die Antwort. Das Format steht in
// lauterkennung/lauterkennung.cpp.
func frage(w io.Writer, r io.Reader, ton []float32, anzahlLaute int) ([][]float32, error) {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, uint32(len(ton)))
	binary.Write(&b, binary.LittleEndian, ton)
	if _, err := w.Write(b.Bytes()); err != nil {
		return nil, fmt.Errorf("Aufnahme an die Lauterkennung senden: %w", err)
	}
	var kopf [2]uint32
	if err := binary.Read(r, binary.LittleEndian, &kopf); err != nil {
		return nil, fmt.Errorf("Antwort der Lauterkennung lesen: %w", err)
	}
	schritte, breite := int(kopf[0]), int(kopf[1])
	if schritte == 0 {
		if breite > 1<<16 {
			return nil, errors.New("ungültige Antwort der Lauterkennung")
		}
		text := make([]byte, breite)
		if _, err := io.ReadFull(r, text); err != nil {
			return nil, err
		}
		return nil, modellFehler(text)
	}
	if breite != anzahlLaute || schritte > len(ton) {
		return nil, fmt.Errorf("Modell und Vokabular passen nicht zusammen: %d und %d Laute", breite, anzahlLaute)
	}
	werte := make([]float32, schritte*breite)
	if err := binary.Read(r, binary.LittleEndian, werte); err != nil {
		return nil, err
	}
	logits := make([][]float32, schritte)
	for i := range logits {
		logits[i] = werte[i*breite : (i+1)*breite]
	}
	return logits, nil
}

// normalisiere bringt den Ton auf Mittelwert 0 und Varianz 1.
func normalisiere(ton []float32) []float32 {
	var summe, quadrate float64
	for _, x := range ton {
		summe += float64(x)
	}
	mittel := summe / float64(len(ton))
	for _, x := range ton {
		d := float64(x) - mittel
		quadrate += d * d
	}
	teiler := math.Sqrt(quadrate/float64(len(ton)) + 1e-7)
	neu := make([]float32, len(ton))
	for i, x := range ton {
		neu[i] = float32((float64(x) - mittel) / teiler)
	}
	return neu
}

// dekodiere nimmt je Zeitschritt den besten Laut und fasst Wiederholungen zusammen.
func dekodiere(logits [][]float32, laute []string) []string {
	var gehoert []string
	vorher := leerLaut
	for _, zeile := range logits {
		bester := 0
		for i, x := range zeile {
			if x > zeile[bester] {
				bester = i
			}
		}
		if bester != vorher && bester > letztesExtra {
			gehoert = append(gehoert, laute[bester])
		}
		vorher = bester
	}
	return gehoert
}

// liesWAV liest eine WAV-Datei mit 16 kHz, mono, 16 Bit.
func liesWAV(b []byte) ([]float32, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, errors.New("keine WAV-Datei")
	}
	passt := false
	for rest := b[12:]; len(rest) >= 8; {
		name := string(rest[:4])
		laenge := uint64(binary.LittleEndian.Uint32(rest[4:]))
		rest = rest[8:]
		inhalt := rest[:min(laenge, uint64(len(rest)))]
		switch name {
		case "fmt ":
			if len(inhalt) < 16 {
				return nil, errors.New("WAV-Kopf ist unvollständig")
			}
			art := binary.LittleEndian.Uint16(inhalt)
			if art == 0xFFFE && len(inhalt) >= 26 { // erweitertes Format
				art = binary.LittleEndian.Uint16(inhalt[24:])
			}
			passt = art == 1 &&
				binary.LittleEndian.Uint16(inhalt[2:]) == 1 &&
				binary.LittleEndian.Uint32(inhalt[4:]) == abtastrate &&
				binary.LittleEndian.Uint16(inhalt[14:]) == 16
		case "data":
			if !passt {
				return nil, errors.New("die WAV-Datei muss 16 kHz, mono und 16 Bit haben")
			}
			return liesPCM(inhalt), nil
		}
		// Abschnitte beginnen immer an geraden Stellen.
		rest = rest[min(laenge+laenge%2, uint64(len(rest))):]
	}
	return nil, errors.New("die WAV-Datei enthält keinen Ton")
}
