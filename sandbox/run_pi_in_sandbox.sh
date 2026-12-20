#!/usr/bin/env bash
set -euo pipefail

# Runs clean pi 1.9.0 inside the sandbox container against an OpenAI-compatible proxy.
# Expected environment variables:
#   PI_BASE_URL       e.g. http://host.docker.internal:18080/v1
#   PI_MODEL          e.g. qwen4-35b-a3b-nvfp4
#   PI_THINKING       optional: off|minimal|low|medium|high|xhigh|max
#   PI_TOOLS          default: read,bash,edit,write
#   PI_PROMPT_FILE    path to prompt text file (or pass prompt as $1)

PI_BASE_URL="${PI_BASE_URL:?PI_BASE_URL is required}"
PI_MODEL="${PI_MODEL:-qwen4-35b-a3b-nvfp4}"
PI_TOOLS="${PI_TOOLS:-read,bash,edit,write}"
PI_AGENT_DIR="/tmp/pi-clean-agent"

mkdir -p "${PI_AGENT_DIR}"

cat > "${PI_AGENT_DIR}/settings.json" <<'EOF'
{
  "compaction": {
    "enabled": true,
    "reserveTokens": 6144,
    "keepRecentTokens": 12000
  }
}
EOF

cat > "${PI_AGENT_DIR}/models.json" <<EOF
{
  "providers": {
    "evalproxy": {
      "baseUrl": "${PI_BASE_URL}",
      "api": "openai-completions",
      "apiKey": "eval-local",
      "models": [
        {
          "id": "${PI_MODEL}",
          "name": "${PI_MODEL}",
          "reasoning": true,
          "contextWindow": 262144,
          "maxTokens": 16384,
          "compat": {
            "supportsDeveloperRole": false,
            "supportsReasoningEffort": true
          }
        }
      ]
    }
  }
}
EOF

PROMPT=""
if [[ -n "${PI_PROMPT_FILE:-}" && -f "${PI_PROMPT_FILE}" ]]; then
  PROMPT="$(cat "${PI_PROMPT_FILE}")"
elif [[ $# -gt 0 ]]; then
  PROMPT="$1"
else
  echo "ERROR: provide PI_PROMPT_FILE or prompt argument" >&2
  exit 2
fi

ARGS=(
  --agent-dir "${PI_AGENT_DIR}"
  --provider evalproxy
  --model "${PI_MODEL}"
  --tools "${PI_TOOLS}"
  --no-skills
  --no-extensions
  --no-mcp
  --no-prompt-templates
  --no-themes
  --no-context-files
  --no-approve
  --no-session
  --offline
  --mode json
  -p
)

if [[ -n "${PI_THINKING:-}" ]]; then
  ARGS+=(--thinking "${PI_THINKING}")
fi

exec pi "${ARGS[@]}" -- "${PROMPT}" < /dev/null
