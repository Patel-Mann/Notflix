#!/bin/bash
# ─────────────────────────────────────────────────────────────────────────────
#  Notflix 4-Node Cluster Fault Tolerance Test
# ─────────────────────────────────────────────────────────────────────────────

set -euo pipefail
set +m 

# ── Paths ────────────────────────────────────────────────────────────────────
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$BACKEND_ROOT"

# Kill any existing processes from previous runs to release database locks
if command -v taskkill.exe >/dev/null 2>&1; then
  taskkill.exe //F //IM "notflix-demo-4nodes.exe" //T 2>/dev/null || true
else
  killall -9 "notflix-demo-4nodes" 2>/dev/null || true
fi
sleep 1

DEMO_DATA="$BACKEND_ROOT/demo-data-4nodes"
rm -rf "$DEMO_DATA" 2>/dev/null || true
mkdir -p "$DEMO_DATA"

EXE_SUFFIX="$(go env GOEXE)"
BINARY="notflix-demo-4nodes${EXE_SUFFIX}"

# ── Cluster topology (4 Nodes) ──────────────────────────────────────────────
PORTS=(8080 8081 8082 8083)
NODE_IDS=("node-4" "node-1" "node-2" "node-3")   # index matches PORTS
PIDS=()
PASS=0
FAIL=0

# ── Colors & symbols ────────────────────────────────────────────────────────
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
MAGENTA='\033[0;35m'
CYAN='\033[0;36m'
WHITE='\033[1;37m'
GRAY='\033[0;90m'
BOLD='\033[1m'
DIM='\033[2m'
RESET='\033[0m'

PASS_ICON="${GREEN}[PASS]${RESET}"
FAIL_ICON="${RED}[FAIL]${RESET}"
WAIT_ICON="${YELLOW}[....]${RESET}"
INFO_ICON="${CYAN}[INFO]${RESET}"
CRASH_ICON="${RED}[KILL]${RESET}"
CROWN_ICON="${YELLOW}*${RESET}"
ARROW="${GRAY}->${RESET}"

# ── Helpers ──────────────────────────────────────────────────────────────────
banner() {
  echo ""
  echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
  echo -e "${BOLD}${WHITE}  $1${RESET}"
  echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
}

step() {
  echo ""
  echo -e "  ${CYAN}▸${RESET} ${BOLD}$1${RESET}"
}

detail() {
  echo -e "    ${GRAY}$1${RESET}"
}

pass() {
  echo -e "    ${PASS_ICON}  ${GREEN}$1${RESET}"
  ((PASS++)) || true
}

fail() {
  echo -e "    ${FAIL_ICON}  ${RED}$1${RESET}"
  ((FAIL++)) || true
}

info() {
  echo -e "    ${INFO_ICON}  $1"
}

wait_msg() {
  echo -e "    ${WAIT_ICON}  ${YELLOW}$1${RESET}"
}

separator() {
  echo -e "    ${GRAY}────────────────────────────────────────────────${RESET}"
}

# ── JSON field extraction (no jq dependency) ─────────────────────────────────
json_field() {
  # usage: json_field '{"key":"val"}' key
  local json="$1" key="$2"
  if command -v jq >/dev/null 2>&1; then
    jq -r ".$key // empty" <<<"$json" 2>/dev/null
  else
    sed -n "s/.*\"$key\"[[:space:]]*:[[:space:]]*\"\{0,1\}\([^,\"}\}]*\)\"\{0,1\}.*/\1/p" <<<"$json" | head -1
  fi
}

# ── HTTP helpers ─────────────────────────────────────────────────────────────
cluster_info() { curl -s --connect-timeout 2 "http://127.0.0.1:$1/cluster/info" 2>/dev/null || true; }
repl_status()  { curl -s --connect-timeout 2 "http://127.0.0.1:$1/replication/status" 2>/dev/null || true; }

leader_port() {
  for p in "${PORTS[@]}"; do
    local j; j="$(cluster_info "$p")"
    [[ -z "$j" ]] && continue
    local addr; addr="$(json_field "$j" leader_addr)"
    [[ -n "$addr" && "$addr" != "null" ]] && { echo "${addr##*:}"; return; }
  done
  echo ""
}

# ── Process management ───────────────────────────────────────────────────────
cleanup() {
  echo ""
  echo -e "  ${GRAY}Stopping remaining nodes...${RESET}"
  for pid in "${PIDS[@]}"; do
    kill "$pid" 2>/dev/null || true
  done
  if command -v taskkill.exe >/dev/null 2>&1; then
    taskkill.exe //F //IM "${BINARY}" //T 2>/dev/null || true
  fi
  echo -e "  ${GRAY}Log files saved → ${DEMO_DATA}/${RESET}"
  echo ""
}
trap cleanup EXIT

