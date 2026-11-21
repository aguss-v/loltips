//go:build !windows

package ui

// Fuera de Windows no hay interfaz: la ventana y la bandeja son Win32 puro.
// Estos stubs existen para que `go build ./...` y los tests corran en el runner
// de Linux del CI.

// ShowSettings no existe fuera de Windows.
func ShowSettings() error { return ErrUnsupported }

// RunTray no existe fuera de Windows.
func RunTray(h TrayHandlers) error { return ErrUnsupported }

// ShowTips no hace nada fuera de Windows.
func ShowTips(title string, entries []TipEntry) {}

// SetTrayStatus no hace nada fuera de Windows. No devuelve error a proposito:
// lo llama el watcher en el camino normal, y que no haya bandeja no es una
// falla de la que haya que enterarse.
func SetTrayStatus(text string) {}

// ShowError no hace nada fuera de Windows: ahi siempre hay stderr.
func ShowError(title, message string) {}

// ShowWarning no hace nada fuera de Windows.
func ShowWarning(title, message string) {}
