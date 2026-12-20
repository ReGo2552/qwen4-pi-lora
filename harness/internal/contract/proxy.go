package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// TurnRecord captures one /v1/chat/completions round-trip through the recording proxy.
type TurnRecord struct {
	Index          int             `json:"index"`
	Timestamp      time.Time       `json:"timestamp"`
	DurationMs     int64           `json:"duration_ms"`
	Endpoint       string          `json:"endpoint"`
	StatusCode     int             `json:"status_code"`
	ContentType    string          `json:"content_type"`
	LoraRequested  string          `json:"lora_requested,omitempty"`
	LoraGeneration string          `json:"x_lora_generation,omitempty"`
	RequestRaw     json.RawMessage `json:"request_raw,omitempty"`
	Assistant      *AssistantTurn  `json:"assistant,omitempty"`
	Error          string          `json:"error,omitempty"`
}

// ProxyOptions configures the local OpenAI-compatible recording proxy.
type ProxyOptions struct {
	ListenAddr   string // e.g. "127.0.0.1:18080" or "127.0.0.1:0"
	UpstreamURL  string // e.g. "http://127.0.0.1:8080" (ignored if MockMode is true)
	MockMode     bool   // return a minimal synthetic completion so pi exits cleanly
	MockReply    string // text returned in MockMode (defaults to "CONTRACT_CAPTURED_OK")
	ForceLora    string // if non-empty, injects/overrides "lora" in forwarded request JSON
	PiVersion    string
	CaptureDir   string // if non-empty, writes request_sample.json, response_sample.txt, pi_contract.json
	ContractPath string // optional explicit path for pi_contract.json
	StoreRawReq  bool   // retain full raw request JSON in TurnRecord
	OnCapture    func(c *PiContract, rec TurnRecord)
}

// RecordingProxy intercepts OpenAI-compatible requests from pi and records every turn.
type RecordingProxy struct {
	opts     ProxyOptions
	client   *http.Client
	server   *http.Server
	listener net.Listener

	mu           sync.Mutex
	turns        []TurnRecord
	firstReqRaw  []byte
	firstRespRaw []byte
	contract     *PiContract
}

func NewRecordingProxy(opts ProxyOptions) (*RecordingProxy, error) {
	if !opts.MockMode && strings.TrimSpace(opts.UpstreamURL) == "" {
		return nil, fmt.Errorf("UpstreamURL is required when MockMode is false")
	}
	if opts.MockReply == "" {
		opts.MockReply = "CONTRACT_CAPTURED_OK"
	}
	if opts.ListenAddr == "" {
		opts.ListenAddr = "127.0.0.1:0"
	}

	return &RecordingProxy{
		opts: opts,
		client: &http.Client{
			Timeout: 0, // streaming responses may take minutes
		},
	}, nil
}

// Start begins listening and returns the bound address (host:port).
func (p *RecordingProxy) Start() (string, error) {
	ln, err := net.Listen("tcp", p.opts.ListenAddr)
	if err != nil {
		return "", err
	}
	p.listener = ln
	p.server = &http.Server{Handler: p}
	go func() {
		_ = p.server.Serve(ln)
	}()
	return ln.Addr().String(), nil
}

// Addr returns the listening address once started.
func (p *RecordingProxy) Addr() string {
	if p.listener == nil {
		return ""
	}
	return p.listener.Addr().String()
}

// Shutdown stops the proxy cleanly.
func (p *RecordingProxy) Shutdown(ctx context.Context) error {
	if p.server == nil {
		return nil
	}
	return p.server.Shutdown(ctx)
}

// Turns returns a copy of all recorded chat completion turns.
func (p *RecordingProxy) Turns() []TurnRecord {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]TurnRecord, len(p.turns))
	copy(out, p.turns)
	return out
}

// Contract returns the extracted PiContract from the first recorded completion request.
func (p *RecordingProxy) Contract() *PiContract {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.contract
}

func (p *RecordingProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/chat/completions") {
		p.handleChatCompletions(w, r)
		return
	}
	if p.opts.MockMode {
		p.handleMockOther(w, r)
		return
	}
	p.forwardRaw(w, r)
}

func (p *RecordingProxy) handleMockOther(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/models") {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"qwen4-35b-a3b-nvfp4","object":"model"}]}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{}`))
}