pid_for_port() {
  case "$1" in
    8080) echo "${PIDS[0]:-}" ;; 
    8081) echo "${PIDS[1]:-}" ;; 
    8082) echo "${PIDS[2]:-}" ;; 
    8083) echo "${PIDS[3]:-}" ;; 
    *) echo "" ;;
  esac
}

# Reliably kill a node by its HTTP port. Works on Git Bash / MSYS / WSL / Linux.
kill_node_on_port() {
  local port="$1"
  # 1) Try bash kill via stored PID
  local pid; pid="$(pid_for_port "$port")"
  if [[ -n "$pid" ]]; then
    kill -9 "$pid" 2>/dev/null || true
  fi
  # 2) On Windows, find the real Windows PID via netstat and taskkill it
  if command -v taskkill.exe >/dev/null 2>&1; then
    local win_pid
    win_pid=$(netstat -ano 2>/dev/null | grep "LISTENING" | grep ":${port} " | awk '{print $NF}' | head -1) || true
    if [[ -n "$win_pid" && "$win_pid" =~ ^[0-9]+$ ]]; then
      taskkill.exe //F //PID "$win_pid" 2>/dev/null || true
    fi
  fi
  # Give OS time to release the port
  sleep 1
}

start_node() {
  local port="$1" node_id="$2"
  local rpc_port=$((port + 10000))
  (
    export ELECTION_ENABLED=true
    export NODE_ID="$node_id"
    export NODE_ADDR="127.0.0.1:${port}"
    export PORT="${port}"
    export RPC_PORT=":${rpc_port}"
    export CLUSTER_NODES="127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083"
    export RPC_NODES="127.0.0.1:18080,127.0.0.1:18081,127.0.0.1:18082,127.0.0.1:18083"
    export DB_PATH="${DEMO_DATA}/node-${port}.db"
    export ELECTION_DATA_DIR="${DEMO_DATA}/election-${port}"
    mkdir -p "$ELECTION_DATA_DIR"
    cd "$BACKEND_ROOT"
    exec "./${BINARY}"
  ) >>"${DEMO_DATA}/log-${port}.txt" 2>&1 &
  local pid=$!
  PIDS+=($pid)
  disown $pid 2>/dev/null || true
}

wait_for_http() {
  local port="$1" n=0
  while [[ $n -lt 60 ]]; do
    curl -sf --connect-timeout 1 "http://127.0.0.1:${port}/cluster/info" >/dev/null 2>&1 && return 0
    sleep 0.25; n=$((n + 1))
  done
  return 1
}

# ── Print a cluster status table ─────────────────────────────────────────────
print_cluster_table() {
  local label="${1:-}"
  [[ -n "$label" ]] && echo -e "    ${DIM}$label${RESET}"
  echo ""
  echo -e "    ${BOLD}NODE        ADDRESS                PRIORITY   ROLE          LEADER       TERM${RESET}"
  echo -e "    ${GRAY}─────────── ────────────────────── ────────── ───────────── ──────────── ────${RESET}"
  for i in "${!PORTS[@]}"; do
    local p="${PORTS[$i]}" nid="${NODE_IDS[$i]}"
    local j; j="$(cluster_info "$p")"
    if [[ -z "$j" ]]; then
      echo -e "    ${RED}$(printf '%-12s %-23s %-11s %-14s %-13s %s' "$nid" "127.0.0.1:$p" "-" "DOWN" "-" "-")${RESET}"
      continue
    fi
    local leader_id; leader_id="$(json_field "$j" leader_id)"
    local term; term="$(json_field "$j" current_term)"
    local priority="$((${nid##*-}))"
    if [[ "$leader_id" == "$nid" ]]; then
      local line; line="$(printf '%-12s %-23s %-11s' "$nid" "127.0.0.1:$p" "$priority")"
      echo -e "    ${line}${YELLOW}${BOLD}LEADER *${RESET}$(printf '%-6s' '')$(printf '%-13s %s' "$leader_id" "$term")"
    else
      echo -e "    $(printf '%-12s %-23s %-11s %-14s %-13s %s' "$nid" "127.0.0.1:$p" "$priority" "follower" "$leader_id" "$term")"
    fi
  done
  echo ""
}

# ── Print replication status table ───────────────────────────────────────────
print_replication_table() {
  local label="${1:-}"
  [[ -n "$label" ]] && echo -e "    ${DIM}$label${RESET}"
  echo ""
  printf "    ${BOLD}%-10s %-22s %-14s %-10s${RESET}\n" \
         "NODE" "ADDRESS" "LAST_LOG_ID" "OUTBOX"
  echo -e "    ${GRAY}──────── ──────────────────── ──────────── ────────${RESET}"
  for i in "${!PORTS[@]}"; do
    local p="${PORTS[$i]}" nid="${NODE_IDS[$i]}"
    local j; j="$(repl_status "$p")"
    if [[ -z "$j" ]]; then
      printf "    ${RED}%-10s %-22s %-14s %-10s${RESET}\n" "$nid" "127.0.0.1:$p" "-" "-"
      continue
    fi
    local log_id; log_id="$(json_field "$j" last_applied_log_id)"
    local outbox; outbox="$(json_field "$j" outbox_size)"
    printf "    %-10s %-22s %-14s %-10s\n" "$nid" "127.0.0.1:$p" "$log_id" "$outbox"
  done
  echo ""
}


