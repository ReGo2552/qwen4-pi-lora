# Промпт-пак для 6 сабагентов GPT‑6.2 Astra Max — Этап 2 (Фабрика SFT-датасета)

## Главный принцип (почему через `plan.json` + `pi-dataset replay`)

Чтобы в SFT-датасете было **0% выдуманных `tool`-выходов** и **100% совпадение со схемами `pi 1.9.0`** ([contract/pi_contract.json](../contract/pi_contract.json)), сабагенты НЕ пишут вручную фейковые выводы `bash`/`read`/`edit`. Вместо этого каждый сабагент создаёт в `tasks/train/<id>/`:

1. `task.json` — метаданные и промпт пользователю (строго вне `tasks/eval/`, 0% пересечений по темам и коду).
2. `workspace/` — стартовые файлы (в 75%+ случаев существующий проект на 80–900 строк с реальным багом/недостающей фичей; **обязан падать** на `verify/verify.sh`).
3. `verify/verify.sh` + скрытые тесты (`hidden_test.go`, `web_checks.mjs`, `check.mjs`).
4. `plan.json` — пошаговый план ходов ассистента (`reasoning_content`, `tool_calls` строго в формате `pi 1.9.0`, финальный краткий `content`).

Затем наш инструмент `pi-dataset replay` прогоняет каждый `plan.json` **вживую** через реальные `read`/`edit`/`write`/`bash` внутри офлайн-песочницы, проверяет, что `workspace/` ДО реплея падает, а ПОСЛЕ реплея проходит `verify/verify.sh`, и записывает честную grounded-траекторию в `dataset/raw/`.

Эталонный пример уже лежит в репозитории: `tasks/train/go_train_example_0001/`.

---

## Батч-стратегия (лучше сериями по 400–500 задач, чем один гигантский PR)

Цель Этапа 2: **4 000–5 000 верифицированных траекторий** в пропорции:
- **40% `go`** (stdlib, HTTP, CLI, парсеры, конкурентность `-race`, утечки горутин, table-driven тесты)
- **25% `web`** (чистый HTML + современный CSS Grid/Flex/vars + Vanilla JS, без CDN/фреймворков, чистый рендер `1280x800` и `390x844`)
- **20% `fullstack`** (Go `net/http` + `embed.FS` + JSON API / SSE + Vanilla JS фронт)
- **15% `anchor`** (точечный `edit` больших файлов 300–1200 строк, многофайловый дебаг, `bash`/`jq`/`git`, аккуратный code review / CLI)

**Рекомендуемый Батч 1 (пилот 400 задач на 6 слотах Astra):**

| Слот | Категория | Объём Батча 1 | Диапазон ID | Доля recovery (`plan.json`) |
|---|---|---|---|---|
| Astra #1 | `go` (stdlib/HTTP/IO) | 85 | `tr_go_std_0001..0085` | ~18% (15 задач) |
| Astra #2 | `go` (concurrency/`-race`) | 75 | `tr_go_conc_0001..0075` | ~20% (15 задач) |
| Astra #3 | `web` (HTML/CSS/Vanilla JS) | 100 | `tr_web_ui_0001..0100` | ~15% (15 задач) |
| Astra #4 | `fullstack` (Go + Web) | 80 | `tr_fs_app_0001..0080` | ~18% (14 задач) |
| Astra #5 | `anchor` (pi `edit` discipline / CLI) | 60 | `tr_anc_pi_0001..0060` | ~20% (12 задач) |
| Astra #6 | Независимый верификатор и сборщик ветки | все 400 | прогон `pi-eval validate-tasks` + `pi-dataset replay` + `pi-dataset curate` | проверяет 0% утечек с `tasks/eval/` |

*(Для Батчей 2..10 просто сдвигай номера ID: `0086..0170`, `0171..0255` и т.д., ветки `stage2-train-batch-01`, `stage2-train-batch-02`, ...)*

---

## Готовый промпт для оркестратора / сабагентов (Батч 1 — 400 задач)

Скопируй и передай оркестратору Astra:

```text
Репозиторий: https://github.com/ReGo2552/qwen4-pi-lora (ветка main).
Переходим к Этапу 2: генерация Батча 1 обучающих задач + реальных планов траекторий `plan.json` в `tasks/train/` (400 новых задач).

Распределение по 6 слотам GPT-6.2 Astra Max:
- Слот 1: 85 задач `go` (stdlib/HTTP/JSON/CSV/CLI/парсеры) -> `tasks/train/tr_go_std_0001..0085`
- Слот 2: 75 задач `go` (конкурентность, -race, context, каналы, кэши, пулы) -> `tasks/train/tr_go_conc_0001..0075`
- Слот 3: 100 задач `web` (чистый HTML + современный CSS + Vanilla JS, mobile 390px + desktop 1280px) -> `tasks/train/tr_web_ui_0001..0100`
- Слот 4: 80 задач `fullstack` (Go net/http + embed.FS + JSON API / SSE + Vanilla JS) -> `tasks/train/tr_fs_app_0001..0080`
- Слот 5: 60 задач `anchor` (точечный edit больших файлов 250-1000 строк, многофайловый дебаг, shell/jq/git) -> `tasks/train/tr_anc_pi_0001..0060`
- Слот 6: независимый верификатор и сборщик ветки `stage2-train-batch-01` (не трогать `main`, не трогать `tasks/eval/`).

Обязательно сначала изучи:
1. `contract/pi_contract.json` — точные схемы инструментов `read`, `bash`, `edit`, `write`.
   КРИТИЧНО: инструмент `edit` принимает `{"path": "...", "edits": [{"oldText": "...", "newText": "..."}]}` (массив непересекающихся замен к исходному файлу!), НЕ плоские oldText/newText!
2. `tasks/train/go_train_example_0001/` — полный эталон структуры задачи и `plan.json`.
3. `sandbox/replay_plan.mjs` — как именно исполняется `plan.json`.
4. `tasks/eval/` — СТРОГО запрещено дублировать ID, сюжеты, формулировки или стартовый код из `tasks/eval/` (проверяется автоматическим фильтром Jaccard < 0.45).

Строгие правила к каждой задаче `tasks/train/<id>/`:
1. Полный офлайн (`GOPROXY=off`, `GOWORK=off`, только Go stdlib, чистый HTML/CSS/JS без CDN/npm).
2. Языки промптов: ~70% русский, ~30% английский (естественный, чёткий язык без воды; в русских промптах — чистый русский без паразитных вставок).
3. `workspace/` — стартовый код ОБЯЗАН проваливать `verify/verify.sh`!
4. `verify/verify.sh` — окончания строк LF (`\n`), `set -euo pipefail`, переменные `VERIFY_DIR`, `WORKSPACE_DIR`, `VERIFY_WEB_SCRIPT`.
5. `plan.json` — главный обучающий сигнал для LoRA, поэтому соблюдай дисциплину агента:
   - ВСЕГДА сначала `read` (или `bash` для быстрого осмотра структуры), потом точечный **`edit`** (НЕ переписывай существующий файл целиком через `write`! `write` используй только для новых файлов).
   - После правок ВСЕГДА запускай реальную проверку через `bash` (`go vet ./... && go test -race -count=1 ./...` для Go, `node --check ...` для JS).
   - `reasoning_content` на каждом ходе должен быть коротким, плотным планом на **60–220 токенов** (до ~900 символов, строго не простыня >2000 символов!). На тривиальных ходах `read`/`bash` допускается 1 короткое предложение или пустое `reasoning_content`.
   - Финальный `content` ассистента — краткий (3–6 строк), на языке промпта пользователя, с путями файлов и итогом проверок.
   - **Recovery-траектории (~15–20% задач, отмечай `"recovery_scenario": true`)**: намеренно сделай реалистичную первую ошибку и чистое исправление за 1–2 шага — например:
     (а) `edit` с чуть неточным `oldText` -> реальная ошибка от `edit` -> `read` нужного фрагмента -> чистый `edit`;
     (б) фикс прошёл базовый тест, но `bash` `go test -race` поймал оставшуюся гонку/граничный случай -> точечный `edit` -> повторный `go test -race` зелёный!

Проверка слотом 6 перед пушем в ветку `stage2-train-batch-01`:
1. `go run ./harness/cmd/pi-eval validate-tasks -dir tasks/train -other tasks/eval` — 0 ошибок, 0 пересечений с `tasks/eval/`.
2. `go run ./harness/cmd/pi-dataset replay -tasks tasks/train -out dataset/raw/batch01.jsonl -mode local` (или в Docker, если доступен) — каждая задача проваливает старт и проходит `verify.sh` после реплея `plan.json`!
3. `go run ./harness/cmd/pi-dataset curate -in dataset/raw/batch01.jsonl -out dataset/curated/batch01_check.jsonl -eval-dir tasks/eval -contract contract/pi_contract.json` — 0 утечек из `tasks/eval/`, 0 дублей, доля recovery 15–20%.
4. В ветку `stage2-train-batch-01` коммить ТОЛЬКО `tasks/train/tr_*` (не коммить `dataset/raw/*.jsonl` и `dataset/curated/*.jsonl` — они в `.gitignore`, мы сгенерим финальный JSONL в Docker-песочнице локально!).
```