func (p *RecordingProxy) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read request body failed", http.StatusBadRequest)
		return
	}
	_ = r.Body.Close()

	forwardBody := reqBody
	loraRequested := ""
	if p.opts.ForceLora != "" {
		var obj map[string]any
		if json.Unmarshal(reqBody, &obj) == nil {
			obj["lora"] = p.opts.ForceLora
			if b, err := json.Marshal(obj); err == nil {
				forwardBody = b
			}
		}
		loraRequested = p.opts.ForceLora
	} else {
		var peek struct {
			Lora string `json:"lora"`
		}
		if json.Unmarshal(reqBody, &peek) == nil {
			loraRequested = peek.Lora
		}
	}

	var statusCode int
	var respContentType string
	var loraGen string
	var respBuf bytes.Buffer
	var reqErr string

	if p.opts.MockMode {
		statusCode, respContentType = p.writeMockCompletion(w, forwardBody, &respBuf)
	} else {
		statusCode, respContentType, loraGen, reqErr = p.forwardCompletion(w, r, forwardBody, &respBuf)
	}

	assistant, _ := ParseResponse(respContentType, respBuf.Bytes())

	p.mu.Lock()
	idx := len(p.turns)
	rec := TurnRecord{
		Index:          idx,
		Timestamp:      start.UTC(),
		DurationMs:     time.Since(start).Milliseconds(),
		Endpoint:       r.URL.Path,
		StatusCode:     statusCode,
		ContentType:    respContentType,
		LoraRequested:  loraRequested,
		LoraGeneration: loraGen,
		Assistant:      assistant,
		Error:          reqErr,
	}
	if p.opts.StoreRawReq {
		rec.RequestRaw = append(json.RawMessage(nil), forwardBody...)
	}
	p.turns = append(p.turns, rec)

	var capturedContract *PiContract
	if p.contract == nil {
		mode := "proxy"
		if p.opts.MockMode {
			mode = "mock"
		}
		if c, err := ExtractContract(forwardBody, r.URL.Path, mode, p.opts.PiVersion, runtime.GOOS+"/"+runtime.GOARCH); err == nil {
			c.ResponseShape = &ResponseShape{
				StatusCode:     statusCode,
				ContentType:    respContentType,
				LoraGeneration: loraGen,
			}
			if assistant != nil {
				c.ResponseShape.ReasoningField = assistant.ReasoningField
				c.ResponseShape.HasToolCalls = len(assistant.ToolCalls) > 0
				c.ResponseShape.SawUsageInChunk = assistant.Usage != nil
				if assistant.FinishReason != "" {
					c.ResponseShape.FinishReasons = []string{assistant.FinishReason}
				}
			}
			p.contract = c
			p.firstReqRaw = append([]byte(nil), forwardBody...)
			p.firstRespRaw = append([]byte(nil), respBuf.Bytes()...)
			capturedContract = c
		}
	}
	p.mu.Unlock()

	if capturedContract != nil {
		_ = p.persistCapture(capturedContract, forwardBody, respBuf.Bytes())
		if p.opts.OnCapture != nil {
			p.opts.OnCapture(capturedContract, rec)
		}
	}
}

func (p *RecordingProxy) writeMockCompletion(w http.ResponseWriter, reqBody []byte, record *bytes.Buffer) (int, string) {
	var parsed ChatCompletionRequest
	_ = json.Unmarshal(reqBody, &parsed)
	model := parsed.Model
	if model == "" {
		model = "qwen4-35b-a3b-nvfp4"
	}

	if parsed.Stream {
		ct := "text/event-stream"
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)

		chunk1, _ := json.Marshal(map[string]any{
			"id":      "chatcmpl-mock-1",
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   model,
			"choices": []map[string]any{
				{
					"index":         0,
					"delta":         map[string]any{"role": "assistant", "content": p.opts.MockReply},
					"finish_reason": nil,
				},
			},
		})
		chunk2, _ := json.Marshal(map[string]any{
			"id":      "chatcmpl-mock-1",
			"object":  "chat.completion.chunk",
			"created": time.Now().Unix(),
			"model":   model,
			"choices": []map[string]any{
				{
					"index":         0,
					"delta":         map[string]any{},
					"finish_reason": "stop",
				},
			},
			"usage": map[string]any{
				"prompt_tokens":     128,
				"completion_tokens": 4,
				"total_tokens":      132,
			},
		})

		mw := io.MultiWriter(w, record)
		_, _ = fmt.Fprintf(mw, "data: %s\n\ndata: %s\n\ndata: [DONE]\n\n", chunk1, chunk2)
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		return http.StatusOK, ct
	}

	ct := "application/json"
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	payload, _ := json.Marshal(map[string]any{
		"id":      "chatcmpl-mock-1",
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   model,
		"choices": []map[string]any{
			{
				"index": 0,
				"message": map[string]any{
					"role":    "assistant",
					"content": p.opts.MockReply,
				},
				"finish_reason": "stop",
			},
		},
		"usage": map[string]any{
			"prompt_tokens":     128,
			"completion_tokens": 4,
			"total_tokens":      132,
		},
	})
	mw := io.MultiWriter(w, record)
	_, _ = mw.Write(payload)
	return http.StatusOK, ct
}

