#!/usr/bin/env bash
set -euo pipefail

# ── config ────────────────────────────────────────────────────────────────────
BINARY="./bin/mcp"
ENV_VARS=(
  EMBEDDING_PROVIDER=ollama
  EMBEDDING_MODEL=nomic-embed-text
  OLLAMA_BASE_URL=http://localhost:11434
  DB_HOST=localhost
  DB_PORT=5432
  DB_USER=postgres
  DB_PASSWORD=postgres
  DB_NAME=brain_mcp
  DB_SSLMODE=disable
  MCP_TRANSPORT=stdio
)

# ── colors ────────────────────────────────────────────────────────────────────
RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'
CYAN='\033[0;36m'; BOLD='\033[1m'; RESET='\033[0m'

pass() { echo -e "${GREEN}✓${RESET} $*"; }
fail() { echo -e "${RED}✗${RESET} $*"; FAILED=$((FAILED+1)); }
info() { echo -e "${CYAN}→${RESET} $*"; }
section() { echo -e "\n${BOLD}${YELLOW}── $* ──${RESET}"; }

FAILED=0

# ── helpers ───────────────────────────────────────────────────────────────────

# Send JSON-RPC messages to the MCP binary and return raw stdout
mcp_call() {
  local messages="$1"
  printf '%s\n' \
    '{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"run.sh","version":"1.0"}}}' \
    "$messages" \
  | env "${ENV_VARS[@]}" "$BINARY" 2>/dev/null
}

# Extract .result.content[0].text from a jsonrpc response line with given id
extract() {
  local id="$1" lines="$2"
  echo "$lines" | python3 -c "
import sys, json
for line in sys.stdin:
    d = json.loads(line.strip())
    if d.get('id') == $id:
        r = d.get('result', {})
        if 'content' in r:
            print(r['content'][0]['text'])
        else:
            print(json.dumps(r))
        break
"
}

# ── pre-flight ────────────────────────────────────────────────────────────────
section "Pre-flight"

if [[ ! -f "$BINARY" ]]; then
  info "Binary not found, building..."
  go build -o bin/mcp ./cmd/mcp
fi
pass "binary: $BINARY"

if ! docker exec brain_mcp-ollama-1 ollama list &>/dev/null; then
  fail "Ollama container not running — run: make dev-db"
  exit 1
fi
pass "ollama container running"

if ! docker exec brain_mcp-postgres-1 pg_isready -U postgres &>/dev/null; then
  fail "Postgres container not running — run: make dev-db"
  exit 1
fi
pass "postgres container running"

# ── test: initialize ──────────────────────────────────────────────────────────
section "1. initialize"

RAW=$(mcp_call "")
SERVER=$(echo "$RAW" | python3 -c "
import sys,json
for line in sys.stdin:
    d=json.loads(line)
    if d.get('id')==0:
        r=d['result']['serverInfo']
        print(r['name']+' v'+r['version'])
")
if [[ -n "$SERVER" ]]; then
  pass "server: $SERVER"
else
  fail "initialize failed"
fi

# ── test: store_memory ────────────────────────────────────────────────────────
section "2. store_memory"

RAW=$(mcp_call \
  '{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"store_memory","arguments":{"content":"run.sh test: brain_mcp stores memories with 768-dim embeddings via Ollama nomic-embed-text running in Docker.","summary":"run.sh test memory","tags":["test","run.sh"]}}}')

STORED=$(extract 10 "$RAW")
MEM_ID=$(echo "$STORED" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d['id'])" 2>/dev/null || true)

if [[ -n "$MEM_ID" ]]; then
  SUMMARY=$(echo "$STORED" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('summary',''))" 2>/dev/null)
  pass "stored id=${MEM_ID:0:8}... summary=\"$SUMMARY\""
else
  fail "store_memory failed: $STORED"
fi

# ── test: embedding stored ────────────────────────────────────────────────────
section "3. embedding in DB"

DIMS=$(docker exec brain_mcp-postgres-1 psql -U postgres -d brain_mcp -tAc \
  "SELECT array_length(embedding::real[], 1) FROM memories WHERE id='$MEM_ID';" 2>/dev/null || true)

if [[ "$DIMS" == "768" ]]; then
  pass "embedding dims=$DIMS ✓"
else
  fail "expected 768 dims, got: '$DIMS'"
fi

# ── test: get_memory ──────────────────────────────────────────────────────────
section "4. get_memory"

RAW=$(mcp_call \
  "{\"jsonrpc\":\"2.0\",\"id\":20,\"method\":\"tools/call\",\"params\":{\"name\":\"get_memory\",\"arguments\":{\"id\":\"$MEM_ID\"}}}")

GOT=$(extract 20 "$RAW")
GOT_ID=$(echo "$GOT" | python3 -c "import sys,json; d=json.load(sys.stdin); print(d['id'])" 2>/dev/null || true)

if [[ "$GOT_ID" == "$MEM_ID" ]]; then
  pass "get_memory returned correct id"
else
  fail "get_memory mismatch: $GOT"
fi

# ── test: search_memories ─────────────────────────────────────────────────────
section "5. search_memories"

RAW=$(mcp_call \
  '{"jsonrpc":"2.0","id":30,"method":"tools/call","params":{"name":"search_memories","arguments":{"query":"ollama embedding docker","limit":3}}}')

SEARCH=$(extract 30 "$RAW")
COUNT=$(echo "$SEARCH" | python3 -c "import sys,json; d=json.load(sys.stdin); print(len(d))" 2>/dev/null || true)

if [[ "$COUNT" -gt 0 ]] 2>/dev/null; then
  pass "search returned $COUNT results"
  echo "$SEARCH" | python3 -c "
import sys,json
for r in json.load(sys.stdin):
    print(f'     dist={r[\"distance\"]:.4f}  {r[\"memory\"][\"summary\"]}')
"
else
  fail "search_memories returned no results: $SEARCH"
fi

# ── test: list_memories ───────────────────────────────────────────────────────
section "6. list_memories"

RAW=$(mcp_call \
  '{"jsonrpc":"2.0","id":40,"method":"tools/call","params":{"name":"list_memories","arguments":{"limit":5}}}')

LIST=$(extract 40 "$RAW")
TOTAL=$(echo "$LIST" | python3 -c "import sys,json; d=json.load(sys.stdin); print(len(d))" 2>/dev/null || true)

if [[ "$TOTAL" -gt 0 ]] 2>/dev/null; then
  pass "list returned $TOTAL memories"
  echo "$LIST" | python3 -c "
import sys,json
for m in json.load(sys.stdin):
    print(f'     {m[\"id\"][:8]}...  {m.get(\"summary\",\"-\")}  tags={m.get(\"tags\")}')
"
else
  fail "list_memories empty: $LIST"
fi

# ── test: delete_memory ───────────────────────────────────────────────────────
section "7. delete_memory (cleanup test record)"

RAW=$(mcp_call \
  "{\"jsonrpc\":\"2.0\",\"id\":50,\"method\":\"tools/call\",\"params\":{\"name\":\"delete_memory\",\"arguments\":{\"id\":\"$MEM_ID\"}}}")

DEL=$(extract 50 "$RAW")
if echo "$DEL" | grep -q "deleted"; then
  pass "deleted $MEM_ID"
else
  fail "delete_memory failed: $DEL"
fi

# ── result ────────────────────────────────────────────────────────────────────
echo ""
if [[ $FAILED -eq 0 ]]; then
  echo -e "${GREEN}${BOLD}All tests passed${RESET}"
else
  echo -e "${RED}${BOLD}$FAILED test(s) failed${RESET}"
  exit 1
fi
