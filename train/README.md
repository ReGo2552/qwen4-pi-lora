# Stage 3–6 A100 Training & Export Runbook (`Qwen4-35B-A3B` → `basalt-qwen4-lora`)

Скрипты в `train/` рассчитаны на **1× A100 80 GB** (или H100 80 GB) и экспортируют стандартные PEFT `safetensors`, которые **сразу грузятся в `basalt-qwen4-lora`** на локальной RTX 5060 8 GB.

## 1. Подготовка окружения на A100

```bash
pip install -r train/requirements.txt
# Рекомендуется для максимальной скорости и CPU-оффлоада 38 GiB PLE-таблицы:
pip install --no-build-isolation git+https://github.com/xmattwest/autohalo.git
```

## 2. Проверка маскировки loss (0 минут A100, можно запустить на CPU)

Убедись, что системный промпт, промпт пользователя и выводы `read`/`bash` замаскированы `-100`, а градиент идёт только по ходам ассистента:

```bash
python train/train_sft.py \
  --config train/configs/sft_dense_r16.json \
  --data dataset/curated/sft_v1.jsonl \
  --mask-empty-think \
  --inspect-sample 0
```

## 3. Этап 3 — Смоук-тест (30 шагов) и проверка паритета с `basalt`

```bash
python train/train_sft.py \
  --config train/configs/sft_dense_r8.json \
  --data dataset/curated/sft_v1.jsonl \
  --output outputs/smoke_r8 \
  --smoke \
  --mask-empty-think
```

Скрипт сам прогонит `verify_basalt_compat.py`, нормализует ключи `base_model.model.model.language_model.layers.*` в `outputs/smoke_r8/basalt_ready/` и выведет рекомендуемый `--lora-vram-mib`.

Скопируй `outputs/smoke_r8/basalt_ready/` в `G:\models\Qwen4-35B-A3B-Basalt\adapters\smoke-r8` и проверь локально:
```powershell
qwen-fast -Adapter none -LoraVramMiB 16
qwen-load smoke-r8
.\bin\pi-eval.exe run -tasks tasks/eval_hard -id hard_anc_pi_0001 -upstream http://127.0.0.1:8080 -model qwen4-35b-a3b-nvfp4 -lora smoke-r8 -name parity-smoke
```

## 4. Этап 4 — Абляция SFT v1 (сравнение на `eval` + `eval_hard`)

| Конфиг | Целевые слои | Ранг | Вес BF16 (VRAM) | Команда |
|---|---|---:|---:|---|
| `sft_dense_r8.json` | QSA + DeltaNet `out_proj` + Shared `down_proj` | `r=8` | ~7.0 MiB (`--lora-vram-mib 16`) | `python train/train_sft.py --config train/configs/sft_dense_r8.json --data dataset/curated/sft_v1.jsonl --output outputs/sft_dense_r8 --mask-empty-think` |
| `sft_dense_r16.json` | QSA + DeltaNet `out_proj` + Shared `down_proj` | `r=16` | ~14.1 MiB (`--lora-vram-mib 32`) | `python train/train_sft.py --config train/configs/sft_dense_r16.json --data dataset/curated/sft_v1.jsonl --output outputs/sft_dense_r16 --mask-empty-think` |
| `sft_hybrid_r8_routed2.json` | Те же + `mlp.experts.down_proj` (слои 8–33) | `8 + 2` | ~7.0 MiB VRAM + ~130 MiB RAM | `python train/train_sft.py --config train/configs/sft_hybrid_r8_routed2.json --data dataset/curated/sft_v1.jsonl --output outputs/sft_hybrid --mask-empty-think` |

## 5. Этап 5 — On-policy DAgger (SFT v2)

```bash
python train/train_sft.py \
  --config train/configs/sft_dense_r16.json \
  --data dataset/curated/sft_v1.jsonl \
  --dagger-data dataset/curated/dagger_fixes.jsonl \
  --dagger-repeat 2 \
  --output outputs/sft_v2_dagger
```

## 6. Этап 6 — SimPO + Model Soup + проверка в `basalt`

```bash
# Reference-free SimPO поверх лучшего SFT v2 адаптера
python train/train_simpo.py \
  --config train/configs/simpo_v1.json \
  --sft-adapter outputs/sft_v2_dagger/basalt_ready \
  --data dataset/dpo/pairs.jsonl \
  --output outputs/simpo_v1

# Model Soup (линейное усреднение 2–3 лучших чекпоинтов)
python train/verify_basalt_compat.py \
  --soup outputs/simpo_v1/basalt_ready outputs/sft_v2_dagger/basalt_ready \
  --soup-weights 0.65 0.35 \
  --out outputs/final_soup
```