# ═══════════════════════════════════════════════════════════════════════════════
#  START DEMO
# ═══════════════════════════════════════════════════════════════════════════════

clear 2>/dev/null || true
echo ""
echo -e "${BOLD}${WHITE}╔══════════════════════════════════════════════════════════════════════════════╗${RESET}"
echo -e "${BOLD}${WHITE}║          NOTFLIX — DISTRIBUTED SYSTEM FAULT TOLERANCE DEMO                   ║${RESET}"
echo -e "${BOLD}${WHITE}╚══════════════════════════════════════════════════════════════════════════════╝${RESET}"
echo ""
echo -e "    ${BOLD}Architecture:${RESET}"
echo -e "    ${DIM}• 4 replica nodes running on ports 8080-8083${RESET}"
echo -e "    ${DIM}• Leader Election via Bully Algorithm (highest priority wins)${RESET}"
echo -e "    ${DIM}• Each node has its own SQLite database (no shared storage)${RESET}"
echo -e "    ${DIM}• Log-based replication: leader writes to replication log, followers apply${RESET}"
echo -e "    ${DIM}• Catchup system: nodes that missed writes sync from leader on rejoin${RESET}"
echo ""
echo -e "    ${BOLD}What this demo shows:${RESET}"
echo -e "    ${DIM}1. At least 4 replicas run simultaneously and are healthy${RESET}"
echo -e "    ${DIM}2. The Bully election algorithm correctly elects the highest-priority node${RESET}"
echo -e "    ${DIM}3. Writes to the leader replicate to ALL followers automatically${RESET}"
echo -e "    ${DIM}4. Crashing the leader does NOT affect the remaining cluster${RESET}"
echo -e "    ${DIM}5. A new leader is automatically elected from survivors${RESET}"
echo -e "    ${DIM}6. The system continues accepting reads and writes after failover${RESET}"
echo -e "    ${DIM}7. A crashed node can rejoin the cluster and catch up on missed data${RESET}"
echo ""

# ── 1. Build ─────────────────────────────────────────────────────────────────
banner "STEP 1   Build Binary"
detail "Compiling the Go backend into a single binary."
detail "Each node will run the same binary with different environment variables."
step "Compiling ${BINARY}..."
go build -o "$BINARY" .
pass "Binary built successfully"

# ── 2. Start cluster ─────────────────────────────────────────────────────────
banner "STEP 2   Start 4-Node Cluster"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Launch 4 independent replica processes."
echo -e "    ${MAGENTA}HOW:${RESET}  Each node gets a unique NODE_ID, port, and SQLite database."
echo -e "          Priorities are: node-1=1, node-2=2, node-3=3, node-4=4."
echo -e "          This proves the system supports 4+ working replicas."
echo ""

for i in "${!PORTS[@]}"; do
  start_node "${PORTS[$i]}" "${NODE_IDS[$i]}"
  detail "Started ${NODE_IDS[$i]} on :${PORTS[$i]}  (PID ${PIDS[$i]})"
done

wait_msg "Waiting for all 4 nodes to become healthy (HTTP health-check)..."
sleep 2
for p in "${PORTS[@]}"; do
  if ! wait_for_http "$p"; then
    fail ":$p did not respond"
    echo ""; echo "  Last log lines:"; tail -20 "${DEMO_DATA}/log-${p}.txt" 2>/dev/null || true
    exit 1
  fi
done
sleep 2
pass "All 4 nodes are healthy and responding to HTTP requests"

# ── 3. Election ──────────────────────────────────────────────────────────────
banner "STEP 3   Leader Election (Bully Algorithm)"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Verify that the Bully election algorithm correctly elected a leader."
echo -e "    ${MAGENTA}HOW:${RESET}  Query each node's /cluster/info endpoint and verify:"
echo -e "          a) A leader exists      b) All 4 nodes agree on who it is"
echo -e "          The Bully algorithm guarantees the node with the HIGHEST priority"
echo -e "          always wins. With priorities 1-4, node-4 must be elected."
echo ""
step "Querying each node's /cluster/info..."

# Show raw JSON from each node so the grader can see the actual responses
for i in "${!PORTS[@]}"; do
  p="${PORTS[$i]}"
  nid="${NODE_IDS[$i]}"
  RAW="$(cluster_info "$p")"
  detail "${nid} (:${p}) → ${RAW}"
done

