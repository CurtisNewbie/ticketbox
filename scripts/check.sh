#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

run_frontend_tests() {
	frontend_log=$(mktemp)
	trap 'rm -f "$frontend_log"' 0 1 2 15
	frontend_status=0
	node --test scripts/frontend-test.js >"$frontend_log" 2>&1 || frontend_status=$?
	if [ "$frontend_status" -ne 0 ]; then
		cat "$frontend_log" >&2
	fi
	rm -f "$frontend_log"
	trap - 0 1 2 15
	return "$frontend_status"
}

go build ./...
go test ./...
bash scripts/build-app-test.sh
bash scripts/install-test.sh
bash scripts/rename-dtc-to-ticketbox-test.sh

misoapi_bin=$(command -v misoapi || true)
if [ -z "$misoapi_bin" ]; then
	gopath=$(go env GOPATH 2>/dev/null || true)
	if [ -n "$gopath" ] && [ -x "$gopath/bin/misoapi" ]; then
		misoapi_bin="$gopath/bin/misoapi"
	fi
fi
if [ -n "$misoapi_bin" ]; then
	before=$(shasum internal/web/misoapi_generated.go doc/api.md)
	"$misoapi_bin" >/dev/null
	after=$(shasum internal/web/misoapi_generated.go doc/api.md)
	if [ "$before" != "$after" ]; then
		echo "misoapi output is stale; run misoapi and commit the result" >&2
		exit 1
	fi
else
	echo "misoapi not found; skipping generated API drift check" >&2
fi

if command -v node >/dev/null 2>&1; then
	node -e '
const fs = require("fs");
const vm = require("vm");
const path = require("path");
const html = fs.readFileSync("internal/static/static/index.htm", "utf8");
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)];
if (scripts.length === 0) {
	console.error("no inline <script> found in index.htm");
	process.exit(1);
}
scripts.forEach((m, i) => new vm.Script(m[1], { filename: "index.htm#script" + i }));
const srcs = [...html.matchAll(/<script\b[^>]*\bsrc=["\x27]([^"\x27]+)["\x27][^>]*><\/script>/g)].map((m) => m[1]);
if (srcs.length === 0) {
	console.error("no local <script src> found in index.htm");
	process.exit(1);
}
srcs.forEach((src) => {
	if (/^[a-z]+:/i.test(src) || src.startsWith("//")) {
		console.error("external script source is not allowed: " + src);
		process.exit(1);
	}
	const file = path.join("internal/static/static", src);
	new vm.Script(fs.readFileSync(file, "utf8"), { filename: file });
});
'
	node scripts/check-status-tones.js
	node scripts/check-input-attributes.js
	run_frontend_tests || exit $?
else
	echo "node not found; skipping frontend checks" >&2
fi
