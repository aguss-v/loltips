//go:build windows

package ui

import "testing"

// Si alguien regenera el .ico y le saca medidas, esto lo avisa antes de que el
// icono aparezca borroso en la bandeja.
func TestMejorImagenEligeLaMedidaJusta(t *testing.T) {
	casos := []struct {
		ancho    int
		esperado int
	}{
		{16, 16},
		{17, 24}, // no hay 17: la mas chica que alcanza
		{32, 32},
		{48, 48},
		{300, 256}, // ninguna alcanza: la mas grande que hay
	}
	for _, c := range casos {
		img, lado := mejorImagen(icoApp, c.ancho)
		if lado != c.esperado {
			t.Errorf("ancho %d: eligio %d, esperaba %d", c.ancho, lado, c.esperado)
		}
		if len(img) == 0 {
			t.Errorf("ancho %d: imagen vacia", c.ancho)
		}
	}
}

func TestMejorImagenConBasuraNoRevienta(t *testing.T) {
	for _, malo := range [][]byte{nil, {0}, {0, 0, 1, 0}, {0, 0, 9, 9, 1, 0}} {
		if img, _ := mejorImagen(malo, 16); img != nil {
			t.Errorf("%v: devolvio algo", malo)
		}
	}
	// Directorio que promete una imagen fuera del archivo.
	corto := append([]byte{0, 0, 1, 0, 1, 0}, make([]byte, 16)...)
	corto[6+8] = 0xff // largo enorme
	if img, _ := mejorImagen(corto, 16); img != nil {
		t.Error("acepto un offset fuera del archivo")
	}
}
