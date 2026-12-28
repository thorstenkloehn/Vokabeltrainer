# Vokabeltrainer: Anleitung

Der Vokabeltrainer läuft auf deinem eigenen Rechner. Du bedienst ihn im Browser.
Du brauchst dafür Linux (x86-64) und die Datei `vokabeltrainer`, sonst nichts.

## 1. Starten und stoppen

1. Öffne ein Terminal und starte das Programm:

   ```sh
   cd ~/Vokabeltrainer
   ./vokabeltrainer
   ```

2. Öffne im Browser: <http://127.0.0.1:8080>
3. Zum Stoppen drücke im Terminal `Strg+C`.

Das Terminal muss offen bleiben, solange du lernst.

## 2. Lernen

1. Oben siehst du die Karte, die gerade fällig ist.
2. Tippe die Antwort ein. `Enter` springt ins nächste Feld.
3. Wird ein Buchstabe **rot**, ist er falsch. Verbessere ihn.
4. Im letzten Feld prüft `Enter` die ganze Karte. Jetzt siehst du die Lösungen und Beispielsätze.
5. Bewerte die Karte mit einer Taste:

| Taste | Bedeutung | Die Karte kommt wieder |
|---|---|---|
| `1` | Nochmal | in 10 Minuten |
| `2` | Schwer | nach kurzer Zeit |
| `3` | Gut | erst nach 1 Tag, dann nach 6 Tagen, dann immer später |
| `4` | Einfach | noch später als bei „Gut“ |

`Enter` übernimmt den Vorschlag des Trainers.
**Erst mit der Bewertung wird dein Ergebnis gespeichert.**

Beim Tippen gilt:

- Groß und klein ist wichtig: `der kurs` ist falsch, `der Kurs` ist richtig.
- Statt `ä ö ü ß` darfst du `ae oe ue ss` schreiben.

## 3. Karten anlegen

### Eine einfache Karte

Fülle unter „Neue Karte“ die Vorderseite und die Rückseite aus. Klicke auf „Hinzufügen“.

### Eine Karte mit mehreren Wörtern

Füge den Text unter „Lückentexte importieren“ ein und klicke auf „Importieren“:

```text
Deutsch Lernen im Kurs
{{c1::der Kurs, die Kurse::course}}	course – Der Kurs beginnt am Montag.
{{c1::lernen::to learn}}	to learn – Wir lernen Deutsch.

Zeit
{{c1::abends::in the evening}}	in the evening – Abends lese ich ein Buch.
```

- Die erste Zeile ist der **Titel** der Karte.
- Jede Zeile darunter hat den Aufbau `{{c1::Antwort::Hinweis}}`, danach ein Tabulator und ein Beispiel.
- Vor der nächsten Karte steht eine **leere Zeile**.
- Karten, die es schon gibt, werden übersprungen.
- Ist eine Zeile falsch, nennt der Trainer ihre Nummer und importiert nichts.

Mit einem **Stapel** kannst du Karten ordnen, zum Beispiel „Kapitel 1“. Er ist freiwillig.

### Eine Karte löschen

Klicke in der Liste auf „Löschen“ und dann auf „Wirklich löschen?“.

## 4. Daten sichern

| Datei | Inhalt |
|---|---|
| `karten.db` | alle Karten, dein Lernstand und jede Bewertung |
| `sicherung/` | automatische Kopien der letzten 30 Tage, an denen du gestartet hast |

**Kopiere den Ordner `sicherung/` regelmäßig auf einen USB-Stick.**
Er liegt sonst nur auf derselben Festplatte.

### Eine Sicherung zurückholen

Stoppe zuerst den Trainer. Setze dann das gewünschte Datum ein:

```sh
cd ~/Vokabeltrainer
mv karten.db karten-alt.db
cp sicherung/karten-2026-12-28.db karten.db
```

### Auf einen anderen Rechner umziehen

Stoppe den Trainer. Kopiere `vokabeltrainer` und `karten.db` in einen Ordner auf dem neuen Rechner.

## 5. Einstellungen

```sh
./vokabeltrainer -adresse 127.0.0.1:9000   # anderer Port
./vokabeltrainer -datei englisch.db        # andere Kartensammlung
```

Ändere `127.0.0.1` nicht. Der Trainer hat keine Anmeldung und soll nur auf deinem Rechner erreichbar sein.

## 6. Probleme lösen

| Problem | Lösung |
|---|---|
| `address already in use` | Der Trainer läuft schon. Öffne einfach die Seite, oder nimm einen anderen Port (Abschnitt 5). |
| `Permission denied` | `chmod +x vokabeltrainer` |
| „Der Server ist nicht erreichbar.“ | Das Programm ist gestoppt. Starte es neu. |
| Alle Karten sind weg | Du hast in einem anderen Ordner gestartet. Führe zuerst `cd ~/Vokabeltrainer` aus. |
| Die Seite sieht noch alt aus | Lade sie mit `Strg+F5` neu. |

## 7. Programm neu bauen

Das ist nur nötig, wenn du den Code oder etwas in `web/` geändert hast.
Du brauchst Go ab Version 1.27.5 von <https://go.dev/dl/>, installiert in `/usr/local/go`.

```sh
cd ~/Vokabeltrainer
export PATH=$PATH:/usr/local/go/bin
go test ./...
CGO_ENABLED=0 GOAMD64=v1 GOOS=linux GOARCH=amd64 go build -o vokabeltrainer
```

Die Tests sind in Ordnung, wenn `ok` erscheint. Starte den Trainer danach neu.

### Ohne Internet bauen

Im Ordner `vendor/` liegt der Quellcode aller fremden Pakete, auch von SQLite.
Go benutzt ihn automatisch. Du kannst das Programm deshalb ohne Internet bauen,
auch wenn es die Pakete online einmal nicht mehr gibt. Lösche den Ordner nicht.

Nur wenn du die Pakete in `go.mod` geändert hast, musst du ihn erneuern (mit Internet):

```sh
cd ~/Vokabeltrainer && /usr/local/go/bin/go mod vendor
```

### Welche Datei macht was?

| Datei | Aufgabe |
|---|---|
| `main.go` | Start und Einstellungen |
| `handler.go` | Anfragen aus dem Browser |
| `karte.go` | berechnet, wann eine Karte wiederkommt |
| `import.go` | liest Lückentexte |
| `speicher.go` | Datenbank und Sicherungen |
| `web/` | die Oberfläche im Browser |
| `vendor/` | Quellcode der fremden Pakete |
