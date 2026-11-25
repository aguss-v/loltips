package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func pedido() Request {
	return Request{
		Lang:    "es",
		MyChamp: "Jinx",
		MyRole:  "BOT",
		Facts: []Fact{
			{Label: "duo", Enemy: "Blitzcrank", Text: "No te pares a campo abierto: su gancho es el inicio de casi todas sus muertes."},
			{Label: "carril", Enemy: "Caitlyn", Text: "Tiene el rango más largo del carril: de frente no vas a ganar un cambio de golpes."},
		},
	}
}

// El contrato uno a uno es lo que hace que validar sea contar líneas. Si esto
// se afloja, hay que parsear lo que el modelo quiera inventar.
func TestParseLinesRespetaElContrato(t *testing.T) {
	req := pedido()

	t.Run("dos lineas limpias", func(t *testing.T) {
		got, err := parseLines(req, "Primera linea.\nSegunda linea.")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(got) != 2 || got[0] != "Primera linea." {
			t.Errorf("got %q", got)
		}
	})

	t.Run("perdona numeracion, viñetas y corchetes", func(t *testing.T) {
		got, err := parseLines(req, "1. Primera.\n- [duo] Segunda.")
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if got[0] != "Primera." || got[1] != "Segunda." {
			t.Errorf("no limpió el formato: %q", got)
		}
	})

	t.Run("ignora lineas vacias", func(t *testing.T) {
		if _, err := parseLines(req, "\nPrimera.\n\n\nSegunda.\n\n"); err != nil {
			t.Errorf("las líneas en blanco no deberían contar: %v", err)
		}
	})

	t.Run("rechaza otra cantidad", func(t *testing.T) {
		for _, raw := range []string{"Una sola.", "Una.\nDos.\nTres.", ""} {
			if _, err := parseLines(req, raw); err == nil {
				t.Errorf("%q: esperaba error por cantidad", raw)
			}
		}
	})

	t.Run("recorta lo demasiado largo", func(t *testing.T) {
		largo := strings.Repeat("a", 400)
		got, err := parseLines(req, largo+"\n"+largo)
		if err != nil {
			t.Fatal(err)
		}
		if len([]rune(got[0])) != maxTipRunes {
			t.Errorf("no recortó: %d caracteres", len([]rune(got[0])))
		}
	})

	t.Run("saca caracteres de control", func(t *testing.T) {
		got, err := parseLines(req, "Pri\x1b[2Jmera.\nSegunda.")
		if err != nil {
			t.Fatal(err)
		}
		if strings.ContainsRune(got[0], 0x1b) {
			t.Errorf("sobrevivió un escape: %q", got[0])
		}
	})
}

func TestBuildPrompt(t *testing.T) {
	system, user := buildPrompt(pedido())

	if !strings.Contains(system, "SOLO los hechos") {
		t.Error("el prompt de sistema perdió la regla de no inventar")
	}
	for _, esperado := range []string{"Jinx", "BOT", "Blitzcrank", "Caitlyn", "2 líneas"} {
		if !strings.Contains(user, esperado) {
			t.Errorf("el bloque de datos no contiene %q", esperado)
		}
	}

	// La garantía de privacidad: en el prompt no hay dónde meter un dato
	// personal, porque Request no tiene ningún campo para eso.
	if strings.Contains(user, "@") || strings.Contains(user, "puuid") {
		t.Errorf("el prompt tiene algo que parece un dato personal:\n%s", user)
	}

	if s, _ := buildPrompt(Request{Lang: "ja", Facts: pedido().Facts}); !strings.Contains(s, "ONLY the facts") {
		t.Error("un idioma desconocido debería caer al inglés")
	}
}

