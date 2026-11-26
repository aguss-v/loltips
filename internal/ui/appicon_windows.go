//go:build windows

package ui

import (
	_ "embed"
	"encoding/binary"
	"sync"
	"syscall"
	"unsafe"
)

// El .ico vive en esta carpeta y no al lado del main porque go:embed solo ve
// archivos de su propio directorio hacia abajo. El .syso que le da el icono al
// archivo en el Explorador sale de este mismo archivo, asi que hay una sola
// copia del logo en el repo (ver CONTRIBUTING.md).
//
//go:embed loltips.ico
var icoApp []byte

const (
	smCxIcon   = 11
	smCyIcon   = 12
	smCxSmIcon = 49
	smCySmIcon = 50

	// Version de recurso que espera CreateIconFromResourceEx para un icono
	// moderno. Con 0x00020000 interpreta el formato de Windows 2.x.
	iconVersion30 = 0x00030000
)

var (
	procCreateIconFromRes = user32.NewProc("CreateIconFromResourceEx")

	iconosOnce  sync.Once
	iconoGrande syscall.Handle
	iconoChico  syscall.Handle
)

// iconosApp devuelve el logo en los dos tamanios que pide Windows: el grande
// para Alt+Tab y la barra de tareas, el chico para la barra de titulo y la
// bandeja. Se crean una vez y duran lo que dura el proceso, asi que no hay
// nada que liberar. Si el .ico no se puede leer caen al icono generico del
// sistema: feo, pero la ventana sigue siendo usable.
func iconosApp() (grande, chico syscall.Handle) {
	iconosOnce.Do(func() {
		iconoGrande = crearIcono(metrica(smCxIcon), metrica(smCyIcon))
		iconoChico = crearIcono(metrica(smCxSmIcon), metrica(smCySmIcon))
		if iconoGrande == 0 || iconoChico == 0 {
			generico, _, _ := procLoadIcon.Call(0, idiApplication)
			if iconoGrande == 0 {
				iconoGrande = syscall.Handle(generico)
			}
			if iconoChico == 0 {
				iconoChico = syscall.Handle(generico)
			}
		}
	})
	return iconoGrande, iconoChico
}

func metrica(indice int) int {
	v, _, _ := procGetSystemMetrics.Call(uintptr(indice))
	return int(v)
}

func crearIcono(ancho, alto int) syscall.Handle {
	img, _ := mejorImagen(icoApp, ancho)
	if len(img) == 0 {
		return 0
	}
	h, _, _ := procCreateIconFromRes.Call(
		uintptr(unsafe.Pointer(&img[0])), uintptr(len(img)),
		1, // fIcon: icono, no cursor
		iconVersion30,
		uintptr(ancho), uintptr(alto),
		0, // LR_DEFAULTCOLOR
	)
	return syscall.Handle(h)
}

// mejorImagen recorre el directorio del .ico y devuelve la imagen mas chica
// que llegue al ancho pedido; si ninguna llega, la mas grande que haya.
// Achicar se ve bien, agrandar queda borroso.
func mejorImagen(ico []byte, ancho int) ([]byte, int) {
	if len(ico) < 6 || binary.LittleEndian.Uint16(ico[2:]) != 1 {
		return nil, 0
	}
	elegida, elegido := []byte(nil), 0
	for i := 0; i < int(binary.LittleEndian.Uint16(ico[4:])); i++ {
		e := 6 + 16*i
		if e+16 > len(ico) {
			break
		}
		lado := int(ico[e])
		if lado == 0 {
			lado = 256 // en el formato, 256 se escribe como 0
		}
		largo := int(binary.LittleEndian.Uint32(ico[e+8:]))
		desde := int(binary.LittleEndian.Uint32(ico[e+12:]))
		if largo <= 0 || desde < 6 || desde+largo > len(ico) {
			continue
		}
		if elegido == 0 || gana(lado, elegido, ancho) {
			elegida, elegido = ico[desde:desde+largo], lado
		}
	}
	return elegida, elegido
}

// gana dice si el lado nuevo es mejor eleccion que el actual para el ancho
// pedido: entre los que alcanzan, el mas chico; si ninguno alcanza, el mayor.
func gana(nuevo, actual, ancho int) bool {
	if nuevo >= ancho {
		return actual < ancho || nuevo < actual
	}
	return actual < ancho && nuevo > actual
}
