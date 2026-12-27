// Takes the README pictures from the demo laptop. Start the app with BENCH_FIXTURE first (see the README).
// usage: node shots.js http://127.0.0.1:8080 OUTDIR
const { chromium } = require('playwright'), fs = require('fs'), demo = require('../../app/dev/demo.js');
(async () => {
  const [url, out] = process.argv.slice(2), b = await chromium.launch();
  for (const lang of ['en', 'fa']) {
    const c = await b.newContext({ viewport: { width: 1366, height: 768 }, deviceScaleFactor: 1.5 }), p = await c.newPage();
    p.on('pageerror', e => { console.error(e.message); process.exitCode = 1; });
    await demo(p); await p.addInitScript(l => { sessionStorage.lang = JSON.stringify(l); }, lang);
    await p.goto(url); await p.waitForSelector('.nav'); await p.waitForTimeout(1600);
    const shot = async (n, name) => { await p.locator('.nav').nth(n).click(); await p.waitForTimeout(500); await p.screenshot({ path: `${out}/${name}${lang === 'fa' ? '-fa' : ''}.png` }); };
    await shot(0, 'overview');
    if (lang === 'en') { await shot(1, 'battery'); await shot(2, 'processor'); await shot(3, 'memory'); await shot(4, 'storage'); await shot(6, 'keyboard'); }
    await p.locator('.nav').last().click(); await p.locator('.row button').nth(1).click(); await p.waitForSelector('iframe');
    const html = await p.locator('iframe').getAttribute('srcdoc'), q = await c.newPage();
    await q.setContent(html); await q.waitForTimeout(400);
    await q.pdf({ path: `${out}/sample-report${lang === 'fa' ? '-fa' : ''}.pdf`, preferCSSPageSize: true, printBackground: true });
    if (lang === 'en') fs.writeFileSync('/tmp/machine.svg', await q.locator('.hero svg').evaluate(e => e.outerHTML));
  }
  await b.close();
})();
