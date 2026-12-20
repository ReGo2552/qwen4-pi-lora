# Промпт-пак для 6 сабагентов GPT‑6.2 Astra Max — Этап 2 (Фабрика SFT-датасета)

## Главный принцип (`plan.json` без `reasoning_content` → живой `pi-dataset replay`)

Чтобы в SFT-датасете было **0% выдуманных `tool`-выходов**, **100% совпадение со схемой `pi 1.9.0`** ([contract/pi_contract.json](../contract/pi_contract.json)) и **никаких блокировок публикации на платформе Astra**:
- В `plan.json` **НЕ добавляй поле `reasoning_content`** — только `tool_calls` и финальный `content`! (Родной `<think>` для Qwen4 мы при необходимости доучим on-policy на A100 поверх этих же верифицированных офлайн-сред).
- Наш `pi-dataset replay` прогоняет каждый `plan.json` **вживую** через настоящие `read`/`edit`/`write`/`bash` в Docker (`--network=none`), проверяет, что `workspace/` ДО реплея падает, а ПОСЛЕ реплея проходит `verify/verify.sh`, и собирает честные grounded-траектории.

## Статус батчей в `tasks/train/`

- **Батч 1** (`stage2-train-batch-01`, влит в `main`): **400 задач** (`tr_go_std_0001..0085`, `tr_go_conc_0001..0075`, `tr_web_ui_0001..0100`, `tr_fs_app_0001..0080`, `tr_anc_pi_0001..0060`) — 18% recovery, 0 CJK, 0 blind writes, 253/253 `go test -timeout`.
- **Батч 2** (ниже — **акцент на `hard` многофайловые задачи** под уровень `tasks/eval_hard/`!).

---

## Готовый промпт для оркестратора Astra — Батч 2 (400 задач, ветка `stage2-train-batch-02`)

Скопируй и передай оркестратору Astra:

