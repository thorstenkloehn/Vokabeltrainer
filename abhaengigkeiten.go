//go:build abhaengigkeiten

// Diese Datei hält goldmark in go.mod und vendor, solange kein anderer Code
// das Paket importiert. Sie wird nicht mitgebaut und kann danach entfallen.
package main

import _ "github.com/yuin/goldmark"
