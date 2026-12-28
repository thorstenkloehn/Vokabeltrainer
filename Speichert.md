# Sprachmodelle lokal ausführen: Formate und Sprachen

Stand: 29. Dezember 2026

Dieser Bericht zeigt, welche Dateiformate es für Sprachmodelle gibt und wie man sie
auf dem eigenen Rechner mit POSIX-Shell, C, C++, Go und Rust ausführt.

## Kurzfassung

- Keine der fünf Sprachen kann ein Sprachmodell von sich aus ausführen. Das Rechnen
  übernimmt immer eine **Laufzeit**, und sie bestimmt das Dateiformat.
- Für den Vokabeltrainer ist **`.onnx` mit der ONNX Runtime** die passende Wahl.
- **C und C++** sprechen die Laufzeit direkt an. **Shell, Go und Rust** starten am
  einfachsten ein fertiges Programm und tauschen Daten über Ein- und Ausgabe aus.
- Die Sprache ändert an der Geschwindigkeit fast nichts, denn die Laufzeit rechnet.

## Dateiformate

| Format | Laufzeit | Typische Modelle | Lizenz der Laufzeit |
|---|---|---|---|
| `.onnx` | ONNX Runtime | wav2vec2, Whisper und viele andere | MIT |
| `.gguf` | llama.cpp | Textmodelle wie Llama und Qwen | MIT |
| `.bin` (ggml) | whisper.cpp | Whisper | MIT |
| Vosk-Ordner | Vosk | Vosk-Modelle | Apache 2.0 |
| `.safetensors`, `.pt`, `.bin` | PyTorch | Originalmodelle | vorher umwandeln |

Die Endung `.bin` ist nicht eindeutig: Sie kann ein PyTorch-Modell oder ein Modell für
whisper.cpp bezeichnen. Die Lizenz des Modells ist immer getrennt zu prüfen.

## Welche Sprache kann was?

| Sprache | Einfachster Weg | Direkte Anbindung | Fremde Pakete nötig? |
|---|---|---|---|
| POSIX-Shell | fertiges Programm starten | nicht möglich | nein |
| C | C-Schnittstelle der ONNX Runtime | ja | nur die Laufzeit |
| C++ | C++-Schnittstelle der ONNX Runtime | ja | nur die Laufzeit |
| Go | Programm mit `os/exec` starten | `onnxruntime_go` (braucht cgo) | nur bei direkter Anbindung |
| Rust | Programm mit `std::process` starten | `ort`, `tract` oder `candle` | nur bei direkter Anbindung |

Direkte Anbindungen für Go und Rust sind nach der `CLAUDE.md` dieses Projekts nicht
erlaubt, weil sie fremde Pakete brauchen.

## Getestete Beispiele

