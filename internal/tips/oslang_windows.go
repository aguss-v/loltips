//go:build windows

package tips

import (
	"syscall"
	"unsafe"
)

// SystemLanguage devuelve el idioma del usuario en Windows, con la forma
// "es-AR".
//
// Es el ultimo recurso de la cadena: primero manda lo que el usuario eligio en
// el panel, despues el idioma del cliente de LoL, y recien despues esto. Si
// alguien tiene el juego en ingles y Windows en espaniol, lo que importa es el
// juego.
func SystemLanguage() string {
	const localeNameMaxLength = 85 // LOCALE_NAME_MAX_LENGTH

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetUserDefaultLocaleName")

	buf := make([]uint16, localeNameMaxLength)
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ret == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
