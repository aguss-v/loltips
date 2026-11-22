package llm

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aguss-v/loltips/internal/config"
	"github.com/aguss-v/loltips/internal/secrets"
)

// TestContraElProveedorReal llama al proveedor configurado de verdad.
//
// Esta apagado por default porque gasta plata (o necesita el servidor local
// prendido) y porque el CI no tiene credenciales. Para correrlo:
//
//	$env:LOLTIPS_LLM_E2E = "1"
//	go test ./internal/llm/ -run Real -v
//
// Lee la configuracion y la API key reales, igual que el programa. Es la unica
// prueba que verifica que el formato del pedido, los headers y el parseo de la
// respuesta coinciden con lo que el proveedor espera hoy: los otros tests usan
// un servidor falso que responde lo que nosotros creemos que responde.
func TestContraElProveedorReal(t *testing.T) {
	if os.Getenv("LOLTIPS_LLM_E2E") == "" {
		t.Skip("apagado: pone LOLTIPS_LLM_E2E=1 para llamar al proveedor real")
	}

	settings, err := config.Load()
	if err != nil {
		t.Fatalf("no se pudo leer la configuracion: %v", err)
	}
	t.Logf("proveedor configurado: %q, modelo: %q", settings.Provider, settings.Model)

	// Diagnostico de la key sin exponerla: el prefijo identifica al proveedor
	// (sk-ant- es de Anthropic, sk-proj- de OpenAI) y el largo delata si se
	// pego cortada. Elegir el proveedor equivocado en el panel y pegar la key
	// del otro es el error mas facil de cometer, y da un 401 identico al de
	// una key vencida.
	provider := config.ProviderByID(settings.Provider)
	if provider.NeedsKey {
		if key, err := secrets.Get(secrets.Target(provider.ID)); err == nil {
			prefijo := key
			if len(prefijo) > 7 {
				prefijo = prefijo[:7]
			}
			t.Logf("key guardada en %q: %d caracteres, empieza con %q",
				secrets.Target(provider.ID), len(key), prefijo)
		} else {
			t.Logf("no se pudo leer la key: %v", err)
		}
	}

	rewriter, err := New(settings)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Logf("usando: %s", rewriter.Name())

	req := pedido()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	inicio := time.Now()
	lines, err := rewriter.Rewrite(ctx, req)
	elapsed := time.Since(inicio)
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}

	t.Logf("respondio en %v", elapsed)
	for i, fact := range req.Facts {
		t.Logf("\n  antes [%s] %s: %s\n  despues: %s", fact.Label, fact.Enemy, fact.Text, lines[i])
	}

	if len(lines) != len(req.Facts) {
		t.Fatalf("rompio el contrato uno a uno: %d lineas para %d hechos", len(lines), len(req.Facts))
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			t.Errorf("linea %d vacia", i)
		}
		if len([]rune(line)) > maxTipRunes {
			t.Errorf("linea %d demasiado larga: %d caracteres", i, len([]rune(line)))
		}
	}

	// El presupuesto real: los tips tienen que estar en los primeros segundos
	// de la champ select. Si esto tarda mas, el timeout de 4s de cmd/loltips va
	// a descartar la respuesta y nunca se van a ver los tips de IA.
	if elapsed > 4*time.Second {
		t.Errorf("tardo %v, mas que el presupuesto de 4s del programa", elapsed)
	}
}

// TestConLaKeyDeAnthropic prueba el camino de Anthropic con la key que este
// guardada, sin importar que proveedor este elegido en la configuracion.
//
// Existe porque la confusion mas facil de cometer es elegir un proveedor y
// pegar la key del otro: ahi el test de arriba falla con un 401 y no llega a
// probar nada del codigo. Se saltea solo si no hay una key de Anthropic.
func TestConLaKeyDeAnthropic(t *testing.T) {
	if os.Getenv("LOLTIPS_LLM_E2E") == "" {
		t.Skip("apagado: pone LOLTIPS_LLM_E2E=1 para llamar al proveedor real")
	}

	var key string
	for _, provider := range config.Providers {
		if !provider.NeedsKey {
			continue
		}
		stored, err := secrets.Get(secrets.Target(provider.ID))
		if err == nil && strings.HasPrefix(stored, "sk-ant-") {
			key = stored
			t.Logf("usando la key de Anthropic guardada en %q", secrets.Target(provider.ID))
			break
		}
	}
	if key == "" {
		t.Skip("no hay ninguna key de Anthropic guardada")
	}

	client := newAnthropic(key, "")
	req := pedido()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	inicio := time.Now()
	lines, err := client.Rewrite(ctx, req)
	elapsed := time.Since(inicio)
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}

	t.Logf("%s respondio en %v", client.Name(), elapsed)
	for i, fact := range req.Facts {
		t.Logf("\n  ANTES   [%s] %s: %s\n  DESPUES: %s", fact.Label, fact.Enemy, fact.Text, lines[i])
	}

	if elapsed > 4*time.Second {
		t.Errorf("tardo %v, mas que el presupuesto de 4s del programa", elapsed)
	}
}