Alle Beispiele tun dasselbe: Sie schicken eine Sekunde Stille (16 kHz, mono) an
`modelle/model.onnx` und zeigen die Form der Antwort. Erwartet werden
**49 Zeitschritte und 392 Laute**. Alle Befehle gelten ab dem Projektordner. Modell
und ONNX Runtime müssen wie im [README](README.md#lauterkennung-aussprache)
eingerichtet sein.

Shell, Go und Rust benutzen das vorhandene Programm `lauterkennung/lauterkennung`. Sein
Datenformat: zuerst die Anzahl der Tonwerte als 32-Bit-Zahl, dann die Tonwerte als
`float32`. Zurück kommen Zeitschritte, Laute und die Ergebniswerte, alles little endian.

### POSIX-Shell

```sh
#!/bin/sh
# Schickt eine Sekunde Stille an die Lauterkennung und zeigt die Form der Antwort.
set -eu
{
  printf '\200\076\000\000'      # 16000 als 32-Bit-Zahl, little endian
  head -c 64000 /dev/zero        # 16000 Tonwerte zu je 4 Byte
} | ./lauterkennung/lauterkennung modelle/model.onnx | od -A n -t u4 -N 8
```

```sh
sh beispiel.sh
```

Die Shell eignet sich zum Starten und Verketten, aber nicht zum Auswerten der Zahlen.

### C

```c
#include <onnxruntime_c_api.h>
#include <stdio.h>
#include <stdlib.h>

static const OrtApi *ort;

static void pruefe(OrtStatus *status) {
  if (status == NULL) return;
  fprintf(stderr, "Fehler: %s\n", ort->GetErrorMessage(status));
  ort->ReleaseStatus(status);
  exit(1);
}

int main(int argc, char **argv) {
  if (argc != 2) {
    fprintf(stderr, "Aufruf: %s MODELL.onnx\n", argv[0]);
    return 2;
  }
  ort = OrtGetApiBase()->GetApi(ORT_API_VERSION);
  if (ort == NULL) {
    fprintf(stderr, "Die ONNX Runtime ist zu alt\n");
    return 1;
  }

  OrtEnv *umgebung;
  OrtSessionOptions *optionen;
  OrtSession *sitzung;
  pruefe(ort->CreateEnv(ORT_LOGGING_LEVEL_WARNING, "beispiel", &umgebung));
  pruefe(ort->CreateSessionOptions(&optionen));
  pruefe(ort->CreateSession(umgebung, argv[1], optionen, &sitzung));

  OrtAllocator *speicher;
  char *eingang, *ausgang;
  pruefe(ort->GetAllocatorWithDefaultOptions(&speicher));
  pruefe(ort->SessionGetInputName(sitzung, 0, speicher, &eingang));
  pruefe(ort->SessionGetOutputName(sitzung, 0, speicher, &ausgang));

  static float ton[16000]; /* eine Sekunde Stille */
  const int64_t form[] = {1, 16000};
  OrtMemoryInfo *ram;
  OrtValue *wert = NULL, *ergebnis = NULL;
  pruefe(ort->CreateCpuMemoryInfo(OrtArenaAllocator, OrtMemTypeDefault, &ram));
  pruefe(ort->CreateTensorWithDataAsOrtValue(ram, ton, sizeof ton, form, 2,
                                             ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT, &wert));
  pruefe(ort->Run(sitzung, NULL, (const char *const *)&eingang,
                  (const OrtValue *const *)&wert, 1,
                  (const char *const *)&ausgang, 1, &ergebnis));

  OrtTensorTypeAndShapeInfo *info;
  size_t anzahl;
  int64_t masse[3];
  pruefe(ort->GetTensorTypeAndShape(ergebnis, &info));
  pruefe(ort->GetDimensionsCount(info, &anzahl));
  if (anzahl != 3) {
    fprintf(stderr, "Unerwartete Ausgabe des Modells\n");
    return 1;
  }
  pruefe(ort->GetDimensions(info, masse, 3));
  printf("%lld Zeitschritte, %lld Laute\n", (long long)masse[1], (long long)masse[2]);

  ort->ReleaseTensorTypeAndShapeInfo(info);
  ort->ReleaseValue(ergebnis);
  ort->ReleaseValue(wert);
  ort->ReleaseMemoryInfo(ram);
  pruefe(ort->AllocatorFree(speicher, eingang));
  pruefe(ort->AllocatorFree(speicher, ausgang));
  ort->ReleaseSession(sitzung);
  ort->ReleaseSessionOptions(optionen);
  ort->ReleaseEnv(umgebung);
  return 0;
}
```

```sh
O="$PWD/lauterkennung/onnxruntime"
gcc -std=c11 -O2 -march=x86-64 -Wall -Wextra -isystem "$O/include" beispiel.c \
  -o beispiel-c -L"$O/lib" -lonnxruntime -Wl,-rpath,"$O/lib"
./beispiel-c modelle/model.onnx
```

In C muss man jeden Fehler selbst prüfen und allen Speicher selbst freigeben.

### C++

```cpp
#include <onnxruntime_cxx_api.h>

#include <cstdint>
#include <cstdio>
#include <vector>

int main(int argc, char** argv) {
  if (argc != 2) return 2;
  try {
    Ort::Env umgebung(ORT_LOGGING_LEVEL_WARNING, "beispiel");
    Ort::Session sitzung(umgebung, argv[1], Ort::SessionOptions{});

    Ort::AllocatorWithDefaultOptions speicher;
    const auto eingang = sitzung.GetInputNameAllocated(0, speicher);
    const auto ausgang = sitzung.GetOutputNameAllocated(0, speicher);
    const char* eingaenge[] = {eingang.get()};
    const char* ausgaenge[] = {ausgang.get()};

    std::vector<float> ton(16000);  // eine Sekunde Stille
    const int64_t form[] = {1, 16000};
    const auto ram = Ort::MemoryInfo::CreateCpu(OrtArenaAllocator, OrtMemTypeDefault);
    const auto wert = Ort::Value::CreateTensor<float>(ram, ton.data(), ton.size(), form, 2);
    const auto ergebnis =
        sitzung.Run(Ort::RunOptions{nullptr}, eingaenge, &wert, 1, ausgaenge, 1);

    const auto masse = ergebnis.at(0).GetTensorTypeAndShapeInfo().GetShape();
    std::printf("%lld Zeitschritte, %lld Laute\n", static_cast<long long>(masse.at(1)),
                static_cast<long long>(masse.at(2)));
  } catch (const std::exception& e) {
    std::fprintf(stderr, "Fehler: %s\n", e.what());
    return 1;
  }
}
```

```sh
O="$PWD/lauterkennung/onnxruntime"
g++ -std=c++20 -O2 -march=x86-64 -Wall -Wextra -isystem "$O/include" beispiel.cpp \
  -o beispiel-cpp -L"$O/lib" -lonnxruntime -Wl,-rpath,"$O/lib"
./beispiel-cpp modelle/model.onnx
```

C++ gibt den Speicher selbst frei und ist deshalb kürzer als C.

### Go

```go
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

func main() {
	ton := make([]float32, 16000) // eine Sekunde Stille
	var anfrage bytes.Buffer
	binary.Write(&anfrage, binary.LittleEndian, uint32(len(ton)))
	binary.Write(&anfrage, binary.LittleEndian, ton)

	// Nach 60 Sekunden wird das Programm beendet, falls es hängt.
	ctx, stopp := context.WithTimeout(context.Background(), 60*time.Second)
	defer stopp()
	cmd := exec.CommandContext(ctx, "./lauterkennung/lauterkennung", "modelle/model.onnx")
	cmd.Stdin = &anfrage
	cmd.Stderr = os.Stderr
	antwort, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}
	if len(antwort) < 8 {
		log.Fatal("Antwort ist zu kurz")
	}
	schritte := binary.LittleEndian.Uint32(antwort)
	laute := binary.LittleEndian.Uint32(antwort[4:])
	fmt.Println(schritte, "Zeitschritte,", laute, "Laute")
}
```

```sh
CGO_ENABLED=0 GOAMD64=v1 GOOS=linux GOARCH=amd64 go build -o beispiel-go beispiel.go
./beispiel-go
```

Es wird nur die Standardbibliothek benutzt, das Go-Programm ist statisch.

### Rust

```rust
use std::error::Error;
use std::io::Write;
use std::process::{Command, Stdio};

fn main() -> Result<(), Box<dyn Error>> {
    let ton = vec![0.0f32; 16000]; // eine Sekunde Stille
    let mut anfrage = (ton.len() as u32).to_le_bytes().to_vec();
    for wert in &ton {
        anfrage.extend_from_slice(&wert.to_le_bytes());
    }

    let mut kind = Command::new("./lauterkennung/lauterkennung")
        .arg("modelle/model.onnx")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .spawn()?;
    // take() schließt die Eingabe nach dem Schreiben, dann endet das Programm.
    kind.stdin.take().ok_or("keine Eingabe")?.write_all(&anfrage)?;
    let antwort = kind.wait_with_output()?;
    if !antwort.status.success() || antwort.stdout.len() < 8 {
        return Err("Lauterkennung ist fehlgeschlagen".into());
    }

    let schritte = u32::from_le_bytes(antwort.stdout[0..4].try_into()?);
    let laute = u32::from_le_bytes(antwort.stdout[4..8].try_into()?);
    println!("{schritte} Zeitschritte, {laute} Laute");
    Ok(())
}
```

```sh
rustc --edition 2021 -O -C target-cpu=x86-64 -C target-feature=+crt-static \
  --target x86_64-unknown-linux-gnu beispiel.rs -o beispiel-rust
./beispiel-rust
```

Auch hier reicht die Standardbibliothek. Getestet wurde statisch mit glibc. Für musl,
wie in der `CLAUDE.md` vorgesehen, muss das Ziel erst installiert werden:
`rustup target add x86_64-unknown-linux-musl`.

Das Beispiel hat anders als das in Go keine Zeitgrenze: Hängt die Lauterkennung, wartet
es endlos.

## Messung

Je ein Lauf auf diesem Rechner, einschließlich Laden des Modells (1,26 GB):

| Sprache | Ergebnis | Dauer |
|---|---|---|
| Shell | 49 × 392 | 2,48 s |
| C | 49 × 392 | 2,50 s |
| C++ | 49 × 392 | 2,51 s |
| Go | 49 × 392 | 2,46 s |
| Rust | 49 × 392 | 2,52 s |

Die Unterschiede sind bei nur einem Lauf nicht aussagekräftig. Das C-Beispiel belegte
höchstens etwa 2 GB Arbeitsspeicher.

Getestet mit ONNX Runtime 1.32.0, GCC 15.3.0, Go 1.27.5 und Rust 1.100.1.

## Andere Formate

Diese Befehle stammen aus den Anleitungen der Projekte und wurden hier **nicht getestet**.

Whisper mit whisper.cpp, im Ordner des Projekts (erwartet WAV mit 16 Bit):

```sh
sh ./models/download-ggml-model.sh base.en
cmake -B build
cmake --build build -j --config Release
./build/bin/whisper-cli -m models/ggml-base.en.bin -f samples/jfk.wav
```

Textmodell im Format `.gguf` mit llama.cpp (lädt das Modell beim ersten Start herunter):

```sh
llama cli -hf ggml-org/Qwen3.5-0.8B-GGUF
```

Beide Programme lassen sich aus Shell, Go und Rust genauso starten wie die Lauterkennung.

## Stabiler Betrieb

1. **Getrenntes Programm:** Stürzt das Modellprogramm ab, läuft das Hauptprogramm weiter.
2. **Zeitgrenze setzen:** Ein hängendes Programm muss beendet werden. In `laute.go` fehlt
   diese Grenze bisher.
3. **Modell geladen lassen:** Bei vielen Aufnahmen sollte das Programm weiterlaufen, sonst
   wird das Modell jedes Mal neu geladen. Der Vokabeltrainer macht das schon so.
4. **Prüfsummen vergleichen:** So fällt eine beschädigte oder geänderte Datei auf.
5. **Zusammengehörige Dateien:** `model.onnx` und `vocab.json` müssen aus demselben Modell
   stammen.

## Empfehlung

| Aufgabe | Empfehlung |
|---|---|
| Aussprache bewerten | `.onnx`, C++-Programm, gestartet von Go (wie jetzt) |
| Sätze mitschreiben | whisper.cpp als eigenes Programm |
| Texte erzeugen | `.gguf` mit llama.cpp als eigenes Programm |
| Schnell etwas ausprobieren | POSIX-Shell |

Für den Vokabeltrainer ist kein Wechsel nötig. Whisper glättet gesprochene Fehler und
eignet sich deshalb nicht zum Bewerten der Aussprache.

## Quellen

- [ONNX Runtime](https://github.com/microsoft/onnxruntime)
- [whisper.cpp](https://github.com/ggml-org/whisper.cpp)
- [llama.cpp](https://github.com/ggml-org/llama.cpp)
- [Vosk](https://github.com/alphacep/vosk-api)
- Go: [onnxruntime_go](https://github.com/yalue/onnxruntime_go)
- Rust: [ort](https://github.com/pykeio/ort), [tract](https://github.com/sonos/tract),
  [candle](https://github.com/huggingface/candle)