func TestAnthropicRewrite(t *testing.T) {
	var recibido struct {
		Model     string `json:"model"`
		MaxTokens int    `json:"max_tokens"`
		System    string `json:"system"`
		Thinking  struct {
			Type string `json:"type"`
		} `json:"thinking"`
		// Puntero para distinguir "mandado en cero" de "no mandado".
		Temperature *float64 `json:"temperature"`
		Messages    []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	var apiKey, version string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path inesperado: %s", r.URL.Path)
		}
		apiKey = r.Header.Get("x-api-key")
		version = r.Header.Get("anthropic-version")

		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &recibido); err != nil {
			t.Errorf("pedido ilegible: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"content":[{"type":"text","text":"Primera.\nSegunda."}]}`)
	}))
	defer server.Close()

	client := newAnthropic("sk-ant-de-prueba", "")
	client.base = server.URL

	got, err := client.Rewrite(context.Background(), pedido())
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	if len(got) != 2 || got[0] != "Primera." {
		t.Errorf("got %q", got)
	}

	if apiKey != "sk-ant-de-prueba" {
		t.Errorf("la key no viajó en el header x-api-key: %q", apiKey)
	}
	if version == "" {
		t.Error("falta el header anthropic-version")
	}
	if recibido.Model != defaultAnthropicModel {
		t.Errorf("modelo = %q, esperaba el default %q", recibido.Model, defaultAnthropicModel)
	}
	// Las dos regresiones que encontramos llamando a la API de verdad.
	//
	// Razonamiento apagado: con el default activado, el modelo se come todo el
	// max_tokens pensando y devuelve CERO lineas de texto.
	if recibido.Thinking.Type != "disabled" {
		t.Errorf("thinking = %q, tiene que ir en \"disabled\"", recibido.Thinking.Type)
	}
	// Y temperature no se manda: la API la rechaza con un 400 en estos modelos.
	if recibido.Temperature != nil {
		t.Errorf("no hay que mandarle temperature a Anthropic, y se mando %v", *recibido.Temperature)
	}
	if recibido.MaxTokens <= 0 || recibido.MaxTokens > 1000 {
		t.Errorf("max_tokens fuera de rango: %d", recibido.MaxTokens)
	}
	if recibido.System == "" || len(recibido.Messages) != 1 {
		t.Errorf("la llamada no tiene la forma esperada: %+v", recibido)
	}
}

func TestAnthropicPropagaElError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"error":{"message":"invalid x-api-key"}}`)
	}))
	defer server.Close()

	client := newAnthropic("sk-mala", "")
	client.base = server.URL

	_, err := client.Rewrite(context.Background(), pedido())
	if err == nil {
		t.Fatal("esperaba error")
	}
	// El mensaje del proveedor sirve para diagnosticar, pero la key no puede
	// aparecer en ningún error.
	if !strings.Contains(err.Error(), "invalid x-api-key") {
		t.Errorf("el error no dice qué pasó: %v", err)
	}
	if strings.Contains(err.Error(), "sk-mala") {
		t.Errorf("el error filtró la API key: %v", err)
	}
}

// El servidor local habla el mismo protocolo que OpenAI, y sin key.
func TestModeloLocalDescubreElModelo(t *testing.T) {
	var modeloUsado, autorizacion string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		autorizacion = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/v1/models":
			io.WriteString(w, `{"data":[{"id":"llama3.1:8b"},{"id":"otro"}]}`)
		case "/v1/chat/completions":
			var body struct {
				Model string `json:"model"`
			}
			data, _ := io.ReadAll(r.Body)
			json.Unmarshal(data, &body)
			modeloUsado = body.Model
			io.WriteString(w, `{"choices":[{"message":{"content":"Una.\nDos."}}]}`)
		default:
			t.Errorf("path inesperado: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := newOpenAICompatible("local", server.URL, "", "")
	got, err := client.Rewrite(context.Background(), pedido())
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("got %q", got)
	}
	if modeloUsado != "llama3.1:8b" {
		t.Errorf("no usó el primer modelo de la lista: %q", modeloUsado)
	}
	if autorizacion != "" {
		t.Errorf("el modelo local no debería mandar Authorization: %q", autorizacion)
	}
}

func TestModeloLocalSinModelosDisponibles(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[]}`)
	}))
	defer server.Close()

	client := newOpenAICompatible("local", server.URL, "", "")
	if _, err := client.Rewrite(context.Background(), pedido()); err == nil {
		t.Fatal("esperaba un error explicando que hay que elegir un modelo")
	} else if !strings.Contains(err.Error(), "configuración") {
		t.Errorf("el error no dice qué hacer: %v", err)
	}
}