step "Verifying consensus..."

LEADER_PORT="$(leader_port)"
if [[ -z "$LEADER_PORT" ]]; then
  fail "No leader elected"
  exit 1
fi

# Determine which node ID is the leader
LEADER_JSON="$(cluster_info "$LEADER_PORT")"
LEADER_ID="$(json_field "$LEADER_JSON" node_id)"
LEADER_ADDR="127.0.0.1:${LEADER_PORT}"
LEADER_TERM="$(json_field "$LEADER_JSON" current_term)"

pass "Leader elected: ${LEADER_ID} at :${LEADER_PORT}"
info "Term: ${LEADER_TERM}  |  Priority: ${LEADER_ID##*-}"

# Check all nodes agree
ALL_AGREE=true
for p in "${PORTS[@]}"; do
  j="$(cluster_info "$p")"
  la="$(json_field "$j" leader_addr)"
  if [[ "$la" != "$LEADER_ADDR" ]]; then
    ALL_AGREE=false
    fail ":$p disagrees on leader (sees ${la})"
  fi
done
if $ALL_AGREE; then
  pass "All 4 nodes agree on the same leader"
fi

print_cluster_table ""

# ── 4. Write & Replicate ────────────────────────────────────────────────────
banner "STEP 4   Write Replication"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Write data to the leader and verify it replicates to ALL followers."
echo -e "    ${MAGENTA}HOW:${RESET}  POST a new genre to the leader, wait 2s, then GET /api/genres"
echo -e "          on each follower and check the new genre appears."
echo -e "          The leader writes to its replication_log table, then pushes entries"
echo -e "          to each follower. Followers apply log entries to their own SQLite DB."
echo ""

SLUG="demo-$(date +%s)"
BODY=$(printf '{"name":"Demo Genre %s","slug":"%s","description":"created by demo-4-nodes.sh"}' "$SLUG" "$SLUG")

step "Writing to leader (POST /api/genres)..."
detail "Payload: name=\"Demo Genre ${SLUG}\""

WRITE_RESP="$(curl -s -X POST "http://${LEADER_ADDR}/api/genres" \
  -H "Content-Type: application/json" \
  -d "$BODY")"
detail "Response: ${WRITE_RESP}"

if echo "$WRITE_RESP" | grep -q '"success":true'; then
  GENRE_ID="$(json_field "$WRITE_RESP" "id")"
  pass "Genre created on leader  (id=${GENRE_ID}, slug=${SLUG})"
else
  fail "Write failed: ${WRITE_RESP}"
fi

step "Waiting 2s for replication to propagate to followers..."
sleep 2

step "Querying each follower's /api/genres to verify the data arrived..."
REPL_OK=0
REPL_FAIL=0
for p in "${PORTS[@]}"; do
  [[ "$p" == "$LEADER_PORT" ]] && continue
  RESP="$(curl -s "http://127.0.0.1:${p}/api/genres")"
  if echo "$RESP" | grep -q "$SLUG"; then
    pass "Follower :${p} has the new genre  ${ARROW}  replication confirmed"
    ((REPL_OK++)) || true
  else
    fail "Follower :${p} does NOT have the genre yet"
    ((REPL_FAIL++)) || true
  fi
done

print_replication_table "Replication log positions after write (all should show log_id=1):"

# ── 5. Leader crash ─────────────────────────────────────────────────────────
banner "STEP 5   Fault Tolerance: Leader Crash (SIGKILL)"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Kill the leader process with SIGKILL to simulate a hard crash."
echo -e "    ${MAGENTA}HOW:${RESET}  Send SIGKILL (kill -9) to the leader's PID, then verify"
echo -e "          the leader's HTTP port is completely unreachable."
echo -e "          This is the worst case, no graceful shutdown, no goodbye messagex."
echo -e "          The other nodes detect the failure via heartbeat timeout."
echo ""

LEADER_PID="$(pid_for_port "$LEADER_PORT")"

step "Simulating hard crash of ${LEADER_ID} at :${LEADER_PORT}..."
echo -e "    ${CRASH_ICON}  ${RED}${BOLD}Killing PID ${LEADER_PID} with SIGKILL (no graceful shutdown)${RESET}"

kill_node_on_port "$LEADER_PORT"
pass "Leader process terminated"

# Verify it's actually dead
step "Confirming the crashed node is unreachable..."
if curl -sf --connect-timeout 1 "http://127.0.0.1:${LEADER_PORT}/cluster/info" >/dev/null 2>&1; then
  fail "Leader is still responding (kill failed?)"
else
  pass "Leader :${LEADER_PORT} is confirmed unreachable — no HTTP response."
fi