```text
Репозиторий: https://github.com/ReGo2552/qwen4-pi-lora (ветка main).
Запускаем Батч 2 обучающих задач + `plan.json` в `tasks/train/` (400 новых задач → отдельная ветка `stage2-train-batch-02`, НЕ трогать `main`, `tasks/eval/`, `tasks/eval_hard/` и существующие задачи Батча 1!).

ВАЖНО про формат `plan.json`:
- НЕ добавляй поле `reasoning_content` ни в один ход `plan.json` (только `tool_calls` и финальный `content`), чтобы публикация ветки прошла чисто с первой попытки.

Распределение по 6 слотам GPT-6.2 Astra Max (продолжение нумерации Батча 1!):
- Слот 1: 85 задач `go` (stdlib/HTTP/middleware/graceful shutdown/потоковые парсеры/протоколы/CLI) -> `tasks/train/tr_go_std_0086..0170`
- Слот 2: 75 задач `go` (сложная конкурентность, -race, context cancel, дедлоки, утечки горутин, backpressure, singleflight/worker pool) -> `tasks/train/tr_go_conc_0076..0150`
- Слот 3: 100 задач `web` (чистый HTML + современный CSS Grid/Flex + Vanilla JS, 1280x800 и 390x844, без CDN/npm; ~35% сборка компонента/виджета с нуля + ~65% починка/доработка многофайловых UI-модулей: таблицы, фильтры, модалки, клавиатурная навигация, undo/redo, localStorage) -> `tasks/train/tr_web_ui_0101..0200`
- Слот 4: 80 задач `fullstack` (многофайловый Go net/http + embed.FS + REST/SSE + конкурентный state под `-race` + Vanilla JS фронт + адаптив) -> `tasks/train/tr_fs_app_0081..0160`
- Слот 5: 60 задач `anchor` (многофайловый рефакторинг 4-7 файлов, 300-1000 строк, точечный `edit`, `bash`/`jq`/`git`) -> `tasks/train/tr_anc_pi_0061..0120`
- Слот 6: независимый верификатор и сборщик ветки `stage2-train-batch-02`.

Акцент Батча 2 (по результатам бейзлайна `tasks/eval_hard/`):
- Минимум **40% задач уровня `"difficulty": "hard"`** (3–7 файлов в `workspace/`, 250–800 строк, 6–10 ходов в `plan.json`, многофайловые правки), остальные 60% — `"medium"`.
- Языки промптов: ~70% чистый русский (СТРОГО 0 китайских иероглифов CJK), ~30% английский.
- СТРОГО 0% пересечений по ID, сюжетам и коду с `tasks/eval/`, `tasks/eval_hard/` и Батчем 1 (`tasks/train/tr_*`).

Строгие правила к каждой задаче и `plan.json`:
1. 100% офлайн (`GOPROXY=off`, `GOWORK=off`, только Go stdlib, чистый HTML/CSS/Vanilla JS без CDN/npm).
2. `workspace/` ОБЯЗАН падать на `verify/verify.sh` до реплея `plan.json` и ПРОХОДИТЬ после реплея.
3. Точные схемы инструментов из `contract/pi_contract.json`:
   - `edit` принимает `{"path": "...", "edits": [{"oldText": "...", "newText": "..."}]}` (массив непересекающихся замен к исходному файлу!).
4. 4 железных правила дисциплины `pi` в `plan.json`:
   - НИКАКОГО слепого `write`/`edit`: первый шаг всегда `read` или `bash` (`ls`/`rg`).
   - Точечный `edit` для существующих файлов (`write` только для новых файлов).
   - Для Go и Fullstack ВСЕГДА запускай тесты с `-timeout 10s`: `go vet ./... && go test -race -timeout 10s -count=1 ./...`. Для Web/JS — `node --check` + smoke-скрипт.
   - Финальный `content` ассистента — краткий (3–6 строк) на языке промпта, с путями файлов и итогом проверок, 0 CJK.
5. **18–20% recovery-траекторий** (`"recovery_scenario": true`): реалистичная первая ошибка (`edit` mismatch или `go test -race -timeout 10s` fail / `node` assert fail) и чистое исправление за 1–2 шага.

Проверка слотом 6 перед пушем в ветку `stage2-train-batch-02`:
1. `go run ./harness/cmd/pi-eval validate-tasks -dir tasks/train -other tasks/eval`
2. `go run ./harness/cmd/pi-eval validate-tasks -dir tasks/train -other tasks/eval_hard`
3. Живой реплей всех 400 новых задач через `pi-dataset replay` (или Pi SDK) с проверкой: старт падает, после реплея `verify.sh` проходит, 0 CJK, 0 blind_write, 15–22% recovery.
4. `go run ./harness/cmd/pi-dataset curate -in <raw.jsonl> -out <check.jsonl> -eval-dir tasks/eval,tasks/eval_hard -contract contract/pi_contract.json` — 0 утечек и 0 отбракованных.
5. В ветку `stage2-train-batch-02` коммить ТОЛЬКО 400 новых директорий Батча 2 в `tasks/train/` (без `dataset/*.jsonl`).
```

---

## Шаблон сдвига ID для следующих батчей (Батч 3..10 → 4 000+ задач)

| Батч | Ветка | `tr_go_std` | `tr_go_conc` | `tr_web_ui` | `tr_fs_app` | `tr_anc_pi` |
|---|---|---:|---:|---:|---:|---:|
| Батч 1 (готов) | `stage2-train-batch-01` | `0001..0085` | `0001..0075` | `0001..0100` | `0001..0080` | `0001..0060` |
| Батч 2 | `stage2-train-batch-02` | `0086..0170` | `0076..0150` | `0101..0200` | `0081..0160` | `0061..0120` |
| Батч 3 | `stage2-train-batch-03` | `0171..0255` | `0151..0225` | `0201..0300` | `0161..0240` | `0121..0180` |
| Батч 4 | `stage2-train-batch-04` | `0256..0340` | `0226..0300` | `0301..0400` | `0241..0320` | `0181..0240` |
| Батч 5 | `stage2-train-batch-05` | `0341..0425` | `0301..0375` | `0401..0500` | `0321..0400` | `0241..0300` |
