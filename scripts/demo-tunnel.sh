#!/usr/bin/env bash
# Mantém API + Vite + ngrok estáveis para demo remota (PO).
# A API sobe em AUTH_MODE=jwt (nunca DevAuth). NGROK=1 impede o boot em modo dev.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIR="/tmp/didax-demo"
NGROK_BIN="${HOME}/bin/ngrok"
mkdir -p "$DIR"
export PATH="${HOME}/bin:/opt/homebrew/bin:/usr/local/bin:$PATH"

load_ngrok_token() {
  local key
  key="$(grep -E '^NGROK_API_KEY=' "$ROOT/.env" 2>/dev/null | head -1 | cut -d= -f2- | tr -d '"' | tr -d "'")"
  if [[ -n "$key" ]]; then
    "$NGROK_BIN" config add-authtoken "$key" >/dev/null 2>&1 || true
  fi
}

alive() {
  local url="$1"
  local code
  code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "$url" || true)"
  [[ "$code" == "200" ]]
}

start_api() {
  if alive "http://127.0.0.1:8080/v1/healthz"; then
    return 0
  fi
  mkdir -p "$ROOT/data"
  if [[ ! -f "$ROOT/data/jwt-ed25519.pem" ]]; then
    openssl genpkey -algorithm Ed25519 -out "$ROOT/data/jwt-ed25519.pem"
  fi
  cd "$ROOT/backend"
  # JWT curto (15 min) + tenant de sandbox (sch_a). NGROK=1 impede AUTH_MODE=dev.
  nohup env AUTH_MODE=jwt NGROK=1 \
    JWT_PRIVATE_KEY_FILE=../data/jwt-ed25519.pem \
    JWT_ISSUER="${JWT_ISSUER:-didax}" \
    JWT_AUDIENCE="${JWT_AUDIENCE:-didax-api}" \
    MONGO_URI="${MONGO_URI:-mongodb://didax:didax-dev@localhost:27017/?authSource=admin}" \
    go run ./cmd/api >"$DIR/api.log" 2>&1 &
  echo $! >"$DIR/api.pid"
  for _ in $(seq 1 40); do
    alive "http://127.0.0.1:8080/v1/healthz" && return 0
    sleep 0.5
  done
  echo "api falhou ao subir" >&2
  return 1
}

start_vite() {
  if alive "http://127.0.0.1:5173/"; then
    return 0
  fi
  cd "$ROOT/frontend"
  nohup env VITE_DEV_HOST=0.0.0.0 \
    VITE_ALLOWED_HOSTS="localhost,127.0.0.1,.ngrok-free.app,.ngrok-free.dev,.ngrok.io,.ngrok.app" \
    npm run dev -- --host 0.0.0.0 --port 5173 >"$DIR/vite.log" 2>&1 &
  echo $! >"$DIR/vite.pid"
  for _ in $(seq 1 60); do
    alive "http://127.0.0.1:5173/" && return 0
    sleep 0.5
  done
  echo "vite falhou ao subir" >&2
  return 1
}

start_ngrok() {
  if curl -s --max-time 2 "http://127.0.0.1:4040/api/tunnels" 2>/dev/null | grep -q 'public_url'; then
    return 0
  fi
  if [[ ! -x "$NGROK_BIN" ]]; then
    echo "ngrok não encontrado em $NGROK_BIN" >&2
    return 1
  fi
  load_ngrok_token
  nohup "$NGROK_BIN" http http://127.0.0.1:5173 --log=stdout --log-format=json \
    >"$DIR/ngrok.log" 2>&1 &
  echo $! >"$DIR/ngrok.pid"
  for _ in $(seq 1 30); do
    if curl -s --max-time 2 "http://127.0.0.1:4040/api/tunnels" 2>/dev/null | grep -q 'public_url'; then
      return 0
    fi
    sleep 0.5
  done
  echo "ngrok falhou ao subir" >&2
  return 1
}

public_url() {
  python3 - <<'PY'
import json,urllib.request
try:
  d=json.load(urllib.request.urlopen("http://127.0.0.1:4040/api/tunnels", timeout=2))
  for t in d.get("tunnels",[]):
    u=t.get("public_url","")
    if u.startswith("https"):
      print(u); break
except Exception:
  pass
PY
}

ensure() {
  start_api
  start_vite
  start_ngrok
  local url
  url="$(public_url)"
  echo "$(date '+%F %T') ok api/vite/ngrok url=${url:-pending}" | tee -a "$DIR/watch.log"
  [[ -n "$url" ]] && echo "$url" >"$DIR/url.txt"
}

cmd="${1:-up}"
case "$cmd" in
  up)
    ensure
    public_url
    ;;
  down)
    for f in ngrok vite api; do
      if [[ -f "$DIR/$f.pid" ]]; then
        kill "$(cat "$DIR/$f.pid")" 2>/dev/null || true
        rm -f "$DIR/$f.pid"
      fi
    done
    pkill -f "$NGROK_BIN http http://127.0.0.1:5173" 2>/dev/null || true
    echo "parado"
    ;;
  status)
    echo -n "api "; alive "http://127.0.0.1:8080/v1/healthz" && echo up || echo down
    echo -n "vite "; alive "http://127.0.0.1:5173/" && echo up || echo down
    echo -n "url "; public_url || echo down
    ;;
  watch)
    ensure
    echo "watchdog em $DIR (Ctrl+C para sair do attach; processo fica em nohup se iniciado assim)"
    while true; do
      ensure || true
      sleep 8
    done
    ;;
  *)
    echo "uso: $0 {up|down|status|watch}" >&2
    exit 1
    ;;
esac
