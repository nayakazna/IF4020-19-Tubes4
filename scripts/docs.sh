#!/usr/bin/env bash
# Builds the API documentation as static HTML in var/docs (any static host):
#   var/docs/index.html     HTTP API, from the swag annotations in cmd/server
#   var/docs/openapi.json   the same as Swagger 2.0
#   var/docs/go/            Go packages, from their doc comments
# Needs Go and network access on the first run.
set -euo pipefail
cd "$(dirname "$0")/.."

SWAG=github.com/swaggo/swag/cmd/swag@v1.16.6
DOC2GO=go.abhg.dev/doc2go@v0.12.2
SWAGGER_UI=https://unpkg.com/swagger-ui-dist@5.17.14
out=var/docs

rm -rf "$out"
mkdir -p "$out"

go run "$SWAG" init --quiet --dir cmd/server,internal/proto,internal/catalog \
	--generalInfo main.go --outputTypes json --output "$out"
mv "$out/swagger.json" "$out/openapi.json"

# The spec is inlined so that the page also opens straight from disk.
{
	cat <<HTML
<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>API Toko Daring CKKS</title>
<link rel="stylesheet" href="$SWAGGER_UI/swagger-ui.css">
</head>
<body>
<p style="font-family:sans-serif;max-width:1460px;margin:1rem auto;padding:0 20px">
<a href="go/index.html">Dokumentasi paket Go</a> &middot; <a href="openapi.json">openapi.json</a></p>
<div id="ui"></div>
<script src="$SWAGGER_UI/swagger-ui-bundle.js"></script>
<script>
SwaggerUIBundle({dom_id: "#ui", supportedSubmitMethods: [], spec:
HTML
	cat "$out/openapi.json"
	printf '\n});\n</script>\n</body>\n</html>\n'
} >"$out/index.html"

go run "$DOC2GO" -out "$out/go" ./internal/... ./cmd/...

echo "dokumentasi di $out/index.html"
