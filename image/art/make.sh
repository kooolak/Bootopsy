#!/bin/bash
# Redraws the boot menu background and the loading screen with the name from brand.env.
# Needs Playwright (npm i -g playwright && playwright install chromium) and ImageMagick.
set -e
cd "$(dirname "$0")"; . ../../brand.env; T=$(mktemp -d)
FONT=$(cd ../../app/ui/node_modules/@fontsource-variable/estedad/files && pwd)/estedad-latin-wght-normal.woff2
CSS="<style>@font-face{font-family:E;src:url(file://$FONT);font-weight:100 900}body{margin:0;height:100vh;font-family:E;color:#fff;background:linear-gradient(#1F5590 1px,transparent 1px) 0 0/100% 48px,linear-gradient(90deg,#1F5590 1px,transparent 1px) 0 0/48px 100%,#17457A}h1{font-size:54px;font-weight:800;margin:0;position:absolute}p{position:absolute;font-size:23px;margin:0;color:#CFE0F0}</style>"
LOGO="<svg style='POS' viewBox='0 0 32 32'><path d='M16 15.5l13 6-13 6-13-6z' fill='#4F86BC'/><path d='M16 9.8l13 6-13 6-13-6z' fill='#FFD63D' stroke='#17457A' stroke-width='1.2'/><path d='M16 4l13 6-13 6-13-6z' fill='#fff' stroke='#17457A' stroke-width='1.2'/></svg>"
echo "$CSS${LOGO/POS/position:absolute;left:44px;top:30px;width:72px}<h1 style='left:130px;top:26px'>$APP_NAME</h1>" > "$T/menu.html"
echo "$CSS${LOGO/POS/position:absolute;left:580px;top:165px;width:120px}<h1 style='left:0;right:0;text-align:center;top:290px'>$APP_NAME</h1><p style='left:0;right:0;text-align:center;top:372px'>Starting. This can take a minute from a USB stick.</p>" > "$T/loading.html"
NODE_PATH=$(npm root -g) node -e '
const { chromium } = require("playwright");
(async () => { const b = await chromium.launch(), p = await b.newPage({ viewport: { width: 1280, height: 720 } });
for (const v of ["menu", "loading"]) { await p.goto("file://" + process.argv[1] + "/" + v + ".html"); await p.waitForTimeout(300); await p.screenshot({ path: process.argv[1] + "/" + v + ".png" }); }
await b.close(); })();' "$T"
for v in menu loading; do convert "$T/$v.png" -strip -interlace none "PNG24:$v.png"; done
