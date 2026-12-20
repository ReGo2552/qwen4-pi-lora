package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"qwen4-pi-lora/harness/internal/contract"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:18080", "local address to listen on")
	upstream := flag.String("upstream", "http://127.0.0.1:8080", "upstream OpenAI-compatible server (e.g. basalt)")
	mock := flag.Bool("mock", false, "mock completion mode (captures pi_contract.json without a running LLM server)")
	outContract := flag.String("out", "contract/pi_contract.json", "output path for extracted pi_contract.json")
	captureDir := flag.String("capture-dir", "contract/captures", "directory to save raw request_sample.json and response_sample.raw")
	piVersion := flag.String("pi-version", "1.9.0", "pi version label stored in contract metadata")
	forceLora := flag.String("lora", "", "optional basalt runtime LoRA adapter name to inject into forwarded requests")
	once := flag.Bool("once", false, "exit automatically right after capturing the first /v1/chat/completions request")
	flag.Parse()

	doneCh := make(chan struct{}, 1)
	proxy, err := contract.NewRecordingProxy(contract.ProxyOptions{
		ListenAddr:   *listen,
		UpstreamURL:  *upstream,
		MockMode:     *mock,
		ForceLora:    *forceLora,
		PiVersion:    *piVersion,
		CaptureDir:   *captureDir,
		ContractPath: *outContract,
		StoreRawReq:  true,
		OnCapture: func(c *contract.PiContract, rec contract.TurnRecord) {
			log.Printf("Captured pi contract -> %s (mode=%s, model=%s, tools=%v, system_chars=%d, status=%d, lora_gen=%q)",
				*outContract, c.CaptureMode, c.Model, c.ToolNames, len(c.SystemPrompt), rec.StatusCode, rec.LoraGeneration)
			if *once {
				select {
				case doneCh <- struct{}{}:
				default:
				}
			}
		},
	})
	if err != nil {
		log.Fatalf("init proxy: %v", err)
	}

	addr, err := proxy.Start()
	if err != nil {
		log.Fatalf("start proxy: %v", err)
	}

	modeDesc := fmt.Sprintf("proxy -> %s", *upstream)
	if *mock {
		modeDesc = "mock capture (no upstream needed)"
	}
	log.Printf("contract-dump listening on http://%s (%s)", addr, modeDesc)
	log.Printf("Run clean pi against this proxy, e.g.:")
	log.Printf(`  pi --agent-dir contract/clean_pi_agent --provider basalt-proxy --model qwen4-35b-a3b-nvfp4 --tools "read,bash,edit,write" --no-skills --no-extensions --no-mcp --no-prompt-templates --no-themes --no-context-files --no-approve --no-session --offline -p "Say OK"`)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigCh:
		log.Printf("Shutting down...")
	case <-doneCh:
		time.Sleep(200 * time.Millisecond)
		log.Printf("First request captured (-once), exiting.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = proxy.Shutdown(ctx)
}
