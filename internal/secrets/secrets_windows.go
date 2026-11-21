//go:build windows

package secrets

import (
	"errors"
	"fmt"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	advapi32       = syscall.NewLazyDLL("advapi32.dll")
	procCredWrite  = advapi32.NewProc("CredWriteW")
	procCredRead   = advapi32.NewProc("CredReadW")
	procCredDelete = advapi32.NewProc("CredDeleteW")
	procCredFree   = advapi32.NewProc("CredFree")
)

const (
	credTypeGeneric         = 1 // CRED_TYPE_GENERIC
	credPersistLocalMachine = 2 // CRED_PERSIST_LOCAL_MACHINE

	// CRED_MAX_CREDENTIAL_BLOB_SIZE. Una API key son ~150 caracteres, asi que
	// sobra; el chequeo esta para dar un error claro en vez de un fallo opaco
	// de la API.
	maxBlobBytes = 2560

	errorNotFound = syscall.Errno(1168) // ERROR_NOT_FOUND
)

// credentialW es CREDENTIALW de wincred.h. El orden y los tipos tienen que
// coincidir exactamente: el padding que Go inserta entre CredentialBlobSize
// (uint32) y CredentialBlob (puntero) es el mismo que inserta el compilador de
// C, asi que la estructura calza sin campos de relleno explicitos.
type credentialW struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

// Set guarda (o reemplaza) un secreto.
func Set(target, secret string) error {
	if target == "" {
		return errors.New("secrets: el nombre no puede estar vacio")
	}
	if secret == "" {
		return errors.New("secrets: el secreto no puede estar vacio")
	}

	// El Credential Manager espera el blob en UTF-16: es lo que hace que el
	// valor se vea bien si el usuario lo abre desde el panel de Windows.
	blob := utf16Bytes(secret)
	if len(blob) > maxBlobBytes {
		return fmt.Errorf("secrets: el secreto ocupa %d bytes y el Credential Manager admite %d", len(blob), maxBlobBytes)
	}

	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return fmt.Errorf("secrets: nombre invalido: %w", err)
	}
	comment, err := syscall.UTF16PtrFromString("LolTips")
	if err != nil {
		return fmt.Errorf("secrets: comentario invalido: %w", err)
	}

	cred := credentialW{
		Type:               credTypeGeneric,
		TargetName:         name,
		Comment:            comment,
		CredentialBlobSize: uint32(len(blob)),
		CredentialBlob:     &blob[0],
		Persist:            credPersistLocalMachine,
	}

	ret, _, callErr := procCredWrite.Call(uintptr(unsafe.Pointer(&cred)), 0)
	if ret == 0 {
		return fmt.Errorf("secrets: CredWriteW fallo: %w", callErr)
	}
	return nil
}

// Get devuelve un secreto guardado. Si no existe, devuelve ErrNotFound.
func Get(target string) (string, error) {
	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return "", fmt.Errorf("secrets: nombre invalido: %w", err)
	}

	var cred *credentialW
	ret, _, callErr := procCredRead.Call(
		uintptr(unsafe.Pointer(name)),
		credTypeGeneric,
		0,
		uintptr(unsafe.Pointer(&cred)),
	)
	if ret == 0 {
		if errors.Is(callErr, errorNotFound) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("secrets: CredReadW fallo: %w", callErr)
	}
	// La memoria la asigno la API: la libera CredFree, no el GC de Go.
	defer procCredFree.Call(uintptr(unsafe.Pointer(cred)))

	if cred.CredentialBlobSize == 0 || cred.CredentialBlob == nil {
		return "", nil
	}
	blob := unsafe.Slice(cred.CredentialBlob, int(cred.CredentialBlobSize))
	return stringFromUTF16Bytes(blob), nil
}

// Delete borra un secreto. Si no existe, devuelve ErrNotFound.
func Delete(target string) error {
	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return fmt.Errorf("secrets: nombre invalido: %w", err)
	}

	ret, _, callErr := procCredDelete.Call(uintptr(unsafe.Pointer(name)), credTypeGeneric, 0)
	if ret == 0 {
		if errors.Is(callErr, errorNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("secrets: CredDeleteW fallo: %w", callErr)
	}
	return nil
}

func utf16Bytes(s string) []byte {
	encoded := utf16.Encode([]rune(s))
	out := make([]byte, len(encoded)*2)
	for i, u := range encoded {
		out[i*2] = byte(u)
		out[i*2+1] = byte(u >> 8)
	}
	return out
}

func stringFromUTF16Bytes(b []byte) string {
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = uint16(b[i*2]) | uint16(b[i*2+1])<<8
	}
	return string(utf16.Decode(units))
}