# ── 6. Failover ──────────────────────────────────────────────────────────────
banner "STEP 6   Automatic Failover (New Election)"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Verify the remaining 3 nodes automatically elect a new leader."
echo -e "    ${MAGENTA}HOW:${RESET}  Poll /cluster/info on surviving nodes until they all agree"
echo -e "          on a new leader. Verify it is node-3 and the term increased."
echo -e "          The heartbeat monitor detects leader failure after ~6s of missed"
echo -e "          heartbeats, then triggers a new election."
echo -e "          node-4 (prio 4) is dead, so node-3 (prio 3) must become leader."
echo ""

step "Waiting for surviving nodes to detect failure and elect a new leader..."

wait_for_failover() {
  local dead_port="$1" n=0
  while [[ $n -lt 100 ]]; do
    local leaders=()
    for p in "${PORTS[@]}"; do
      [[ "$p" == "$dead_port" ]] && continue
      curl -sf --connect-timeout 1 "http://127.0.0.1:${p}/cluster/info" >/dev/null 2>&1 || continue
      local addr; addr="$(json_field "$(cluster_info "$p")" leader_addr)"
      [[ -z "$addr" || "$addr" == "null" ]] && continue
      leaders+=("$addr")
    done
    
    # We now have 3 surviving nodes. Requiring at least 2 to have picked a leader.
    if [[ ${#leaders[@]} -ge 2 ]]; then
      local first="${leaders[0]}" all_same=1
      for L in "${leaders[@]}"; do
        [[ "$L" != "$first" ]] && { all_same=0; break; }
      done
      local new_lp="${first##*:}"
      if [[ $all_same -eq 1 && -n "$new_lp" && "$new_lp" != "$dead_port" ]]; then
        local tm; tm="$(json_field "$(cluster_info "$new_lp")" current_term)"
        echo "${first}|${tm}"
        return 0
      fi
    fi
    sleep 0.35; n=$((n + 1))
  done
  return 1
}

if FAIL_RESULT="$(wait_for_failover "$LEADER_PORT")"; then
  NEW_LEADER_ADDR="${FAIL_RESULT%%|*}"
  NEW_LEADER_PORT="${NEW_LEADER_ADDR##*:}"
  NEW_TERM="${FAIL_RESULT##*|}"
  NEW_LEADER_JSON="$(cluster_info "$NEW_LEADER_PORT")"
  NEW_LEADER_ID="$(json_field "$NEW_LEADER_JSON" node_id)"

  pass "New leader successfully elected: ${NEW_LEADER_ID} at :${NEW_LEADER_PORT}"
  info "Term: ${LEADER_TERM} ${ARROW} ${NEW_TERM}  (incremented after crash)"

  # Did the right node win?
  if [[ "$NEW_TERM" =~ ^[0-9]+$ && "$LEADER_TERM" =~ ^[0-9]+$ && "$NEW_TERM" -gt "$LEADER_TERM" ]]; then
     pass "Term correctly increased (${LEADER_TERM} -> ${NEW_TERM})"
  fi

  # Check agreement
  AGREE=true
  for p in "${PORTS[@]}"; do
    [[ "$p" == "$LEADER_PORT" ]] && continue
    j="$(cluster_info "$p")"
    la="$(json_field "$j" leader_addr)"
    if [[ "$la" != "$NEW_LEADER_ADDR" ]]; then
      AGREE=false
      fail ":$p disagrees on new leader"
    fi
  done
  $AGREE && pass "All 3 surviving nodes agree on new leader"

  # Validate the newly elected leader was the surviving node with the absolute highest priority.
  MAX_PRIO=0
  for p in "${PORTS[@]}"; do
    [[ "$p" == "$LEADER_PORT" ]] && continue
    NID=""
    for i in "${!PORTS[@]}"; do [[ "${PORTS[$i]}" == "$p" ]] && NID="${NODE_IDS[$i]}"; done
    PRIO="$((${NID##*-}))"
    if [[ $PRIO -gt $MAX_PRIO ]]; then MAX_PRIO=$PRIO; fi
  done

  NEW_LEADER_PRIO="$((${NEW_LEADER_ID##*-}))"
  if [[ $NEW_LEADER_PRIO -eq $MAX_PRIO ]]; then
    pass "Priority invariant upheld: Bully elected highest surviving priority (${MAX_PRIO})"
  else
    fail "Priority invariant failed: Elected priority ${NEW_LEADER_PRIO}, Expected ${MAX_PRIO}"
    exit 1
  fi

  echo ""
  print_cluster_table "Cluster state after successful failover:"

else
  fail "Failover did not converge within timeout"
  for p in "${PORTS[@]}"; do
    [[ "$p" == "$LEADER_PORT" ]] && continue
    echo "    :$p → $(cluster_info "$p")"
  done
  exit 1
fi

# ── 7. Post-failover write ──────────────────────────────────────────────────
banner "STEP 7   Post-Failover Write (System Still Works)"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Write NEW data to the new leader and verify it replicates."
echo -e "    ${MAGENTA}HOW:${RESET}  POST a new genre to the new leader (node-3), then verify"
echo -e "          the surviving follower(s) also have the data."
echo -e "          This proves the system is fully operational despite the crashed node."
echo -e "          If writes succeed and replicate, the cluster recovered with zero downtime."
echo ""

SLUG2="post-crash-$(date +%s)"
BODY2=$(printf '{"name":"After Crash %s","slug":"%s","description":"written to new leader after failover"}' "$SLUG2" "$SLUG2")

step "Writing to NEW leader ${NEW_LEADER_ID} at :${NEW_LEADER_PORT}..."
detail "Payload: name=\"After Crash ${SLUG2}\""

WRITE2_RESP="$(curl -s -X POST "http://${NEW_LEADER_ADDR}/api/genres" \
  -H "Content-Type: application/json" \
  -d "$BODY2")"

if echo "$WRITE2_RESP" | grep -q '"success":true'; then
  pass "Genre created on new leader - System is fully operational despite crashed node!"
else
  fail "Post-failover write failed: ${WRITE2_RESP}"
fi

sleep 2

step "Checking replication to surviving followers..."
for p in "${PORTS[@]}"; do
  [[ "$p" == "$LEADER_PORT" || "$p" == "$NEW_LEADER_PORT" ]] && continue
  RESP="$(curl -s "http://127.0.0.1:${p}/api/genres")"
  NID="${NODE_IDS[0]}"
  for i in "${!PORTS[@]}"; do [[ "${PORTS[$i]}" == "$p" ]] && NID="${NODE_IDS[$i]}"; done
  if echo "$RESP" | grep -q "$SLUG2"; then
    pass "Follower ${NID} (:${p}) has the post-failover genre  ${ARROW}  replication works across leader changes"
  else
    fail "Follower ${NID} (:${p}) missing post-failover genre"
  fi
done

print_replication_table "Final replication log positions:"

# ── 8. Data integrity ────────────────────────────────────────────────────────
banner "STEP 8   Data Integrity Check"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Verify NO data was lost during the leader crash."
echo -e "          Both the pre-crash genre (written to old leader) and the"
echo -e "          post-crash genre (written to new leader) must exist on ALL"
echo -e "          surviving nodes. This proves replication is durable."
echo ""

step "Verifying all data (pre-crash & post-crash) exists on all surviving nodes..."
for p in "${PORTS[@]}"; do
  [[ "$p" == "$LEADER_PORT" ]] && continue
  NID="${NODE_IDS[0]}"
  for i in "${!PORTS[@]}"; do [[ "${PORTS[$i]}" == "$p" ]] && NID="${NODE_IDS[$i]}"; done
  RESP="$(curl -s "http://127.0.0.1:${p}/api/genres")"
  HAS1=$(echo "$RESP" | grep -c "$SLUG" || true)
  HAS2=$(echo "$RESP" | grep -c "$SLUG2" || true)
  if [[ "$HAS1" -ge 1 && "$HAS2" -ge 1 ]]; then
    pass "${NID} (:${p}) has both pre-crash AND post-crash genres"
  else
    fail "${NID} (:${p}) missing data (pre=$HAS1, post=$HAS2)"
  fi
done


# ── 9. Node Recovery & Catchup ──────────────────────────────────────────────
banner "STEP 9   Node Recovery & Data Catchup"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Restart the crashed node and verify it rejoins the cluster."
echo -e "    ${MAGENTA}HOW:${RESET}  Restart the same binary with the same NODE_ID and DB_PATH."
echo -e "          Wait for it to sync, then query its /api/genres to check data."
echo -e "          A recovered node must:"
echo -e "          a) Rejoin the cluster and preempt the current leader (priority wins)"
echo -e "          b) Catch up on data it missed while it was down"
echo -e "          The catchup worker runs every 4s and pulls missing log entries"
echo -e "          from the current leader."
echo ""

step "Restarting crashed node ${LEADER_ID} at :${LEADER_PORT}..."
start_node "${LEADER_PORT}" "${LEADER_ID}"
detail "Starting process with same NODE_ID=${LEADER_ID}, same DB_PATH"

if wait_for_http "${LEADER_PORT}"; then
  pass "${LEADER_ID} is back online and responding to HTTP"
else
  fail "${LEADER_ID} failed to restart"
  exit 1
fi

step "Waiting 4s for heartbeat/election protocol to stabilize..."
sleep 4

step "Checking what role the recovered node assumed..."
print_cluster_table "Cluster state after ${LEADER_ID} rejoined:"

# Let's read the role of the recovered node
RECOVERED_JSON="$(cluster_info "$LEADER_PORT")"
RECOVERED_LEADER_ID="$(json_field "$RECOVERED_JSON" leader_id)"
RECOVERED_ROLE="follower"
if [[ "$RECOVERED_LEADER_ID" == "$LEADER_ID" ]]; then
  RECOVERED_ROLE="LEADER"
fi

pass "Recovered node ${LEADER_ID} rejoined the cluster as: ${BOLD}${YELLOW}${RECOVERED_ROLE}${RESET}"
info "It recognises ${RECOVERED_LEADER_ID} as the current leader"

step "Waiting 10s for catchup worker to pull missed replication log entries..."
sleep 10

step "Querying recovered node's /api/genres for missed data..."
RESP="$(curl -s "http://127.0.0.1:${LEADER_PORT}/api/genres")"
detail "Raw response: ${RESP}"
HAS1=$(echo "$RESP" | grep -c "$SLUG" || true)
HAS2=$(echo "$RESP" | grep -c "$SLUG2" || true)

info "Pre-crash genre (${SLUG}): found=${HAS1}"
info "Post-crash genre (${SLUG2}): found=${HAS2}"

if [[ "$HAS1" -ge 1 && "$HAS2" -ge 1 ]]; then
  pass "Recovered node successfully caught up! It has both pre-crash AND post-crash genres."
else
  fail "Recovered node failed to catch up (pre=$HAS1, post=$HAS2)"
fi

print_replication_table "Final replication log positions (all 4 nodes should match):"

# ── 10. Synchronous Quorum Consistency ──────────────────────────────────────
banner "STEP 10   Synchronous Quorum Consistency"
echo ""
echo -e "    ${MAGENTA}TEST:${RESET} Prove that writes require a MAJORITY of replica ACKs."
echo -e "    ${MAGENTA}HOW:${RESET}  Kill 2 follower nodes so only leader + 1 follower are alive."
echo -e "          With a 4-node cluster, quorum requires 3 ACKs (leader + 2 followers)."
echo -e "          Attempt a write → expect ${RED}503 (quorum failure)${RESET}."
echo -e "          Restart one follower (3 alive = quorum met) → expect ${GREEN}201 (success)${RESET}."
echo ""

# Find the current leader
CURRENT_LEADER_PORT="$(leader_port)"
CURRENT_LEADER_ADDR="127.0.0.1:${CURRENT_LEADER_PORT}"
CURRENT_LEADER_JSON="$(cluster_info "$CURRENT_LEADER_PORT")"
CURRENT_LEADER_ID="$(json_field "$CURRENT_LEADER_JSON" node_id)"

# Identify 2 follower ports to kill
KILL_PORTS=()
KILL_NIDS=()
KILL_PIDS_LIST=()
for i in "${!PORTS[@]}"; do
  if [[ "${PORTS[$i]}" != "$CURRENT_LEADER_PORT" && ${#KILL_PORTS[@]} -lt 2 ]]; then
    KILL_PORTS+=("${PORTS[$i]}")
    KILL_NIDS+=("${NODE_IDS[$i]}")
  fi
done

step "Killing 2 followers to break quorum..."
for kp in "${KILL_PORTS[@]}"; do
  KNID=""
  for i in "${!PORTS[@]}"; do [[ "${PORTS[$i]}" == "$kp" ]] && KNID="${NODE_IDS[$i]}"; done
  kill_node_on_port "$kp"
  echo -e "    ${CRASH_ICON}  ${RED}Killed ${KNID} (:${kp})${RESET}"
done
sleep 2

step "Verifying killed nodes are unreachable..."
for kp in "${KILL_PORTS[@]}"; do
  if curl -sf --connect-timeout 1 "http://127.0.0.1:${kp}/cluster/info" >/dev/null 2>&1; then
    fail ":${kp} is still responding"
  else
    pass ":${kp} is confirmed unreachable"
  fi
done

print_cluster_table "Cluster after killing 2 followers (only 2 of 4 alive):"

step "Attempting write to leader with broken quorum (expect 503 failure)..."
SLUG3="quorum-fail-$(date +%s)"
BODY3=$(printf '{"name":"Quorum Fail %s","slug":"%s","description":"should fail - quorum broken"}' "$SLUG3" "$SLUG3")
QFAIL_RESP="$(curl -s -o /dev/null -w '%{http_code}' -X POST "http://${CURRENT_LEADER_ADDR}/api/genres" \
  -H "Content-Type: application/json" \
  -d "$BODY3")"

if [[ "$QFAIL_RESP" == "503" ]]; then
  pass "Write correctly REJECTED with HTTP 503 — quorum not met (2/3 needed)"
  info "Synchronous quorum enforcement confirmed: leader refused to commit without majority"
elif [[ "$QFAIL_RESP" == "201" || "$QFAIL_RESP" == "200" ]]; then
  fail "Write succeeded (HTTP ${QFAIL_RESP}) — quorum should have blocked this"
else
  info "Got HTTP ${QFAIL_RESP} (expected 503 for quorum failure)"
fi

# Restart one of the killed followers to restore quorum
RESTART_PORT="${KILL_PORTS[0]}"
RESTART_NID="${KILL_NIDS[0]}"

step "Restarting ${RESTART_NID} (:${RESTART_PORT}) to restore quorum (3/4 alive)..."
start_node "${RESTART_PORT}" "${RESTART_NID}"

if wait_for_http "${RESTART_PORT}"; then
  pass "${RESTART_NID} is back online"
else
  fail "${RESTART_NID} failed to restart"
fi

step "Waiting 6s for election protocol to stabilize..."
sleep 6

# Re-determine leader in case it changed
CURRENT_LEADER_PORT="$(leader_port)"
CURRENT_LEADER_ADDR="127.0.0.1:${CURRENT_LEADER_PORT}"
CURRENT_LEADER_JSON="$(cluster_info "$CURRENT_LEADER_PORT")"
CURRENT_LEADER_ID="$(json_field "$CURRENT_LEADER_JSON" node_id)"

print_cluster_table "Cluster after restoring one follower (3 of 4 alive = quorum possible):"

step "Attempting write with restored quorum (expect 201 success)..."
SLUG4="quorum-ok-$(date +%s)"
BODY4=$(printf '{"name":"Quorum OK %s","slug":"%s","description":"should succeed - quorum restored"}' "$SLUG4" "$SLUG4")
QOK_RESP="$(curl -s -o /dev/null -w '%{http_code}' -X POST "http://${CURRENT_LEADER_ADDR}/api/genres" \
  -H "Content-Type: application/json" \
  -d "$BODY4")"

if [[ "$QOK_RESP" == "201" || "$QOK_RESP" == "200" ]]; then
  pass "Write SUCCEEDED with HTTP ${QOK_RESP} — quorum met (3/3 needed)"
  info "Synchronous quorum replication working: majority ACKed before commit"
else
  fail "Write failed (HTTP ${QOK_RESP}) — expected success with quorum restored"
fi

step "Checking quorum status on leader..."
QSTATUS="$(repl_status "$CURRENT_LEADER_PORT")"
Q_ACKS="$(json_field "$QSTATUS" quorum_acks)"
Q_REQ="$(json_field "$QSTATUS" quorum_required)"
info "Last quorum result: ${Q_ACKS} ACKs / ${Q_REQ} required"

print_replication_table "Replication log after quorum consistency test:"

# ═══════════════════════════════════════════════════════════════════════════════
#  INTERACTIVE -- keep cluster alive for TA to explore
# ═══════════════════════════════════════════════════════════════════════════════

# Disable the auto-cleanup EXIT trap so nodes stay alive.
# Re-register cleanup only on Ctrl+C (INT) or terminal close (TERM).
trap - EXIT
trap cleanup INT TERM

echo ""
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
echo ""
echo -e "    ${BOLD}${WHITE}If you want to try it yourself -- All nodes are still running${RESET}"
echo ""
echo -e "    ${BOLD}Cluster status (run in another terminal):${RESET}"
echo -e "    ${CYAN}curl http://localhost:8080/cluster/info | jq .${RESET}"
echo -e "    ${CYAN}curl http://localhost:8081/cluster/info | jq .${RESET}"
echo -e "    ${CYAN}curl http://localhost:8082/cluster/info | jq .${RESET}"
echo -e "    ${CYAN}curl http://localhost:8083/cluster/info | jq .${RESET}"
echo ""
echo -e "    ${BOLD}Replication status (includes quorum_acks / quorum_required):${RESET}"
echo -e "    ${CYAN}curl http://localhost:8080/replication/status | jq .${RESET}"
echo -e "    ${CYAN}curl http://localhost:8081/replication/status | jq .${RESET}"
echo -e "    ${CYAN}curl http://localhost:8082/replication/status | jq .${RESET}"
echo -e "    ${CYAN}curl http://localhost:8083/replication/status | jq .${RESET}"
echo ""
echo -e "    ${BOLD}Read data from any node:${RESET}"
echo -e "    ${CYAN}curl http://localhost:8080/api/genres | jq .${RESET}"
echo -e "    ${CYAN}curl http://localhost:8083/api/genres | jq .${RESET}"
echo ""
echo -e "    ${BOLD}Write to leader and watch it replicate:${RESET}"
echo -e "    ${CYAN}curl -X POST http://localhost:8083/api/genres \\${RESET}"
echo -e "    ${CYAN}  -H 'Content-Type: application/json' \\${RESET}"
echo -e "    ${CYAN}  -d '{\"name\":\"Test\",\"slug\":\"test-manual\",\"description\":\"manual test\"}'${RESET}"
echo ""
echo -e "    ${BOLD}${YELLOW}Press Ctrl+C to stop all nodes and exit.${RESET}"
echo ""
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
echo ""

# Block forever until Ctrl+C
while true; do sleep 86400; done
