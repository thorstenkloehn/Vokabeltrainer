# Vokabeltrainer

Ein Vokabeltrainer mit zeitversetzter Wiederholung. Er läuft auf dem eigenen Rechner
und wird im Browser bedient. Die Karten liegen in einer SQLite-Datenbank.

Wie man lernt, Karten anlegt und Daten sichert, steht in [setup.md](setup.md).

## Voraussetzungen

- Linux (x86-64)
- Go ab Version 1.27.5 von <https://go.dev/dl/>, installiert in `/usr/local/go`
- Git, um das Repository zu holen

Ein C-Compiler ist nicht nötig, außer für die freiwillige [Lauterkennung](#lauterkennung-aussprache).

## Bauen

1. Repository holen (dafür brauchst du einmal Internet):

   ```sh
   git clone https://github.com/thorstenkloehn/Vokabeltrainer.git
   cd Vokabeltrainer
   ```

2. Go im Terminal verfügbar machen und prüfen:

   ```sh
   export PATH=$PATH:/usr/local/go/bin
   go version
   ```

3. Tests ausführen. Sie sind in Ordnung, wenn `ok` erscheint:

   ```sh
   go test ./...
   ```

4. Programm bauen:

   ```sh
   CGO_ENABLED=0 GOAMD64=v1 GOOS=linux GOARCH=amd64 go build -o vokabeltrainer
   ```

   | Angabe | Bedeutung |
   |---|---|
   | `CGO_ENABLED=0` | ohne C-Code, das Programm ist statisch gebaut |
   | `GOAMD64=v1` | läuft auch auf älteren x86-64-Prozessoren |
   | `GOOS=linux GOARCH=amd64` | Ziel ist Linux auf x86-64 |

5. Starten und im Browser <http://127.0.0.1:8080> öffnen:

   ```sh
   ./vokabeltrainer
   ```

Die Weboberfläche aus `web/` steckt mit im Programm. Zum Weitergeben reicht die Datei `vokabeltrainer`.

## Der Ordner `vendor`

In `vendor/` liegt der Quellcode aller fremden Pakete, die das Programm braucht:
das SQLite-Paket `modernc.org/sqlite` mit dessen Abhängigkeiten und das Markdown-Paket
`github.com/yuin/goldmark`, das die Texte der Karten formatiert.

- **Bauen ohne Internet:** `go build` nimmt die Pakete aus `vendor`, statt sie herunterzuladen.
  Nur Go selbst muss installiert sein.
- **Schutz vor Ausfällen:** Das Programm lässt sich auch dann noch bauen, wenn ein Paket
  aus dem Internet verschwindet.
- **Nachvollziehbarkeit:** Der fremde Code liegt sichtbar im Repository. Bei Updates zeigt Git,
  was sich geändert hat.

### Ohne Internet bauen

Go benutzt `vendor/` automatisch. Die Befehle oben funktionieren also auch offline,
sobald das Repository auf dem Rechner liegt.

Wer das überprüfen möchte, verbietet Go das Herunterladen:

```sh
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 GOAMD64=v1 GOOS=linux GOARCH=amd64 \
  go build -mod=vendor -o vokabeltrainer
```

### Pakete aktualisieren

Das ist nur nötig, wenn du eine neue Paketversion möchtest. Dafür brauchst du Internet.

```sh
go get modernc.org/sqlite@latest
go mod tidy
go mod vendor
go test ./...
```

Danach zeigt Git, was sich geändert hat:

```sh
git status --short
git diff --stat
```

Wichtig:

- Ändere in `vendor/` nichts von Hand. `go mod vendor` überschreibt den Ordner.
- Committe `go.mod`, `go.sum` und `vendor/` immer zusammen.

### Prüfen, ob ein Paket cgo braucht

Die fremden Pakete kommen ohne cgo aus, also ohne C-Compiler. `modernc.org/sqlite` ist
eine nach Go übersetzte Fassung von SQLite. Prüfe nach jedem Update, ob das so geblieben ist:

```sh
CGO_ENABLED=1 go list -deps -f '{{if and .CgoFiles (not .Standard)}}{{.ImportPath}}{{end}}' .
```

Kommt keine Ausgabe, ist alles in Ordnung. Sonst nennt der Befehl die Pakete, die cgo verwenden.

## Lauterkennung (Aussprache)

Die Lauterkennung ist freiwillig. Ohne sie läuft der Vokabeltrainer wie gewohnt.
Sie besteht aus einem kleinen C++-Programm, der ONNX Runtime von Microsoft und dem Modell
[wav2vec2-lv-60-espeak-cv-ft](https://huggingface.co/onnx-community/wav2vec2-lv-60-espeak-cv-ft-ONNX).
Modell und Runtime liegen nicht im Repository, weil sie zu groß sind.

1. Modell (1,26 GB) und ONNX Runtime herunterladen:

   ```sh
   mkdir -p modelle lauterkennung/onnxruntime
   U=https://huggingface.co/onnx-community/wav2vec2-lv-60-espeak-cv-ft-ONNX/resolve/main
   curl -fL -o modelle/model.onnx "$U/onnx/model.onnx"
   curl -fL -o modelle/vocab.json "$U/vocab.json"
   curl -fL -o modelle/ort.tgz \
     https://github.com/microsoft/onnxruntime/releases/download/v1.32.0/onnxruntime-linux-x64-1.32.0.tgz
   ```

   Falls das Modell bei Hugging Face nicht erreichbar ist, liegen dieselben Dateien im
   [Release `modell-v1`](https://github.com/thorstenkloehn/Vokabeltrainer/releases/tag/modell-v1)
   (Lizenz des Modells: Apache 2.0):

   ```sh
   U=https://github.com/thorstenkloehn/Vokabeltrainer/releases/download/modell-v1
   curl -fL -o modelle/model.onnx "$U/model.onnx"
   curl -fL -o modelle/vocab.json "$U/vocab.json"
   ```

2. Prüfsummen vergleichen. Beide Zeilen müssen mit `OK` enden:

   ```sh
   sha256sum -c <<'EOF'
   93265694093f5f91497181ed9d7791f43bc818d2e23c46caf988fd9b8b1a1fba  modelle/model.onnx
   bb169b7e374731730d2ae406fb39de7be4b315f413a9132efe896261c31bb503  modelle/ort.tgz
   EOF
   ```

3. Auspacken und bauen (braucht `g++`):

   ```sh
   tar -xzf modelle/ort.tgz -C lauterkennung/onnxruntime --strip-components=1
   sh lauterkennung/bauen.sh
   ```

4. Mit einer Aufnahme testen (vier Sekunden, 16 kHz, mono, 16 Bit):

   ```sh
   arecord -f S16_LE -r 16000 -c 1 -d 4 modelle/test.wav
   ./vokabeltrainer -laute modelle/test.wav
   ```

Starte den Vokabeltrainer dafür im Projektordner, denn die Pfade gelten ab dort.
Danach den Vokabeltrainer neu starten. Im Browser erscheint nach dem Prüfen einer Karte
der Knopf „Aufnehmen“. Dafür muss auch `espeak-ng` installiert sein
(`sudo apt install espeak-ng`), es liefert die richtige Aussprache.

### So wird bewertet

Für jeden Laut wird verglichen, wie gut die Aufnahme zum richtigen Laut, zu ähnlichen
Lauten und zu einer Lücke passt. Daraus entsteht eine Wahrscheinlichkeit:

| Note | Wahrscheinlichkeit |
|---|---|
| gut | ab 50 % |
| unsicher | 10 bis 50 % |
| falsch | unter 10 % |

Gemessen an 48 Sekunden Sprache einer amerikanischen Person (LibriSpeech): 94 % der Laute
waren „gut“, 2 % fälschlich „falsch“. Wurde im Solltext ein Laut vertauscht, zum
Beispiel `θ` gegen `s`, war er in 96 % der Fälle „falsch“. Mit Aufnahmen von
Lernenden wurde nicht gemessen. Die Grenzen stehen am Anfang von `aussprache.go`.

## Probleme beim Bauen

| Meldung | Lösung |
|---|---|
| `go: Kommando nicht gefunden` | `export PATH=$PATH:/usr/local/go/bin` ausführen |
| `go.mod requires go >= 1.27.5` | eine neuere Go-Version installieren |
| `inconsistent vendoring` | `go mod vendor` ausführen (mit Internet) |

## Welche Datei macht was?

| Datei | Aufgabe |
|---|---|
| `main.go` | Start und Einstellungen |
| `handler.go` | Anfragen aus dem Browser |
| `karte.go` | berechnet, wann eine Karte wiederkommt |
| `import.go` | liest Lückentexte und Texte zum Sprechen |
| `speicher.go` | Datenbank und Sicherungen |
| `markdown.go` | formatiert Kartentexte mit goldmark |
| `laute.go` | startet die Lauterkennung und liest WAV-Dateien |
| `aussprache.go` | bewertet die Aussprache Laut für Laut |
| `lauterkennung/` | C++-Programm, das das Sprachmodell rechnet |
| `web/` | die Oberfläche im Browser |
| `vendor/` | Quellcode der fremden Pakete |
