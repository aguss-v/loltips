//go:build windows

package main

import (
	"os"
	"syscall"
)

// Constantes de kernel32 para inspeccionar la salida estandar.
const (
	attachParentProcess = ^uintptr(0) // (DWORD)-1
	invalidHandleValue  = ^uintptr(0) // (HANDLE)-1

	stdInputHandle  = ^uintptr(9)  // (DWORD)-10
	stdOutputHandle = ^uintptr(10) // (DWORD)-11
	stdErrorHandle  = ^uintptr(11) // (DWORD)-12

	fileTypeUnknown = 0x0000
)

var (
	kernel32DLL       = syscall.NewLazyDLL("kernel32.dll")
	procAttachConsole = kernel32DLL.NewProc("AttachConsole")
	procGetStdHandle  = kernel32DLL.NewProc("GetStdHandle")
	procGetFileType   = kernel32DLL.NewProc("GetFileType")
)

// attachParentConsole reengancha la salida estandar a la consola desde la que
// se ejecuto el programa, si hay una y si hace falta.
//
// Hace falta porque el binario de release se compila para el subsistema GUI
// (-ldflags -H=windowsgui). Eso es lo que evita la ventana negra cuando alguien
// lo abre con doble clic, pero tambien significa que el proceso no tiene
// consola propia: sin esto, `loltips -paths` desde una terminal no imprimiria
// nada.
//
// La parte sutil es el "si hace falta". Si quien lanzo el programa redirigio la
// salida a un archivo o a un pipe (`loltips -paths > salida.txt`, o cualquier
// script), el handle que heredamos ES valido y hay que dejarlo en paz:
// reemplazarlo por CONOUT$ mandaria el texto a la consola y el archivo quedaria
// vacio. Asi que solo se reabre lo que esta roto.
//
// Detalle conocido de Windows: la terminal no espera a un proceso del
// subsistema GUI, asi que la salida aparece despues de que volvio el prompt.
// Es molesto, pero es mucho mejor que no imprimir nada.
// Devuelve si quedo enganchado a una consola. Eso decide como se reportan los
// errores: con consola alcanza stderr; sin consola (doble clic) hay que mostrar
// un cartel, porque si no el programa falla en absoluto silencio.
func attachParentConsole() bool {
	if ret, _, _ := procAttachConsole.Call(attachParentProcess); ret == 0 {
		return false // no hay consola padre: se abrio con doble clic
	}

	if !stdHandleUsable(stdOutputHandle) {
		if out, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stdout = out
		}
	}
	if !stdHandleUsable(stdErrorHandle) {
		if errOut, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			os.Stderr = errOut
		}
	}
	if !stdHandleUsable(stdInputHandle) {
		if in, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
			os.Stdin = in
		}
	}
	return true
}

// stdHandleUsable dice si un handle estandar sirve para escribir o leer. Un
// proceso del subsistema GUI arranca sin consola, asi que los suyos pueden
// venir en cero o en INVALID_HANDLE_VALUE; y un handle que existe pero no es de
// ningun tipo conocido (GetFileType devuelve FILE_TYPE_UNKNOWN sin error)
// tampoco sirve.
func stdHandleUsable(which uintptr) bool {
	handle, _, _ := procGetStdHandle.Call(which)
	if handle == 0 || handle == invalidHandleValue {
		return false
	}
	fileType, _, _ := procGetFileType.Call(handle)
	return fileType != fileTypeUnknown
}
