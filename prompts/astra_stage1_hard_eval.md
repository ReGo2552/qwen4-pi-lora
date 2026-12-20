# Промпт для 6 сабагентов GPT‑6.2 Astra Max — Сложный holdout-срез `tasks/eval_hard/` (60 задач)

## Зачем нужен `eval_hard`

Базовый `Qwen4-35B-A3B` на первом срезе `tasks/eval/` (163 задачи) уже набрал **148/163 (90.8%)**:
- `anchor`: 20/20 (100%), `fullstack`: 35/36 (97.2%), `go`: 59/66 (`go_conc` **83.3%**), `web`: 34/41 (**82.9%**).

Для честной абляции LoRA (`dense r=8` vs `r=16` vs `hybrid +routed r=2`, SFT v1 → DAgger → SimPO) нам нужен сложный срез на **60 задач**, где базовая модель даст ~45–65%, чтобы разница между чекпоинтами была статистически различимой.

---

## Готовый промпт для оркестратора Astra (6 слотов → ветка `stage1-eval-hard`)

```text
Репозиторий: https://github.com/ReGo2552/qwen4-pi-lora (ветка main).
Нужен сложный holdout-набор на 60 задач в новую директорию `tasks/eval_hard/` (отдельная ветка `stage1-eval-hard`, `main` и `tasks/eval/` НЕ трогать!).
Цель сложности: многофайловые, нетривиальные задачи (уровень medium-hard и hard), где локальная 35B-модель в `pi` ошибается в ~35-55% случаев.

Распределение по 6 слотам GPT-6.2 Astra Max:
- Слот 1: 15 сложных Go stdlib/HTTP/protocol/parser задач -> `tasks/eval_hard/hard_go_std_0001..0015`
  (3-6 файлов, 300-800 строк: HTTP middleware + graceful shutdown, потоковые парсеры с обрывами/ошибочными кадрами, бинарные/текстовые протоколы, сложные CLI-инструменты, строгие edge cases).
- Слот 2: 15 сложных Go concurrency задач -> `tasks/eval_hard/hard_go_conc_0001..0015`
  (дедлоки, утечки горутин, отмена `context.Context`, backpressure, singleflight/coalescing, bounded pubsub, circuit breaker, priority worker pool, строго под `go test -race -timeout 15s`).
- Слот 3: 15 сложных HTML + современный CSS + Vanilla JS задач -> `tasks/eval_hard/hard_web_ui_0001..0015`
  (половина — починка/доработка сложного многомодульного UI, половина — сборка интерактивного компонента/дашборда с нуля по чёткому контракту селекторов: сортируемая/фильтруемая таблица, модалка/табы/комбобокс с клавиатурной навигацией, drag/reorder или undo/redo + localStorage, строгие геометрические проверки на 1280x800 и 390x844 без overflow).
- Слот 4: 10 сложных многофайловых Fullstack Go + HTML/CSS/Vanilla JS задач -> `tasks/eval_hard/hard_fs_app_0001..0010`
  (Go net/http + embed.FS + несколько маршрутов REST/SSE + конкурентный доступ под `-race` + валидация + живой UI с сохранением после reload + адаптив 390px/1280px).
- Слот 5: 5 сложных многофайловых задач рефакторинга для `pi` -> `tasks/eval_hard/hard_anc_pi_0001..0005`
  (4-8 файлов, 600-1400 строк: согласованные правки в нескольких модулях, требующие точечного `edit` и аккуратной проверки).
- Слот 6: независимый верификатор и сборщик ветки `stage1-eval-hard`.
  Проверяет для КАЖДОЙ из 60 задач:
  1) стартовый `workspace/` ПАДАЕТ на `verify/verify.sh`;
  2) эталонное решение (держать вне коммита!) ПРОХОДИТ `verify/verify.sh`;
  3) `go run ./harness/cmd/pi-eval validate-tasks -dir tasks/eval_hard -other tasks/eval` — 0 ошибок и 0 пересечений;
  4) 0 файлов с эталонными решениями в коммите.

Технические требования (такие же, как в `tasks/eval/`):
- 100% офлайн (`GOPROXY=off`, `GOWORK=off`, только Go stdlib, чистый HTML/CSS/Vanilla JS без npm/CDN).
- Язык промптов: ~70% русский (чистый, без CJK), ~30% английский.
- В `task.json`: `difficulty` преимущественно `"hard"` (и `"medium"`), `max_turns: 20`, `timeout_sec: 180` (для сложных fullstack/web/conc задач).
- В `verify/verify.sh`: окончания строк LF (`\n`), `set -euo pipefail`, переменные `VERIFY_DIR`, `WORKSPACE_DIR`, `VERIFY_WEB_SCRIPT`, для Go всегда `go test -race -timeout 20s -count=1 ./...`, для fullstack свободный порт в диапазоне `18700..18799` с `trap` cleanup.
- В ветку `stage1-eval-hard` обязательно запушить все 60 директорий `tasks/eval_hard/<id>/{task.json, workspace/, verify/}` целиком (исключить ТОЛЬКО эталонные решения).
```
