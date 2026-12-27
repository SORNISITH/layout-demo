#!/usr/bin/env bash
# build.sh FOLDER START: makes the static website, START is the first page: /start or /layout-dev
set -euo pipefail
cd "$(dirname "$0")"
out=${1:-public} start=${2:-/start}
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -tags nomsgpack -trimpath -ldflags "-s -w" -o "$out/app.wasm" .
gzip -9n <"$out/app.wasm" >"$out/app.bin"
rm "$out/app.wasm"
install -m 644 site/files.js "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/"
# the license texts of everything inside app.bin
{
	echo "Go"; cat "$(go env GOROOT)/LICENSE"
	GOOS=js GOARCH=wasm go list -deps -tags nomsgpack -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . | sort -u | while read -r name dir; do
		files=$(find "$dir" -maxdepth 1 -iname 'licen[sc]e*' -o -maxdepth 1 -iname 'notice*' -o -maxdepth 1 -iname 'copying*')
		[ -n "$files" ] || { echo "$name has no license file" >&2; exit 1; }
		printf '\n\n%s\n\n' "$name"; echo "$files" | tr '\n' '\0' | xargs -0 cat
	done
} >"$out/licenses.txt"
version=$(cat "$out"/{app.bin,files.js,wasm_exec.js} site/sw.js | sha256sum | cut -c1-12)
sed "s#@VERSION@#$version#; s#@START@#$start#" site/sw.js >"$out/sw.js"
sed "s#@SIZE@#$(($(wc -c <"$out/app.bin") / 1000000 + 1))#" site/index.html >"$out/index.html"
cp "$out/index.html" "$out/404.html" # every address starts the app
ls -l "$out"