// El timeout es la decisión que hace que la IA solo pueda mejorar la salida: si
// tarda, quien llama ya tiene los tips deterministas en pantalla.
func TestRespetaElTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer server.Close()

	client := newAnthropic("sk-x", "")
	client.base = server.URL

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	inicio := time.Now()
	if _, err := client.Rewrite(ctx, pedido()); err == nil {
		t.Fatal("esperaba error por timeout")
	}
	if elapsed := time.Since(inicio); elapsed > time.Second {
		t.Errorf("tardó %v: no respetó el contexto", elapsed)
	}
}

func TestSinHechosNoLlamaANadie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("no debería haber llamado al proveedor sin hechos que reescribir")
	}))
	defer server.Close()

	client := newAnthropic("sk-x", "")
	client.base = server.URL

	got, err := client.Rewrite(context.Background(), Request{Lang: "es"})
	if err != nil || got != nil {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestFactsFrom(t *testing.T) {
	facts := FactsFrom(
		[]string{"duo", "carril"},
		[]string{"Blitzcrank", "Caitlyn"},
		[]string{"uno", "dos"},
	)
	if len(facts) != 2 || facts[1].Enemy != "Caitlyn" {
		t.Fatalf("got %+v", facts)
	}
	// Longitudes distintas: se queda con la menor en vez de entrar en pánico.
	if got := FactsFrom([]string{"a", "b"}, []string{"x"}, []string{"1", "2"}); len(got) != 1 {
		t.Errorf("esperaba 1, got %d", len(got))
	}
}

// La lectura no se puede cortar a mitad de palabra: se lee como que el
// programa se rompio. Paso en la primera llamada real.
func TestLaLecturaSeRecortaEnPalabra(t *testing.T) {
	largo := "Lo más peligroso del rival es la combinación de Malphite, Lux y Ekko, que tienen mucho control de masas y daño mágico para engancharte y cerrar peleas antes de que puedas reaccionar con Vayne en el carril de arriba, sobre todo si te quedás sin visión en el río y peleás sin tu jungla cerca."

	got, err := parseAnalysis(largo)
	if err != nil {
		t.Fatalf("parseAnalysis: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("esperaba una linea, hubo %d", len(got))
	}
	line := got[0]
	if n := len([]rune(line)); n > maxAnalysisRunes+3 { // +3 por los puntos
		t.Errorf("quedo en %d runas, el tope es %d", n, maxAnalysisRunes)
	}
	if !strings.HasSuffix(line, "...") {
		t.Errorf("un texto recortado tiene que decirlo: %q", line)
	}
	// Lo que importa: la ultima palabra tiene que estar entera.
	sinPuntos := strings.TrimSuffix(line, "...")
	if strings.HasSuffix(sinPuntos, " ") {
		t.Error("quedo un espacio colgando antes de los puntos")
	}
	for _, palabra := range strings.Fields(sinPuntos) {
		if !strings.Contains(largo, palabra) {
			t.Errorf("la palabra %q quedo cortada", palabra)
		}
	}
	t.Logf("%q", line)
}

// Cuatro lineas es el tope: si el modelo se entusiasma, se muestran las
// primeras. La cuarta es la de tu campeon; la quinta ya es un ensayo.
func TestLaLecturaNoPasaDeCuatroLineas(t *testing.T) {
	got, err := parseAnalysis("una\ndos\ntres\ncuatro\ncinco\nseis")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != maxAnalysisLines {
		t.Errorf("esperaba %d lineas, hubo %d: %q", maxAnalysisLines, len(got), got)
	}
}
