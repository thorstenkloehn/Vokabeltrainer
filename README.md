# Vokabeltrainer

Ein Vokabeltrainer mit zeitversetzter Wiederholung. Er läuft auf dem eigenen Rechner
und wird im Browser bedient. Die Karten liegen in einer SQLite-Datenbank.

Wie man lernt, Karten anlegt und Daten sichert, steht in [setup.md](setup.md).

## Voraussetzungen

- Linux (x86-64)
- Go ab Version 1.27.5 von <https://go.dev/dl/>, installiert in `/usr/local/go`
- Git, um das Repository zu holen

Ein C-Compiler ist nicht nötig.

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
`github.com/yuin/goldmark`. goldmark ist vorbereitet, wird aber noch nicht benutzt.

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
| `import.go` | liest Lückentexte |
| `speicher.go` | Datenbank und Sicherungen |
| `abhaengigkeiten.go` | hält goldmark in `vendor/`, bis eigener Code es importiert; wird nicht mitgebaut |
| `web/` | die Oberfläche im Browser |
| `vendor/` | Quellcode der fremden Pakete |
