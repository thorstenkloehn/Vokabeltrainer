## Regeln für Skripte, Hooks und Plugins

- Schreibe **keine Python-Skripte** und nutze **kein Node.js/npm**.
- Nutze für einfache Skripte und Hooks ausschließlich **POSIX-Shell (`#!/bin/sh`)**.
- Nutze für komplexere Logik, JSON-Verarbeitung oder MCP-Server ausschließlich **Go, Rust, C++ oder C** mit der jeweiligen Standardbibliothek (ohne externe Frameworks oder Pakete).
  - **Ausnahme für den Vokabeltrainer:** Die Go-Pakete `modernc.org/sqlite` (Datenbank) und `github.com/yuin/goldmark` (Markdown) sind erlaubt, samt ihren Abhängigkeiten. Sie kommen ohne cgo aus und liegen in `vendor/`.
  - **Ausnahme für die Lauterkennung:** Das C++-Programm in `lauterkennung/` darf die ONNX Runtime von Microsoft benutzen und muss deshalb nicht statisch sein. Für die richtige Aussprache darf Go das installierte Programm `espeak-ng` aufrufen.
- Kompiliere ausführbare Dateien nach Möglichkeit statisch und für maximale x86-64-Kompatibilität:
  - **Go** (ohne cgo):
    ```sh
    CGO_ENABLED=0 GOAMD64=v1 GOOS=linux GOARCH=amd64 go build
    ```
  - **Rust** (statisch mit musl):
    ```sh
    RUSTFLAGS="-C target-cpu=x86-64 -C target-feature=+crt-static" \
      cargo build --release --target x86_64-unknown-linux-musl
    ```
  - **C / C++** (statisch mit musl):
    ```sh
    musl-gcc -O2 -march=x86-64 -static programm.c -o programm
    ```
- Halte Regeln und Anweisungen nach Möglichkeit in reinem **Markdown**.
- Schreibe oder ändere keinen Code selbstständig, sondern gib **nur Tipps und Empfehlungen** zur Umsetzung.