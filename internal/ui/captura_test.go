//go:build windows

package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

var (
	procCreateDIBSection = gdi32.NewProc("CreateDIBSection")
	procGdiFlush         = gdi32.NewProc("GdiFlush")
)

// Dibuja la ventana de tips en memoria y la guarda como PNG, sin abrir nada en
// pantalla: la captura del README no tiene que robarle el foco a nadie ni
// sacar al juego de pantalla completa. No corre sola.
func TestCapturaParaElReadme(t *testing.T) {
	destino := os.Getenv("LOLTIPS_SHOT")
	if destino == "" {
		t.Skip("solo a mano: LOLTIPS_SHOT=1")
	}
	if destino == "1" {
		// go test corre adentro del paquete, asi que una ruta relativa del
		// repo no sirve. Con 1 va a donde la espera el README.
		destino = "../../docs/ventana.png"
	}

	view := vistaDeEjemplo(t)

	w := &tipsWindow{fonts: newTipsFonts(screenDPI())}
	w.entries = w.estabilizar(view.Entries)
	w.analysis = view.Analysis
	defer w.fonts.delete()

	ancho := scaled(400) - scaled(16) // el ancho del cliente, sin la barra de scroll
	alto := w.dibujarTarjetas(0, ancho, 0) + scaled(12)

	memDC, _, _ := procCreateCompatDC.Call(0)
	defer procDeleteDC.Call(memDC)

	cab := bitmapInfoHeader{
		Size:  uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width: int32(ancho), Height: int32(-alto), // negativo: de arriba hacia abajo
		Planes: 1, BitCount: 32,
	}
	var bits unsafe.Pointer
	bmp, _, _ := procCreateDIBSection.Call(memDC, uintptr(unsafe.Pointer(&cab)),
		0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		t.Fatal("CreateDIBSection fallo")
	}
	defer procDeleteObject.Call(bmp)

	viejo, _, _ := procSelectObject.Call(memDC, bmp)
	defer procSelectObject.Call(memDC, viejo)

	dc := syscall.Handle(memDC)
	procSetBkMode.Call(memDC, transparent)
	rellenar(dc, rect{Right: int32(ancho), Bottom: int32(alto)}, colFondo)
	w.dibujarTarjetas(dc, ancho, 0)
	procGdiFlush.Call()

	pix := unsafe.Slice((*byte)(bits), ancho*alto*4)
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			o := (y*ancho + x) * 4
			img.SetRGBA(x, y, color.RGBA{pix[o+2], pix[o+1], pix[o], 255})
		}
	}

	f, err := os.Create(destino)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: %dx%d", destino, ancho, alto)
}

// vistaDeEjemplo es una champ select inventada, en ingles porque el README
// esta en ingles, con textos del mismo largo que los de verdad.
func vistaDeEjemplo(t *testing.T) TipsView {
	t.Helper()
	SetLang("en")
	icono := func(id string) []byte {
		b, err := os.ReadFile("testdata/" + id + ".png")
		if err != nil {
			t.Logf("sin miniatura para %s: %v", id, err)
			return nil
		}
		return b
	}
	return TipsView{
		Title: "Vayne in BOT",
		Entries: []TipEntry{
			{Label: "you", Enemy: "Vayne", ChampionID: 67, Icon: icono("67"),
				Text: "Three of the five hit harder than you early on: avoid fights before minute ten and do not stand in front."},
			{Label: "comp", Text: "Almost all of their damage is magic: one null-magic cloak is worth more than armour."},
			{Label: "lane", Enemy: "Caitlyn", ChampionID: 51, Icon: icono("51"),
				Text: "She outranges you: if she lets you stand comfortably, you already won the trade. Her trap slows you right before the big shot."},
			{Label: "duo", Enemy: "Maokai", ChampionID: 57, Icon: icono("57"),
				Text: "His W reaches you once it is out: do not try to dodge it, get ready for the root."},
			{Label: "jungle", Enemy: "Shaco", ChampionID: 35, Icon: icono("35"),
				Text: "His boxes make you run without him being nearby: if you step on one in the brush, the gank already started."},
		},
		Analysis: []string{
			"Your team wins this game by fighting together around mid, where Vayne gets the space she needs.",
			"The most dangerous one is Maokai: his tankiness and crowd control make team fights much harder.",
			"In the first minutes, stay grouped with your jungler and avoid unfavourable one-on-one fights.",
		},
	}
}
