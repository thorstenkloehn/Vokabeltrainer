# Vokabeltrainer: Anleitung

Der Vokabeltrainer läuft auf deinem eigenen Rechner. Du bedienst ihn im Browser.
Du brauchst dafür Linux (x86-64) und die Datei `vokabeltrainer`, sonst nichts.
Nur das Üben der Aussprache braucht mehr (siehe Abschnitt 2).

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

### Aussprache üben

Das geht nur, wenn die Lauterkennung eingerichtet ist. Wie das geht, steht in der
[README.md](README.md#lauterkennung-aussprache).

1. Prüfe zuerst die Karte. Darunter erscheint „Aussprache (amerikanisch)“.
2. Wähle den **englischen** Text aus.
3. Klicke auf „Aufnehmen“ und erlaube beim ersten Mal das Mikrofon.
4. Sprich nur diesen Text. Nach einer Sekunde Pause kommt das Ergebnis, spätestens nach 15 Sekunden.

| Anzeige | Bedeutung |
|---|---|
| grün, `✓` | gut gesprochen |
| grau, `…` | noch nicht erkannt (nur beim Sprechen) |
| gelb, `eher s?` | unsicher, vielleicht klang es wie `s` |
| rot, `eher s` | klang wie ein anderer Laut |
| rot, `fehlt` | der Laut war nicht zu hören |

- Text in Klammern sprichst du nicht mit.
- Die Aussprache allein ändert nichts am Lernstand. Es zählt nur deine Bewertung mit `1` bis `4`.
- Die Aufnahme bleibt auf deinem Rechner und wird nicht gespeichert.
- Der Trainer kann sich irren. Sprich ein Wort mehrmals, bevor du einem roten Laut glaubst.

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

### Sprechen üben

Mit `{{sprechen::Text}}` legst du einen englischen Text zum Sprechen an.
Danach dürfen ein Tabulator und die Übersetzung stehen:

```text
Begrüßung
{{sprechen::Hello}}	Hallo
{{sprechen::How are you?}}	Wie geht es dir?
```

- Klicke auf „Aufnehmen“ und sprich. **Schon beim Sprechen** werden erkannte Laute grün.
- Nach einer Sekunde Pause kommt das Ergebnis von selbst. Du kannst auch auf „Fertig“ klicken.
- „Gehört“ zeigt die Laute, die das Modell erkannt hat, unabhängig vom Text.
- Sind alle Texte einer reinen Sprechkarte gesprochen, erscheinen die Tasten zum Bewerten.
- Die Übersetzung siehst du erst danach.
- Schreibe **englischen** Text. Deutsche Wörter würden wie englische bewertet.
- Du kannst `{{c1::…}}` und `{{sprechen::…}}` auf einer Karte mischen. Dann klickst du am Ende auf „Prüfen“.

### Text formatieren

Titel (Vorderseite), Hinweise und Beispielsätze kannst du mit Markdown gestalten:

| Du schreibst | Du siehst |
|---|---|
| `**der** Kurs` | **der** Kurs |
| `to *learn*` | to *learn* |
| `` `sein` + Partizip `` | `sein` + Partizip |
| `\*kein Markdown\*` | \*kein Markdown\* |

- **Antworten bleiben ohne Formatierung**, weil du sie genau so eintippen musst.
- Links, Bilder, Listen und HTML werden nicht umgewandelt. Sie erscheinen so, wie du sie schreibst.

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
Die Anleitung dazu, auch für das Bauen ohne Internet, steht in der [README.md](README.md#bauen).
