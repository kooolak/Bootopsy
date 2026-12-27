// Screenshots of every page against the demo fixture. usage: node shots.js OUTDIR lang page...
const { chromium } = require('/opt/node22/lib/node_modules/playwright');
(async () => {
  const [out, lang, ...pages] = process.argv.slice(2);
  const b = await chromium.launch({ args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] });
  await Promise.all(pages.map(async p => {
    const [name, size] = p.split('@'), [w, h] = (size || '1366x768').split('x').map(Number);
    const c = await b.newContext({ viewport: { width: w, height: h } }), t = await c.newPage();
    t.on('pageerror', e => console.log(name, 'ERROR', e.message));
    await t.addInitScript(l => { sessionStorage.lang = JSON.stringify(l); }, lang);
    await t.goto('http://127.0.0.1:8099/'); await t.waitForSelector('.nav', { timeout: 6000 });
    const i = ['home', 'battery', 'cpu', 'ram', 'disk', 'display', 'keyboard', 'pointer', 'sound', 'mic', 'camera', 'network', 'ports', 'report'].indexOf(name);
    await t.locator('.nav').nth(i).click(); await t.waitForTimeout(3200);
    await t.screenshot({ path: `${out}/${lang}-${name}${size ? '-' + size : ''}.png` });
    const over = await t.evaluate(() => [...document.querySelectorAll('main *')].filter(e => e.scrollWidth > e.clientWidth + 2 && getComputedStyle(e).overflow !== 'visible').map(e => e.className).slice(0, 5));
    if (over.length) console.log(name, 'overflow', over);
  }));
  await b.close();
})();