func (p *RecordingProxy) forwardCompletion(w http.ResponseWriter, r *http.Request, body []byte, record *bytes.Buffer) (int, string, string, string) {
	targetURL, err := joinURL(p.opts.UpstreamURL, r.URL.RequestURI())
	if err != nil {
		http.Error(w, "invalid upstream url", http.StatusBadGateway)
		return http.StatusBadGateway, "text/plain", "", err.Error()
	}

	upReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "build upstream request failed", http.StatusBadGateway)
		return http.StatusBadGateway, "text/plain", "", err.Error()
	}
	copyHeaders(upReq.Header, r.Header)
	upReq.Header.Set("Content-Type", "application/json")
	upReq.ContentLength = int64(len(body))

	resp, err := p.client.Do(upReq)
	if err != nil {
		http.Error(w, "upstream error: "+err.Error(), http.StatusBadGateway)
		return http.StatusBadGateway, "text/plain", "", err.Error()
	}
	defer resp.Body.Close()

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)

	flusher, canFlush := w.(http.Flusher)
	buf := make([]byte, 8192)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			_, _ = record.Write(chunk)
			_, _ = w.Write(chunk)
			if canFlush {
				flusher.Flush()
			}
		}
		if readErr != nil {
			if readErr != io.EOF {
				return resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("X-LoRA-Generation"), readErr.Error()
			}
			break
		}
	}

	return resp.StatusCode, resp.Header.Get("Content-Type"), resp.Header.Get("X-LoRA-Generation"), ""
}

func (p *RecordingProxy) forwardRaw(w http.ResponseWriter, r *http.Request) {
	targetURL, err := joinURL(p.opts.UpstreamURL, r.URL.RequestURI())
	if err != nil {
		http.Error(w, "invalid upstream url", http.StatusBadGateway)
		return
	}
	upReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, "upstream request error", http.StatusBadGateway)
		return
	}
	copyHeaders(upReq.Header, r.Header)
	resp, err := p.client.Do(upReq)
	if err != nil {
		http.Error(w, "upstream error: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func (p *RecordingProxy) persistCapture(c *PiContract, reqRaw, respRaw []byte) error {
	if p.opts.CaptureDir != "" {
		if err := os.MkdirAll(p.opts.CaptureDir, 0o755); err != nil {
			return err
		}
		var prettyReq bytes.Buffer
		if json.Indent(&prettyReq, reqRaw, "", "  ") == nil {
			_ = os.WriteFile(filepath.Join(p.opts.CaptureDir, "request_sample.json"), append(prettyReq.Bytes(), '\n'), 0o644)
		} else {
			_ = os.WriteFile(filepath.Join(p.opts.CaptureDir, "request_sample.json"), reqRaw, 0o644)
		}
		_ = os.WriteFile(filepath.Join(p.opts.CaptureDir, "response_sample.raw"), respRaw, 0o644)
	}
	if p.opts.ContractPath != "" {
		return SaveContract(p.opts.ContractPath, c)
	}
	if p.opts.CaptureDir != "" {
		return SaveContract(filepath.Join(p.opts.CaptureDir, "pi_contract.json"), c)
	}
	return nil
}

func joinURL(base, reqURI string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	rel, err := url.Parse(reqURI)
	if err != nil {
		return "", err
	}
	// If base already ends with /v1 and reqURI starts with /v1/, avoid /v1/v1/
	basePath := strings.TrimRight(u.Path, "/")
	relPath := rel.Path
	if strings.HasSuffix(basePath, "/v1") && strings.HasPrefix(relPath, "/v1/") {
		relPath = strings.TrimPrefix(relPath, "/v1")
	}
	u.Path = basePath + relPath
	u.RawQuery = rel.RawQuery
	return u.String(), nil
}

func copyHeaders(dst, src http.Header) {
	for k, vals := range src {
		if strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Host") {
			continue
		}
		for _, v := range vals {
			dst.Add(k, v)
		}
	}
}
