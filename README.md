# qwen4-pi-lora

Пайплайн Этапа 1–6 для обучения PEFT LoRA-адаптера под **Qwen4-35B-A3B** (`basalt-qwen4-lora`, NVFP4 / MXFP8) для работы с **Go + чистой вёрсткой (HTML/CSS/Vanilla JS)** внутри харнесса **clean `pi` 1.9.0** (`@earendil-works/pi-coding-agent`).

## Структура репозитория

- `contract/` — эталонный `pi_contract.json` (точный system prompt + JSON-схемы тулов `read,bash,edit,write` из чистого `pi 1.9.0`) и изолированный `clean_pi_agent/`.
- `sandbox/` — единый Docker-образ (`golang:1.26-bookworm` + Node 22 + Playwright Chromium + `@earendil-works/pi-coding-agent@1.9.0`), общий Playwright-верификатор `verify_web.mjs` и скрипт запуска `run_pi_in_sandbox.sh`.
- `harness/` — Go-инструменты:
  - `harness/cmd/contract-dump` — локальный OpenAI-совместимый прокси-дампер (поддерживает и живой прокси к `basalt`, и `-mock` режим без запущенной LLM).
  - `harness/cmd/pi-eval` — валидатор задач (`validate-tasks`), валидатор траекторий (`validate-trajectories`), песочница-раннер (`run`, Docker или local) с записью всех HTTP-шагов и скрытой фазой `verify/`, агрегатор метрик (`summarize`).
- `tasks/eval/` — holdout-eval задачи (никогда не попадают в трейн; включены 3 эталонных шаблона: `go`, `web`, `fullstack`).
- `tasks/train/` — задачи для фабрики данных (Этап 2).
- `prompts/` — готовые промпты для 6 сабагентов Astra 6.3 Max.

## Быстрый старт (Этап 1)

### 1. Сборка Go-инструментов и тесты

```powershell
go test -race ./...
go build -o bin/contract-dump.exe ./harness/cmd/contract-dump
go build -o bin/pi-eval.exe ./harness/cmd/pi-eval
```

### 2. Снятие живого контракта `pi_contract.json`

Без запущенного `basalt` (быстро фиксирует точный system prompt и схемы тулов чистого `pi 1.9.0`):

```powershell
# Терминал 1
./bin/contract-dump.exe -mock -once -out contract/pi_contract.json

# Терминал 2 (в PowerShell обязательно кавычки вокруг "read,bash,edit,write")
"" | pi --agent-dir contract/clean_pi_agent --provider basalt-proxy --model qwen4-35b-a3b-nvfp4 --tools "read,bash,edit,write" --no-skills --no-extensions --no-mcp --no-prompt-templates --no-themes --no-context-files --no-approve --no-session --offline -p "Say OK"
```

С запущенным `basalt` на `127.0.0.1:8080` (дополнительно фиксирует реальный формат `reasoning_content`, `tool_calls` и заголовок `X-LoRA-Generation`):

```powershell
# Терминал 1
./bin/contract-dump.exe -upstream http://127.0.0.1:8080 -once -out contract/pi_contract.json

# Терминал 2
"" | pi --agent-dir contract/clean_pi_agent --provider basalt-proxy --model qwen4-35b-a3b-nvfp4 --tools "read,bash,edit,write" --no-skills --no-extensions --no-mcp --no-prompt-templates --no-themes --no-context-files --no-approve --no-session --offline -p "List files in current dir using bash"
```

### 3. Сборка Docker-песочницы

Запусти Docker Desktop и собери образ:

```powershell
docker build -t qwen4-pi-sandbox:latest ./sandbox
```

### 4. Валидация задач и прогон бейзлайна в `basalt`

```powershell
# Проверить схему задач и отсутствие пересечений eval/train
./bin/pi-eval.exe validate-tasks -dir tasks/eval -other tasks/train

# Убедиться, что стартовые бажные workspace проваливают verify.sh
./bin/pi-eval.exe run -tasks tasks/eval -verify-only

# Снять бейзлайн базового Qwen4-35B-A3B в basalt (127.0.0.1:8080)
./bin/pi-eval.exe run -tasks tasks/eval -upstream http://127.0.0.1:8080 -model qwen4-35b-a3b-nvfp4

# Прогнать LoRA-адаптер поверх того же basalt (без перезагрузки модели)
./bin/pi-eval.exe run -tasks tasks/eval -upstream http://127.0.0.1:8080 -model qwen4-35b-a3b-nvfp4 -lora go-web-v1
```
