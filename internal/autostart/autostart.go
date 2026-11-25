// Package autostart prende y apaga el arranque automatico de LolTips con
// Windows.
//
// Es la clave Run del usuario en el registro
// (HKCU\Software\Microsoft\Windows\CurrentVersion\Run), por cinco funciones de
// advapi32 llamadas con syscall: sin dependencias, respetando [ADR 0007].
// HKCU y no HKLM a proposito, igual que todo lo demas que hace la app: no pide
// administrador y no toca nada de los otros usuarios de la maquina.
//
// **El registro es la verdad, no config.json.** Si el estado viviera en la
// configuracion, alguien que desactiva el arranque desde el Administrador de
// tareas veria el checkbox tildado y la app apagada, y no habria forma de
// saber cual de los dos miente. [Enabled] pregunta al registro cada vez.
//
// Que esta opcion exista arrancada en cero no es un detalle: una app que se
// mete en el arranque de la PC sin preguntar es exactamente lo que hace el
// software que no queremos ser. La prende el usuario desde el panel, nunca
// nosotros.
//
// [ADR 0007]: docs/adr/0007-solo-biblioteca-estandar.md
package autostart

import "errors"

// ErrUnsupported lo devuelven las plataformas sin implementacion. El paquete
// compila en todas para que el CI pueda correr en Linux ([ADR 0007]); solo
// Windows tiene una clave Run.
//
// [ADR 0007]: docs/adr/0007-solo-biblioteca-estandar.md
var ErrUnsupported = errors.New("autostart: esta plataforma no tiene arranque automatico soportado")

// Estos dos son el CONTRATO CON EL INSTALADOR, no detalles internos.
//
// installer/loltips.iss escribe la misma entrada cuando alguien tilda la tarea
// de arranque, y el panel la lee de vuelta con [Enabled]: si los literales no
// coincidieran, la casilla del panel hablaria de una entrada ajena y diria
// cualquier cosa, sin que nada falle a la vista. Por eso hay un test que
// compara estas constantes contra el .iss de verdad (ver autostart_test.go).
const (
	// runKey es la clave Run del usuario: lo que Windows arranca al iniciar
	// sesion.
	runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

	// valueName es el nombre con el que aparece la entrada. Queda a la vista
	// en el Administrador de tareas, asi que es el nombre del programa y nada
	// mas.
	valueName = "LolTips"
)
