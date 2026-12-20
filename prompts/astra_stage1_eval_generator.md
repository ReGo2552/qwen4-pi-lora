# Промпт для сабагентов Astra 6.3 Max — генерация задач (Этап 1: holdout-eval / Этап 2: train)

Скопируй этот промпт и передай его сабагентам Astra 6.3 Max, указав каждому свой диапазон ID и категорию (чтобы 6 сабагентов не пересекались по ID и тематике).

## Рекомендуемое распределение 6 сабагентов для holdout-eval (180 задач)

| Сабагент | Категория | Количество | Префикс ID | Фокус |
|---|---|---|---|---|
| Astra #1 | `go` | 35 | `go_std_0001..0035` | `net/http`, `encoding/json`, CLI, парсеры, `io`, table-driven тесты |
| Astra #2 | `go` | 30 | `go_conc_0001..0030` | `context`, каналы, data race (`-race`), утечки горутин, worker pools, кэши |
| Astra #3 | `web` | 40 | `web_ui_0001..0040` | чистый HTML + современный CSS (Grid/Flex, CSS vars, 390px/1280px) + Vanilla JS (формы, таблицы, фильтры, `localStorage`, модалки) |
| Astra #4 | `fullstack` | 35 | `fs_app_0001..0035` | Go `net/http` + `embed.FS` + JSON API / SSE + Vanilla JS фронт в одном проекте |
| Astra #5 | `anchor` | 20 | `anc_pi_0001..0020` | стресс-тесты дисциплины `pi`: точечный `edit` больших файлов (300–1200 строк), многофайловый дебаг, shell/jq/git задачи |
| Astra #6 | верификация | — | — | проверяет, что каждая задача валидна (`pi-eval validate-tasks`), **падает** на стартовом `workspace/` (`-verify-only`), и **проходит** на эталонном решении |

---

## Шаблон промпта для сабагента-генератора

```text
Ты генерируешь задачи для бенчмарка локального coding-агента `pi` (инструменты: read, bash, edit, write).
Все задачи должны работать полностью ОФЛАЙН (без доступа в интернет, GOPROXY=off, только Go stdlib и чистый HTML/CSS/Vanilla JS без npm-зависимостей и CDN).

Твоя квота:
- Раздел: tasks/eval/ (НИКОГДА не копировать шаблонные тривиальные задачи)
- Категория: <go | web | fullstack | anchor>
- Диапазон ID: <например go_conc_0001 .. go_conc_0030>
- Язык промптов: ~70% русский, ~30% английский (как в реальной работе).

Для КАЖДОЙ задачи создай директорию `tasks/eval/<id>/` со строго следующей структурой:
1. `task.json`:
   {
     "id": "<id>",
     "category": "go | web | fullstack | anchor",
     "tags": ["..."],
     "difficulty": "easy | medium | hard",
     "language": "ru | en",
     "max_turns": 15,
     "timeout_sec": 120,
     "prompt": "Чёткое ТЗ. Обязательно перечисли публичные имена функций / эндпоинтов / CSS-селекторов, которые проверяет скрытый верификатор."
   }
2. `workspace/` — стартовые файлы репозитория:
   - В 70%+ задач это существующий проект (100–800 строк) с реальными багами, гонками данных, сломанной мобильной вёрсткой или недостающей фичей (чтобы учить точечный `edit`, а не только `write` с нуля).
   - Стартовый `workspace/` ОБЯЗАТЕЛЬНО должен проваливать `verify/verify.sh`!
   - Для Go: всегда включай `go.mod` (`go 1.24`, без внешних зависимостей).
3. `verify/verify.sh` (LF-окончания строк, `set -euo pipefail`):
   - Используй переменные:
     VERIFY_DIR="${VERIFY_DIR:-/verify}"
     WORKSPACE_DIR="${WORKSPACE_DIR:-/workspace}"
     VERIFY_WEB="${VERIFY_WEB_SCRIPT:-/opt/sandbox/verify_web.mjs}"
   - Для Go: копируй скрытые тесты `${VERIFY_DIR}/hidden_test.go` во временный файл внутри `${WORKSPACE_DIR}` с `trap 'rm -f ...' EXIT`, запускай `go vet ./...` и `go test -race -count=1 ./...`.
   - Для Web: проверяй `node --check <js>` и запускай `node "${VERIFY_WEB}" --file "${WORKSPACE_DIR}/index.html" --spec "${VERIFY_DIR}/web_checks.mjs" --viewports "1280x800,390x844" --check-overflow`.
   - Для Fullstack: `node --check`, `go vet ./...`, `go test -race ./...`, сборка и запуск бинарника на свободном локальном порту `127.0.0.1:187xx` с `trap` для гарантированного `kill`, затем `node "${VERIFY_WEB}" --url "http://127.0.0.1:187xx/" --spec "${VERIFY_DIR}/web_checks.mjs" --check-overflow`.

Опирайся на эталонные примеры в `tasks/eval/go_rate_limiter_0001`, `tasks/eval/web_kanban_0001` и `tasks/eval/fullstack_notes_0001`, а также на реальный контракт `contract/pi_contract.json` (точные имена и схемы тулов `pi`).

Правила работы с репозиторием (чтобы 6 сабагентов не конфликтовали при пуше/PR):
- Изменяй и добавляй файлы ТОЛЬКО внутри своих директорий `tasks/eval/<id>/` из выданной квоты.
- НЕ редактируй общие файлы (`README.md`, `go.mod`, `harness/`, `sandbox/`, чужие задачи).
- В `verify/verify.sh` обязательно используй переводы строк LF (`\n`), не CRLF.
- После генерации проверь валидность командой:
  `go run ./harness/cmd/pi-eval validate-tasks -dir tasks/eval -other tasks/train`
- Убедись (если в среде есть `go` и `node`), что стартовый `workspace/` проваливает проверку, а твоё мысленное/пробное эталонное решение её проходит (в репо коммить только стартовый бажный `workspace/`, без решения!).
- Сделай коммит с понятным сообщением (например `feat(eval): add go_conc_0001..0030`) и запушь/создай PR.
```
