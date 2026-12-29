#!/bin/sh
# The same work with this package, and with Google's own libraries for Go and Rust,
# against one pretend server on this computer. Five runs each, taking turns: the best and
# the middle one are kept. About a minute, after building. Needs Go, Rust, openssl and
# python3. BINX=another-binx ./run.sh builds with another compiler.
#
# Nothing reaches Google, and no credentials of this computer are read: the home folder
# is an empty one, the key is made here, and everything that isn't local goes to a proxy
# where nobody listens.
set -eu
cd "$(dirname "$0")"

binx=${BINX:-binx}
dir=$(mktemp -d)
server=
trap '[ -z "$server" ] || { kill "$server"; wait "$server" 2>/dev/null || true; }; rm -rf "$dir"' EXIT

$binx build speed.bx -o "$dir/speed" >/dev/null
$binx build --unchecked speed.bx -o "$dir/tuned" >/dev/null
(cd go && nice go build -o "$dir/go" .)
(cd server && nice go build -o "$dir/server" main.go)
(cd rust && nice cargo build -j2 --release --quiet --target-dir "${CARGO_TARGET_DIR:-$dir/target}")
rust=${CARGO_TARGET_DIR:-$dir/target}/release/gcpbench

openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$dir/key.pem" 2>/dev/null
python3 - "$dir" <<'P'
import json, sys
json.dump({
    "type": "service_account", "project_id": "montreal-shop", "private_key_id": "key-1",
    "private_key": open(f"{sys.argv[1]}/key.pem").read(),
    "client_email": "orders@montreal-shop.iam.gserviceaccount.com", "client_id": "123",
    "token_uri": "https://oauth2.googleapis.com/token", "universe_domain": "googleapis.com",
}, open(f"{sys.argv[1]}/key.json", "w"))
P

mkdir "$dir/home"
export HOME="$dir/home" BENCH_KEY="$dir/key.json"
export HTTPS_PROXY=http://127.0.0.1:9 https_proxy=http://127.0.0.1:9
export HTTP_PROXY=http://127.0.0.1:9 http_proxy=http://127.0.0.1:9 NO_GCE_CHECK=true
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
unset GOOGLE_APPLICATION_CREDENTIALS CLOUDSDK_CONFIG 2>/dev/null || true

"$dir/server" > "$dir/port" &
server=$!
while [ ! -s "$dir/port" ]; do sleep 0.1; done
BENCH_PORT=$(cat "$dir/port")
export BENCH_PORT

uptime
for turn in 1 2 3 4 5; do
  "$dir/speed" >> "$dir/all.txt"
  "$dir/tuned" | sed 's/|gcp|/|gcp (tuned)|/' >> "$dir/all.txt"
  "$rust" >> "$dir/all.txt"
  "$dir/go" >> "$dir/all.txt"
done
uptime

python3 - "$dir/all.txt" <<'P'
import statistics, sys
times, answers = {}, {}
for line in open(sys.argv[1]):
    what, who, time, answer = line.strip().split("|")
    times.setdefault((what, who), []).append(float(time))
    answers.setdefault(what, set()).add(answer)
names = ["gcp", "gcp (tuned)", "Go", "Rust"]
def show(t):
    return f"{t:,.0f}" if t >= 100 else f"{t:.1f}" if t >= 1 else f"{t:.2f}"
print("| microseconds each, best (middle) | " + " | ".join(names) + " |")
print("|---" * (len(names) + 1) + "|")
for what in dict.fromkeys(w for w, _ in times):
    cells = [f"{show(min(times[what, n]))} ({show(statistics.median(times[what, n]))})" for n in names]
    print(f"| {what} | " + " | ".join(cells) + " |")
    if len(answers[what]) > 1:
        print(f"!! {what}: not the same answers: {answers[what]}")
P
