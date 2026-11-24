//go:build !windows

package autostart

// Fuera de Windows no hay clave Run. Estos stubs existen para que
// `go build ./...` y los tests corran en el runner de Linux del CI.

// Enabled siempre dice que no fuera de Windows.
func Enabled() (bool, error) { return false, nil }

// Enable no existe fuera de Windows.
func Enable() error { return ErrUnsupported }

// Disable no existe fuera de Windows. No devuelve error a proposito: lo que se
// pedia —que no arranque solo— ya se cumple en una plataforma que no tiene de
// donde arrancarlo.
func Disable() error { return nil }
