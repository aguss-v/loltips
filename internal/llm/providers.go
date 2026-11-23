package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// temperature baja a proposito: queremos que el mismo matchup se lea igual
// siempre, no creatividad. Un tip que cambia de redaccion en cada partida da
// la sensacion de que el programa adivina.
const temperature = 0.2

// maxResponseBytes acota la lectura de la respuesta. Son unas pocas lineas de
// texto; un body enorme es una señal de que del otro lado no hay lo que
// esperabamos.
const maxResponseBytes = 256 << 10

// newHTTPClient arma el cliente con timeouts propios. El contexto de quien
// llama manda igual —y es mas corto, unos segundos— pero estos evitan que una
// conexion colgada quede viva si alguien llama sin timeout.
func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: 20 * time.Second,
			MaxIdleConns:          2,
			IdleConnTimeout:       60 * time.Second,
		},
	}
}

// postJSON manda el pedido y deserializa la respuesta.
//
// Los errores NUNCA incluyen los headers, porque ahi va la API key. El cuerpo
// del error del proveedor si se incluye: es el que dice "key invalida" o "sin
// credito", que es justo lo que el usuario necesita saber.
func postJSON(ctx context.Context, httpc *http.Client, url string, headers map[string]string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("llm: no se pudo serializar el pedido: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("llm: pedido invalido: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	resp, err := httpc.Do(req)
	if err != nil {
		return fmt.Errorf("llm: no se pudo conectar: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("llm: no se pudo leer la respuesta: %w", err)
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("llm: el proveedor respondio %d: %s", resp.StatusCode, firstLine(data))
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("llm: respuesta ilegible: %w", err)
	}
	return nil
}

// firstLine resume el cuerpo de un error para mostrarlo en una linea.
//
// Compacta en vez de cortar en el primer salto: los proveedores devuelven JSON
// indentado, asi que la primera linea es "{" y el mensaje util —"invalid api
// key", "insufficient quota"— esta mas abajo. Ese mensaje es justo lo que el
// usuario necesita leer.
func firstLine(data []byte) string {
	text := strings.Join(strings.Fields(string(data)), " ")
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}

// --- Anthropic ---

// defaultAnthropicModel es el modelo mas rapido y barato de la familia, que es
// exactamente lo que corresponde: esto es una tarea de reescritura, no de
// razonamiento, y el presupuesto de tiempo son los primeros segundos de la
// seleccion de campeones.
const defaultAnthropicModel = "claude-haiku-5-5"

type anthropicRewriter struct {
	key   string
	model string
	httpc *http.Client

	// base existe para que los tests puedan apuntar a un servidor local. En
	// produccion queda vacio y se usa la direccion real.
	base string
}

func newAnthropic(key, model string) *anthropicRewriter {
	if strings.TrimSpace(model) == "" {
		model = defaultAnthropicModel
	}
	return &anthropicRewriter{key: key, model: model, httpc: newHTTPClient()}
}

func (a *anthropicRewriter) Name() string { return "anthropic/" + a.model }

func (a *anthropicRewriter) Rewrite(ctx context.Context, req Request) ([]string, error) {
	if len(req.Facts) == 0 {
		return nil, nil
	}
	system, user := buildPrompt(req)
	text, err := a.complete(ctx, system, user, maxTokensFor(len(req.Facts)))
	if err != nil {
		return nil, err
	}
	return parseLines(req, text)
}

// Analyze pide la lectura de la partida. Es la misma llamada con otro prompt:
// lo que cambia es lo que se le pide, no como se le pide.
func (a *anthropicRewriter) Analyze(ctx context.Context, req AnalysisRequest) ([]string, error) {
	system, user := buildAnalysisPrompt(req)
	text, err := a.complete(ctx, system, user, maxTokensForAnalysis)
	if err != nil {
		return nil, err
	}
	return parseAnalysis(text)
}

// complete es una llamada cruda al modelo: entra el par (sistema, usuario),
// sale el texto. Todo lo especifico de la API vive aca una sola vez.
func (a *anthropicRewriter) complete(ctx context.Context, system, user string, maxTokens int) (string, error) {

	// Sin `temperature` a proposito: la API lo rechaza con un 400
	// ("`temperature` is deprecated for this model") en los modelos actuales.
	// Verificado contra la API real, no deducido de la documentacion.
	//
	// No se pierde nada importante: la consistencia que buscabamos con una
	// temperatura baja la dan el prompt acotado y el contrato uno a uno, que
	// son los que hacen que la salida sea predecible.
	payload := struct {
		Model     string `json:"model"`
		MaxTokens int    `json:"max_tokens"`
		System    string `json:"system"`
		Thinking  struct {
			Type string `json:"type"`
		} `json:"thinking"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}{
		Model:     a.model,
		MaxTokens: maxTokens,
		System:    system,
	}

	// Razonamiento APAGADO explicitamente, y esto no es una optimizacion: con
	// el default del modelo, se come todo el max_tokens pensando y devuelve
	// CERO lineas de texto. Verificado contra la API real:
	//
	//	"content": [{"type":"thinking", ...}]
	//	"stop_reason": "max_tokens"
	//	"output_tokens_details": {"thinking_tokens": 184}   // de 184
	//
	// Con thinking en disabled, la misma llamada devuelve las dos lineas en
	// 0,95 s con 0 tokens de pensamiento. Y conceptualmente es lo correcto:
	// esto es reescritura, no razonamiento, y el presupuesto de tiempo son los
	// primeros segundos de la seleccion de campeones.
	payload.Thinking.Type = "disabled"
	payload.Messages = append(payload.Messages, struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}{Role: "user", Content: user})

	var answer struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	headers := map[string]string{
		"x-api-key":         a.key,
		"anthropic-version": "2023-06-01",
	}
	if err := postJSON(ctx, a.httpc, a.baseURL()+"/v1/messages", headers, payload, &answer); err != nil {
		return "", err
	}

	var text strings.Builder
	for _, block := range answer.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	return text.String(), nil
}

// baseURL es un campo para que los tests puedan apuntar a un servidor local.
func (a *anthropicRewriter) baseURL() string {
	if a.base != "" {
		return a.base
	}
	return "https://api.anthropic.com"
}

// --- OpenAI y compatibles (incluido el modelo local) ---

// openAIRewriter habla el protocolo de /v1/chat/completions, que es el que
// exponen OpenAI, Ollama y LM Studio. Por eso el modelo local y OpenAI
// comparten implementacion y solo cambian la direccion y la autenticacion.
type openAIRewriter struct {
	name  string
	base  string
	key   string // vacio en el modelo local: no hay nada que autenticar
	model string
	httpc *http.Client

	mu         sync.Mutex
	discovered string // modelo resuelto; se cachea solo si salio bien
}

func newOpenAICompatible(name, base, key, model string) *openAIRewriter {
	return &openAIRewriter{
		name:  name,
		base:  strings.TrimRight(base, "/"),
		key:   key,
		model: strings.TrimSpace(model),
		httpc: newHTTPClient(),
	}
}

// Name no resuelve el modelo a proposito: averiguarlo es un request HTTP, y
// esto se llama al arrancar para escribir una linea de diagnostico. Un nombre
// incompleto es mejor que un arranque colgado esperando a un servidor local que
// capaz no esta prendido.
func (o *openAIRewriter) Name() string {
	if o.model != "" {
		return o.name + "/" + o.model
	}
	return o.name
}

func (o *openAIRewriter) headers() map[string]string {
	if o.key == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + o.key}
}

// resolveModel decide que modelo usar.
//
// Si el usuario eligio uno, ese. Si no —que es lo normal con un servidor local,
// donde el nombre depende de lo que haya descargado— se le pregunta al servidor
// por su lista.
//
// Devuelve el error de verdad en lugar de un string vacio. La primera version
// se tragaba el fallo HTTP y entonces una API key vencida se reportaba como
// "elegí un modelo", que manda al usuario a arreglar lo que no estaba roto.
func (o *openAIRewriter) resolveModel(ctx context.Context) (string, error) {
	if o.model != "" {
		return o.model, nil
	}

	o.mu.Lock()
	cached := o.discovered
	o.mu.Unlock()
	if cached != "" {
		return cached, nil
	}

	ids, err := o.listModels(ctx)
	if err != nil {
		return "", err
	}

	picked := pickModel(ids)
	if picked == "" {
		return "", fmt.Errorf("llm: %s no ofrece ningun modelo de chat usable (%d en la lista): elegí uno en la configuración",
			o.name, len(ids))
	}

	o.mu.Lock()
	o.discovered = picked
	o.mu.Unlock()
	return picked, nil
}

func (o *openAIRewriter) listModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.base+"/v1/models", nil)
	if err != nil {
		return nil, fmt.Errorf("llm: pedido invalido: %w", err)
	}
	for name, value := range o.headers() {
		req.Header.Set(name, value)
	}

	resp, err := o.httpc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm: no se pudo conectar con %s: %w", o.base, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("llm: no se pudo leer la lista de modelos: %w", err)
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("llm: %s respondio %d al pedir la lista de modelos: %s",
			o.name, resp.StatusCode, firstLine(data))
	}

	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("llm: lista de modelos ilegible: %w", err)
	}

	ids := make([]string, 0, len(list.Data))
	for _, model := range list.Data {
		ids = append(ids, model.ID)
	}
	return ids, nil
}

// noChat son fragmentos que delatan modelos que no pueden contestar un chat.
//
// Hace falta porque un servidor local tiene dos o tres modelos y cualquiera
// sirve, pero OpenAI devuelve cientos, incluidos los de embeddings, audio e
// imagenes. Elegir "el primero de la lista" ahi es elegir cualquier cosa.
var noChat = []string{
	"embedding", "whisper", "tts", "audio", "realtime", "transcribe",
	"image", "dall-e", "moderation", "rerank", "babbage", "davinci",
}

// prefer son fragmentos que delatan un modelo chico y rapido, que es
// exactamente lo que esta tarea necesita: reescribir, no razonar.
var prefer = []string{"nano", "mini", "haiku", "flash", "small", "1b", "3b", "7b", "8b"}

func pickModel(ids []string) string {
	var candidates []string
	for _, id := range ids {
		if usableForChat(id) {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return ""
	}

	// Orden estable para que la eleccion no cambie entre arranques.
	sort.Strings(candidates)
	for _, hint := range prefer {
		for _, id := range candidates {
			if strings.Contains(strings.ToLower(id), hint) {
				return id
			}
		}
	}
	return candidates[0]
}

func usableForChat(id string) bool {
	lower := strings.ToLower(id)
	for _, bad := range noChat {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return true
}

func (o *openAIRewriter) Rewrite(ctx context.Context, req Request) ([]string, error) {
	if len(req.Facts) == 0 {
		return nil, nil
	}
	system, user := buildPrompt(req)
	text, err := o.complete(ctx, system, user, maxTokensFor(len(req.Facts)))
	if err != nil {
		return nil, err
	}
	return parseLines(req, text)
}

// Analyze pide la lectura de la partida: misma llamada, otro prompt.
func (o *openAIRewriter) Analyze(ctx context.Context, req AnalysisRequest) ([]string, error) {
	system, user := buildAnalysisPrompt(req)
	text, err := o.complete(ctx, system, user, maxTokensForAnalysis)
	if err != nil {
		return nil, err
	}
	return parseAnalysis(text)
}

func (o *openAIRewriter) complete(ctx context.Context, system, user string, maxTokens int) (string, error) {
	model, err := o.resolveModel(ctx)
	if err != nil {
		return "", err
	}

	type message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	payload := struct {
		Model       string    `json:"model"`
		Messages    []message `json:"messages"`
		Temperature float64   `json:"temperature"`
		MaxTokens   int       `json:"max_tokens"`
		Stream      bool      `json:"stream"`
	}{
		Model: model,
		Messages: []message{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
		Stream:      false,
	}

	var answer struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := postJSON(ctx, o.httpc, o.base+"/v1/chat/completions", o.headers(), payload, &answer); err != nil {
		return "", err
	}
	if len(answer.Choices) == 0 {
		return "", fmt.Errorf("llm: %s no devolvio ninguna respuesta", o.name)
	}
	return answer.Choices[0].Message.Content, nil
}
