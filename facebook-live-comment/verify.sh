#!/usr/bin/env bash
# Checks the pub/sub broadcast design against the running docker compose stack.
# Usage: docker compose up -d --build && ./verify.sh
set -uo pipefail
cd "$(dirname "$0")"

GATEWAY=${GATEWAY:-http://localhost:8090}
RT1=${RT1:-http://localhost:8091}
RT2=${RT2:-http://localhost:8092}
RUN=$(date +%s)
VIDEO="live-$RUN"
OTHER="other-$RUN"
TMP=$(mktemp -d)
PIDS=()
FAILED=0

cleanup() {
  for p in "${PIDS[@]:-}"; do [ -n "$p" ] && kill "$p" 2>/dev/null; done
  rm -rf "$TMP"
}
trap cleanup EXIT

pass() { printf '  \033[32mPASS\033[0m %s\n' "$1"; }
fail() { printf '  \033[31mFAIL\033[0m %s\n' "$1"; FAILED=1; }

# watch <name> <url>: opens an SSE stream in the background, output goes to $TMP/<name>
watch() {
  curl -sN "$2" > "$TMP/$1" &
  PIDS+=($!)
  eval "PID_$1=$!"
}

post() { # post <video> <content> -> prints comment id
  curl -s -X POST "$GATEWAY/v1/videos/$1/comments" \
    -H 'Content-Type: application/json' \
    -d "{\"authorId\":\"tester\",\"content\":\"$2\"}" | sed -E 's/.*"id":([0-9]+).*/\1/'
}

received() { grep -q "\"content\":\"$2\"" "$TMP/$1"; }

redis_channels() { docker compose exec -T redis redis-cli PUBSUB CHANNELS "comments:$1"; }

echo "1. A comment reaches viewers on every instance (video $VIDEO)"
watch a "$RT1/v1/videos/$VIDEO/comments/stream"
watch b "$RT2/v1/videos/$VIDEO/comments/stream"
sleep 1
ID1=$(post "$VIDEO" "first-$RUN")
sleep 1
received a "first-$RUN" && pass "viewer A on realtime-1 got comment $ID1" || fail "viewer A on realtime-1 did not get comment $ID1"
received b "first-$RUN" && pass "viewer B on realtime-2 got comment $ID1" || fail "viewer B on realtime-2 did not get comment $ID1"

echo "2. A comment for another video does not reach these viewers"
post "$OTHER" "other-$RUN" > /dev/null
sleep 1
received a "other-$RUN" && fail "viewer A got a comment for $OTHER" || pass "viewer A did not get it"
received b "other-$RUN" && fail "viewer B got a comment for $OTHER" || pass "viewer B did not get it"

echo "3. A viewer that reconnects with Last-Event-ID gets the comments it missed"
kill "$PID_a" 2>/dev/null; wait "$PID_a" 2>/dev/null
ID2=$(post "$VIDEO" "missed-$RUN")
sleep 1
received b "missed-$RUN" && pass "viewer B (still connected) got comment $ID2 live" || fail "viewer B did not get comment $ID2"
watch a2 "$RT1/v1/videos/$VIDEO/comments/stream?lastEventId=$ID1"
sleep 1
received a2 "missed-$RUN" && pass "viewer A got missed comment $ID2 after reconnecting" || fail "viewer A did not get missed comment $ID2"
received a2 "first-$RUN" && fail "viewer A got comment $ID1 again" || pass "viewer A did not get comment $ID1 twice"

echo "4. The gateway sends viewers of the same video to the same instance"
I1=$(curl -sN -m 1 -D - -o /dev/null "$GATEWAY/v1/videos/$VIDEO/comments/stream" | tr -d '\r' | awk -F': ' 'tolower($1)=="x-instance-id"{print $2}')
I2=$(curl -sN -m 1 -D - -o /dev/null "$GATEWAY/v1/videos/$VIDEO/comments/stream" | tr -d '\r' | awk -F': ' 'tolower($1)=="x-instance-id"{print $2}')
[ -n "$I1" ] && [ "$I1" = "$I2" ] && pass "both requests for $VIDEO went to $I1" || fail "requests went to '$I1' and '$I2'"
printf '     videos spread across instances:'
for v in a b c d e f g h; do
  printf ' %s=%s' "$v" "$(curl -sN -m 1 -D - -o /dev/null "$GATEWAY/v1/videos/$v-$RUN/comments/stream" | tr -d '\r' | awk -F': ' 'tolower($1)=="x-instance-id"{print $2}')"
done
echo

echo "5. Instances subscribe while they have viewers and unsubscribe after the last leaves"
[ "$(redis_channels "$VIDEO")" = "comments:$VIDEO" ] && pass "comments:$VIDEO is subscribed while viewers are connected" || fail "comments:$VIDEO is not subscribed"
cleanup_viewers() { for p in "${PIDS[@]}"; do kill "$p" 2>/dev/null; wait "$p" 2>/dev/null; done; PIDS=(); }
cleanup_viewers
sleep 1
[ -z "$(redis_channels "$VIDEO")" ] && pass "comments:$VIDEO is unsubscribed after all viewers left" || fail "comments:$VIDEO is still subscribed"

echo
[ "$FAILED" = 0 ] && echo "All checks passed." || { echo "Some checks failed."; exit 1; }
