#!/usr/bin/env bash
# popula a API com dados de demonstração 
#rodar de novo devolve 409 (idempotência)
set -euo pipefail
API="${API_URL:-http://localhost:8080}"
n=0

send() { # send <developer> <tool> <quantity> <cost> <timestamp> [event_id]
  n=$((n + 1))
  id="${6:-$(printf '00000000-0000-4000-8000-%012d' "$n")}"
  printf '%s %s %s -> ' "$1" "$2" "$5"
  curl -sS -o /dev/null -w '%{http_code}\n' -X POST "$API/events" -H 'Content-Type: application/json' \
    -d "{\"event_id\":\"$id\",\"developer_id\":\"$1\",\"tool\":\"$2\",\"quantity\":$3,\"cost_usd\":$4,\"timestamp\":\"$5\"}"
}

echo "== eventos válidos (201) =="
send dev-123 devin   12.5  28.13 2026-10-05T14:00:00Z
send dev-123 copilot 120   4.80  2026-10-18T09:30:00Z
send dev-123 bedrock 45000 17.10 2026-11-03T11:00:00Z
send dev-123 devin   6     13.50 2026-11-21T16:45:00Z
send dev-123 devin   2     4.50  2026-12-15T10:30:00Z
send dev-123 copilot 15    0.60  2026-12-15T09:12:00Z
send dev-123 bedrock 52000 19.76 2026-12-10T08:00:00Z
send dev-123 copilot 80    3.20  2026-12-02T13:20:00Z
send dev-456 devin   9.5   21.38 2026-11-12T10:00:00Z
send dev-456 copilot 200   8.00  2026-12-01T12:00:00Z
send dev-456 bedrock 98000 37.24 2026-12-08T17:05:00Z
send dev-456 devin   3     6.75  2026-12-14T15:40:00Z
send dev-789 copilot 340   13.60 2026-10-25T10:10:00Z
send dev-789 bedrock 15000 5.70  2026-11-28T19:00:00Z
send dev-789 devin   1.5   3.38  2026-12-03T08:25:00Z
send dev-789 copilot 55    2.20  2026-12-18T11:55:00Z

echo "== eventos inválidos (400) =="
for body in \
  '{"event_id":"abc","developer_id":"","tool":"chatgpt","quantity":0,"cost_usd":-1,"timestamp":"ontem"}' \
  '{"developer_id":"dev-123","tool":"devin","quantity":"muito","cost_usd":1,"timestamp":"2030-01-01T00:00:00Z"}' \
  '{}'; do
  curl -sS -w ' [%{http_code}]\n' -X POST "$API/events" -H 'Content-Type: application/json' -d "$body"
done
