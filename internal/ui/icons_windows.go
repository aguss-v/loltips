//go:build windows

package ui

import (
	"bytes"
	"image"
	"image/png"
	"syscall"
	"unsafe"
)

// Las miniaturas de los campeones.
//
// El PNG lo baja el cliente de LoL (es un asset local, no internet) y lo
// decodifica `image/png`, que viene en la biblioteca estandar: sin GDI+, sin
// WIC y sin dependencias. Despues se le pasan los pixeles crudos a GDI, que
// ademas escala por nosotros.
//
// Se cachean decodificadas y por campeon. En una partida son diez como mucho,
// y en toda una sesion no llegan a los 170: unos pocos MB en el peor caso que
// no va a pasar nunca.

var (
	procStretchDIBits   = gdi32.NewProc("StretchDIBits")
	procSetStretchMode  = gdi32.NewProc("SetStretchBltMode")
	iconosDecodificados = map[int]*iconoBGRA{} // solo se toca desde el hilo de la UI
)

const (
	stretchHalftone = 4 // suaviza al achicar; sin esto los retratos quedan dentados
	dibRGBColors    = 0
)

// iconoBGRA son los pixeles en el orden que espera GDI, de arriba hacia abajo.
type iconoBGRA struct {
	ancho, alto int
	pix         []byte
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// icono devuelve la miniatura lista para dibujar, decodificando una sola vez.
//
// La clave es el id del campeon y no los bytes: asi un pick que se repite en
// cada actualizacion de la champ select no vuelve a decodificar nada.
func icono(championID int, raw []byte) *iconoBGRA {
	if championID <= 0 || len(raw) == 0 {
		return nil
	}
	if cached, ok := iconosDecodificados[championID]; ok {
		return cached
	}

	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		iconosDecodificados[championID] = nil // no reintentar algo que no es PNG
		return nil
	}

	b := img.Bounds()
	ic := &iconoBGRA{ancho: b.Dx(), alto: b.Dy()}
	ic.pix = make([]byte, ic.ancho*ic.alto*4)

	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA() // 16 bits por canal
			ic.pix[i] = byte(bl >> 8)
			ic.pix[i+1] = byte(g >> 8)
			ic.pix[i+2] = byte(r >> 8)
			ic.pix[i+3] = 0xFF // los retratos son opacos
			i += 4
		}
	}

	iconosDecodificados[championID] = ic
	return ic
}

// dibujarIcono copia la miniatura escalada al rectangulo pedido.
func dibujarIcono(hdc syscall.Handle, ic *iconoBGRA, r rect) {
	if ic == nil || len(ic.pix) == 0 {
		return
	}

	// Height negativo = los pixeles van de arriba hacia abajo, que es como los
	// dejo el decodificador. Con el positivo, los campeones salen cabeza abajo.
	bi := bitmapInfoHeader{
		Size:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:    int32(ic.ancho),
		Height:   -int32(ic.alto),
		Planes:   1,
		BitCount: 32,
	}

	procSetStretchMode.Call(uintptr(hdc), stretchHalftone)
	procStretchDIBits.Call(
		uintptr(hdc),
		uintptr(r.Left), uintptr(r.Top),
		uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
		0, 0, uintptr(ic.ancho), uintptr(ic.alto),
		uintptr(unsafe.Pointer(&ic.pix[0])),
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors, srcCopy,
	)
}

// asegura que image sigue importado aunque cambie el decodificador.
var _ image.Image
