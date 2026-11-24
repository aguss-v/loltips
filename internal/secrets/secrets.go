// Package secrets guarda secretos en el almacen de credenciales del sistema
// operativo, no en archivos.
//
// En Windows es el Credential Manager, por tres funciones de advapi32
// (CredWriteW / CredReadW / CredDeleteW) llamadas con syscall: sin
// dependencias, respetando [ADR 0007]. Windows cifra el blob con DPAPI bajo la
// cuenta del usuario.
//
// Lo que esto protege y lo que no, dicho sin vueltas: una credencial generica
// la puede leer CUALQUIER proceso que corra como el mismo usuario. Sirve contra
// otros usuarios de la maquina y contra que la key termine en un archivo de
// texto que algun dia se sube a un repositorio. No sirve contra malware
// corriendo con tu cuenta -- para eso no hay almacen que alcance.
//
// [ADR 0007]: docs/adr/0007-solo-biblioteca-estandar.md
package secrets

import (
	"errors"
	"strings"
)

// ErrNotFound indica que no hay ningun secreto guardado con ese nombre.
var ErrNotFound = errors.New("secrets: no hay un secreto guardado con ese nombre")

// ErrUnsupported lo devuelven las plataformas sin implementacion. El paquete
// compila en todas para que el CI pueda correr en Linux ([ADR 0007]); solo
// Windows tiene almacen.
var ErrUnsupported = errors.New("secrets: esta plataforma no tiene un almacen de credenciales soportado")

// Target arma el nombre con el que se guarda la credencial de un proveedor.
// Queda visible en el Credential Manager de Windows, asi que conviene que se
// entienda de quien es.
func Target(provider string) string {
	provider = strings.TrimSpace(strings.ToLower(provider))
	if provider == "" {
		provider = "default"
	}
	return "LolTips/" + provider
}

// Hint devuelve los ultimos caracteres de un secreto, para que el panel pueda
// mostrar "configurada, termina en 4f2a" sin mostrar la key.
//
// Con secretos muy cortos no devuelve nada: cuatro de ocho caracteres ya es
// medio secreto.
func Hint(secret string) string {
	const n = 4
	if len(secret) < n*3 {
		return ""
	}
	return secret[len(secret)-n:]
}
