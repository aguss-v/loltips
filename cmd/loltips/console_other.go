//go:build !windows

package main

// attachParentConsole no hace nada fuera de Windows: en el resto de los
// sistemas el proceso hereda la salida estandar normalmente, asi que siempre
// hay donde escribir.
func attachParentConsole() bool { return true }
