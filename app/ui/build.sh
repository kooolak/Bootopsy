#!/bin/bash
# Bundles the interface into ../web, which the Go binary embeds.
cd "$(dirname "$0")" && mkdir -p ../web && . ../../brand.env
npx esbuild src/main.jsx --bundle --minify --target=chrome120 --jsx=automatic --jsx-import-source=preact --define:APP_NAME="'$APP_NAME'" --define:APP_AUTHOR="'$APP_AUTHOR'" --loader:.woff2=file --asset-names=[name] --outfile=../web/app.js --log-level=warning
echo '<!doctype html><html lang="en"><meta charset="utf-8"><title>'"$APP_NAME"'</title><link rel="icon" href="data:,"><link rel="stylesheet" href="app.css"><body><div id="app"></div><script src="app.js"></script>' > ../web/index.html
