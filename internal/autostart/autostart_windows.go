//go:build windows

package autostart

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	procRegOpenKeyEx   = advapi32.NewProc("RegOpenKeyExW")
	procRegCreateKeyEx = advapi32.NewProc("RegCreateKeyExW")
	procRegQueryValue  = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueEx  = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValue = advapi32.NewProc("RegDeleteValueW")
	procRegCloseKey    = advapi32.NewProc("RegCloseKey")
)

const (
	hkeyCurrentUser = 0x80000001

	keyQueryValue = 0x0001
	keySetValue   = 0x0002

	regSZ = 1

	errorSuccess      = 0
	errorFileNotFound = 2
)

// Enabled dice si LolTips esta anotado para arrancar con Windows.
//
// Compara la ruta anotada con la del ejecutable actual, no solo la existencia
// de la entrada: si moviste el .exe, lo que quedo en el registro apunta a
// ninguna parte y Windows no va a arrancar nada. Decir "si" en ese caso seria
// mentir, y volver a tildar el checkbox es justo lo que arregla la ruta.
func Enabled() (bool, error) {
	key, existe, err := openRun(keyQueryValue)
	if err != nil || !existe {
		return false, err
	}
	defer procRegCloseKey.Call(key)

	stored, err := queryString(key, valueName)
	if err != nil || stored == "" {
		return false, err
	}

	self, err := os.Executable()
	if err != nil {
		return false, fmt.Errorf("autostart: no se pudo saber la ruta del programa: %w", err)
	}
	return samePath(unquote(stored), self), nil
}

// Enable anota LolTips para que arranque con Windows, con la ruta del
// ejecutable que esta corriendo ahora.
func Enable() error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("autostart: no se pudo saber la ruta del programa: %w", err)
	}

	key, err := createRun()
	if err != nil {
		return err
	}
	defer procRegCloseKey.Call(key)

	// Entre comillas porque la ruta puede tener espacios ("Archivos de
	// programa"): sin ellas Windows parte el comando en el primer espacio y
	// arranca cualquier cosa, o nada.
	utf, err := syscall.UTF16FromString(`"` + self + `"`)
	if err != nil {
		return fmt.Errorf("autostart: ruta invalida %q: %w", self, err)
	}
	name, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return err
	}

	ret, _, _ := procRegSetValueEx.Call(
		key, uintptr(unsafe.Pointer(name)), 0, regSZ,
		uintptr(unsafe.Pointer(&utf[0])),
		uintptr(len(utf)*2), // en bytes, incluyendo el \0 final
	)
	if ret != errorSuccess {
		return fmt.Errorf("autostart: no se pudo escribir en el registro (codigo %d)", ret)
	}
	return nil
}

// Disable borra la anotacion. Que no exista no es un error: el resultado que
// se pedia —que no arranque solo— ya se cumple.
func Disable() error {
	key, existe, err := openRun(keySetValue)
	if err != nil || !existe {
		return err
	}
	defer procRegCloseKey.Call(key)

	name, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return err
	}
	ret, _, _ := procRegDeleteValue.Call(key, uintptr(unsafe.Pointer(name)))
	if ret != errorSuccess && ret != errorFileNotFound {
		return fmt.Errorf("autostart: no se pudo borrar del registro (codigo %d)", ret)
	}
	return nil
}

// openRun abre la clave Run del usuario para leer o borrar.
//
// Que la clave NO exista es un estado normal, no un error, asi que devuelve
// existe=false y nadie se entera de nada raro. Pasa en perfiles donde nunca se
// anoto nada para arrancar: el runner de Windows del CI es uno, y la primera
// version de esto fallaba ahi con un "codigo 2" que no le dice nada a nadie.
// Sin clave no hay nada anotado, que es exactamente lo que responden [Enabled]
// y [Disable] en ese caso.
func openRun(access uintptr) (key uintptr, existe bool, err error) {
	path, err := syscall.UTF16PtrFromString(runKey)
	if err != nil {
		return 0, false, err
	}
	ret, _, _ := procRegOpenKeyEx.Call(
		hkeyCurrentUser, uintptr(unsafe.Pointer(path)), 0, access,
		uintptr(unsafe.Pointer(&key)),
	)
	if ret == errorFileNotFound {
		return 0, false, nil
	}
	if ret != errorSuccess {
		return 0, false, fmt.Errorf("autostart: no se pudo abrir %s (codigo %d)", runKey, ret)
	}
	return key, true, nil
}

// createRun la abre creandola si falta, para [Enable]: ahi si queremos
// escribir, y no tener donde no puede ser el motivo de no poder.
func createRun() (uintptr, error) {
	path, err := syscall.UTF16PtrFromString(runKey)
	if err != nil {
		return 0, err
	}
	var key, disposition uintptr
	ret, _, _ := procRegCreateKeyEx.Call(
		hkeyCurrentUser, uintptr(unsafe.Pointer(path)), 0, 0, 0,
		keySetValue, 0,
		uintptr(unsafe.Pointer(&key)),
		uintptr(unsafe.Pointer(&disposition)),
	)
	if ret != errorSuccess {
		return 0, fmt.Errorf("autostart: no se pudo abrir ni crear %s (codigo %d)", runKey, ret)
	}
	return key, nil
}

// queryString lee un valor de texto. Devuelve "" sin error cuando no existe,
// que es el caso normal: nadie prendio todavia el arranque automatico.
func queryString(key uintptr, name string) (string, error) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", err
	}

	var size uint32
	ret, _, _ := procRegQueryValue.Call(
		key, uintptr(unsafe.Pointer(namePtr)), 0, 0, 0,
		uintptr(unsafe.Pointer(&size)),
	)
	if ret == errorFileNotFound {
		return "", nil
	}
	if ret != errorSuccess {
		return "", fmt.Errorf("autostart: no se pudo leer del registro (codigo %d)", ret)
	}

	buf := make([]uint16, size/2+1)
	ret, _, _ = procRegQueryValue.Call(
		key, uintptr(unsafe.Pointer(namePtr)), 0, 0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if ret == errorFileNotFound {
		return "", nil
	}
	if ret != errorSuccess {
		return "", fmt.Errorf("autostart: no se pudo leer del registro (codigo %d)", ret)
	}
	return syscall.UTF16ToString(buf), nil
}

// unquote saca las comillas que pone [Enable]. Las entradas que escribio otra
// cosa pueden no tenerlas, de ahi que sea condicional.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

// samePath compara dos rutas de Windows: sin distinguir mayusculas y con las
// barras normalizadas, porque C:/x/y.exe y C:\x\y.exe son el mismo archivo.
func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
