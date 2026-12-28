// The saved report: one self-contained HTML file, laid out for A4 printing.
import { render } from 'preact';
import { inv, live, jobs, parts, overall, form, manual, version, L, gb, mb, ghz, nf, clock, disksOf, isHand, CLOCK, T, tx, lang } from './lib.jsx';
import { Machine } from './machine.jsx';
import { Logo } from './ui.jsx';
import { METHODS } from './erase.jsx';
import latin from '@fontsource-variable/estedad/files/estedad-latin-wght-normal.woff2';
import arabic from '@fontsource-variable/estedad/files/estedad-arabic-wght-normal.woff2';

const esc = s => String(s ?? '').replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
const plain = s => String(s ?? '').replace(/[\u2066\u2069]/g, '');
const batteries = () => live.value?.batteries ?? inv.value.batteries;
const now = () => live.value?.clock?.replace('T', ' ').slice(0, 16) ?? '';
const longDate = () => { try { return new Intl.DateTimeFormat(T('en-GB', 'fa-IR-u-nu-latn'), { dateStyle: 'long' }).format(new Date(live.value.clock)); } catch { return ''; } };
const missing = () => T('Not reported', 'گزارش نمی‌شود');
const deg = c => c ? L(Math.round(c) + ' °C') : missing();
const watt = w => w ? L(w + ' W') : missing();

export const reportData = () => ({ app: APP_NAME, version: version.value, date: now(), form: form.value, overall: overall.value, parts: parts.value.map(p => ({ id: p.id, level: p.level, quick: p.quick, reasons: p.reasons.map(r => r.both) })), inventory: { ...inv.value, batteries: batteries() }, tests: Object.fromEntries(Object.entries(jobs.value).map(([k, { cells, ...j }]) => [k, j])), manual: manual.value });
export function reportRow() {
  const i = inv.value, s = i.system, b = batteries()[0], f = form.value;
  return [f.tag, f.tech, s.vendor, s.product, s.serial, i.cpu.model, plain(mb(i.memory.totalMB)).replace(' GB', ''), disksOf(i).map(d => plain(gb(d.bytes)) + ' ' + d.model).join(' + '), b?.health != null ? String(Math.round(b.health)) : '', b?.cycles ? String(b.cycles) : '', s.virtual ? 'Virtual machine, not valid' : { ok: 'Ready', watch: 'Usable with notes', bad: 'Not ready', unknown: 'Not fully tested' }[overall.value.level], [...parts.value.filter(p => p.level === 'bad' || p.level === 'watch').flatMap(p => p.reasons.filter(r => r.level === p.level).map(r => r.both.en)), ...erasures().map(j => `Erase of ${j.metrics.model} (${j.metrics.serial || 'no serial'}): ${j.verdict.reasons.map(r => r.en).join(' ')}`), f.note].filter(Boolean).join(' ')].map(plain);
}

// Only what really began: a countdown that was cancelled changed nothing.
const erasures = () => Object.values(jobs.value).filter(j => j.kind === 'erase' && j.state !== 'running' && j.metrics.began);
const finished = k => { const j = jobs.value[k]; return j && ['done', 'failed'].includes(j.state) ? j : null; };
const depth = j => j.mode === 'full' ? T('Full test', 'تست کامل') : T('Quick test', 'تست سریع');

// Says how each result was reached, so that a sample never reads like a full check.
function method(p) {
  const none = T('Not tested', 'تست نشده');
  if (isHand(p.id)) return manual.value[p.id] ? manual.value[p.id].claimed ? T('Not run; technician\'s word', 'اجرا نشد؛ اعلام تکنسین') : T('Checked by hand', 'بررسی دستی') : none;
  if (p.id === 'battery') return !batteries().length ? T('Looked for, not found', 'جستجو شد، پیدا نشد') : batteries().some(b => finished('battery:' + b.name)) ? T('Battery\'s own data and a timed run', 'اطلاعات خود باتری و تست مصرف') : T('Battery\'s own data', 'اطلاعات خود باتری');
  if (p.id === 'cpu') { const j = finished('cpu:'); return j ? `${depth(j)}, ${clock(j.seconds)}` : none; }
  if (p.id === 'gpu') { const all = inv.value.gpus.map(g => finished('gpu:' + g.slot)).filter(Boolean); return all.length ? all.map(j => `${depth(j)}${j.metrics.slow ? T(', at start-up speed', '، با سرعت اولیه') : ''}, ${clock(j.seconds)}`).join('; ') : none; }
  if (p.id === 'ram') { const j = finished('ram:'), m = j?.metrics; return !j ? none : !m.gbps ? depth(j) : T(`${depth(j)}, ${m.coverage}% of memory, ${m.passes} ${m.passes === 1 ? 'pass' : 'passes'}`, `${depth(j)}، ${L(m.coverage + '%')} رم، ${L(m.passes)} دور`); }
  const d = disksOf(inv.value).map(x => finished('disk:' + x.name)).filter(Boolean);
  return d.length ? d.map(j => j.mode === 'full' ? T('Full test, whole drive', 'تست کامل، کل دیسک') : T(`Quick test, ${j.metrics.scannedPct ?? 0}% sample`, `تست سریع، نمونه ${L((j.metrics.scannedPct ?? 0) + '%')}`)).join(T('; ', '؛ ')) : T('Drive\'s own data only', 'فقط اطلاعات خود دیسک');
}

const KINDS = () => ({ nvme: T('NVMe SSD', 'SSD از نوع NVMe'), ssd: 'SSD', hdd: T('Hard drive', 'هارد مکانیکی'), emmc: 'eMMC' });
const linkOf = d => d.link && (d.linkMax && d.linkMax !== d.link ? T(`${d.link}, can do ${d.linkMax}`, `${L(d.link)}، توان اسمی ${L(d.linkMax)}`) : L(d.link));

// Every specification, grouped. Empty values are left out; limits that the
// machine does not report are named as such.
export function specGroups() {
  const i = inv.value, s = i.system, c = i.cpu, l = c.limits, g = [];
  const add = (title, rows) => { rows = rows.filter(r => r[1] !== '' && r[1] != null && r[1] !== false); if (rows.length) g.push([title, rows]); };
  add(T('System', 'دستگاه'), [[T('Maker', 'سازنده'), L(s.vendor)], [T('Model', 'مدل'), L(s.product)], [T('Product number', 'شماره محصول'), s.sku && L(s.sku)], [T('Serial number', 'سریال'), L(s.serial || '?')], [T('Type', 'نوع'), ({ laptop: T('Laptop', 'لپ‌تاپ'), allinone: T('All-in-one', 'آل‌این‌وان'), mini: T('Mini PC', 'مینی‌پی‌سی') }[s.form] ?? T('Desktop', 'کیس رومیزی')) + (s.virtual ? T(', virtual machine', '، ماشین مجازی') : '')], [T('Clock', 'ساعت دستگاه'), s.clockWrong && CLOCK()], [T('Motherboard', 'مادربرد'), s.board && L(s.board)], [L('BIOS'), L(`${s.bios} (${s.biosDate})`)], [T('Boot mode', 'حالت بوت'), L(s.uefi ? 'UEFI' : 'Legacy BIOS')], [L('Secure Boot'), { on: T('On', 'روشن'), off: T('Off', 'خاموش') }[s.secureBoot] ?? T('Unknown', 'نامشخص')], [L('TPM'), s.tpm ? L(s.tpm) : T('Not found', 'پیدا نشد')], [T('Windows licence', 'لایسنس ویندوز'), s.winKeyTail ? T(`In firmware, ends in ${s.winKeyTail}`, `روی مادربرد، با پایان ${L(s.winKeyTail)}`) : T('Not found in firmware', 'روی مادربرد پیدا نشد')]]);
  add(T('Processor', 'پردازنده'), [[T('Model', 'مدل'), L(c.model)], [T('Code name', 'نام رمز'), c.codeName && L(c.codeName)], [T('Cores / threads', 'هسته و رشته'), L(`${c.cores} / ${c.threads}`)], [T('Rated speed', 'سرعت پایه'), l.baseMHz ? ghz(l.baseMHz) : missing()], [T('Top speed', 'بیشترین سرعت'), c.maxMHz ? ghz(c.maxMHz) : ''], [T('Temperature limit', 'حد دما'), deg(l.tempC)], [T('Power limit', 'حد توان'), l.sustainW ? L(l.sustainW + ' W' + (l.boostW ? `, ${l.boostW} W boost` : '')) : missing()], [T('Design power', 'توان طراحی'), l.designW ? watt(l.designW) : ''], [T('L3 cache', 'کش سطح 3'), c.cacheKB ? L(Math.round(c.cacheKB / 1024) + ' MB') : ''], [T('Virtualization', 'مجازی‌سازی'), c.virt ? T('Available', 'دارد') : T('Missing or turned off', 'ندارد یا خاموش است')], [T('Instructions', 'دستورالعمل‌ها'), c.features?.length ? L(c.features.join(', ')) : ''], [T('Signature', 'شناسه'), c.signature && L(c.signature)], [T('Microcode', 'میکروکد'), c.microcode && L(c.microcode)]]);
  add(T('Memory', 'رم'), [[T('Installed', 'نصب‌شده'), mb(i.memory.totalMB)], [T('Most supported', 'بیشترین مقدار'), i.memory.maxGB ? L(i.memory.maxGB + ' GB') : ''], ...i.memory.slots.map(d => [L(d.slot), d.sizeMB ? L([plain(mb(d.sizeMB)), d.type, d.form, d.speed + (d.rated && d.rated !== d.speed ? ` (rated ${d.rated})` : ''), d.maker, d.part, d.serial && `S/N ${d.serial}`].filter(Boolean).join(', ')) : T('Empty', 'خالی')])]);
  disksOf(i).forEach((d, n, all) => add(T('Storage', 'دیسک') + (all.length > 1 ? ' ' + L(n + 1) : ''), [[T('Model', 'مدل'), L(d.model)], [T('Capacity', 'ظرفیت'), gb(d.bytes)], [T('Type', 'نوع'), KINDS()[d.kind]], [T('Connection', 'اتصال'), linkOf(d)], [T('Serial number', 'سریال'), d.serial && L(d.serial)], [T('Firmware', 'فریمور'), d.firmware && L(d.firmware)], [T('Hours in use', 'ساعت کارکرد'), d.hours != null && nf(d.hours)], [T('Power-ons', 'بار روشن شدن'), d.cycles != null && nf(d.cycles)], [T('Data written', 'داده نوشته‌شده'), d.writtenTB > 0 && L(d.writtenTB + ' TB')], [T('Rated life left', 'عمر باقی‌مانده'), d.life != null && L(Math.round(d.life) + '%')], [T('Temperature', 'دما'), d.tempC != null && L(d.tempC + ' °C')], [T('Temperature limit', 'حد دما'), deg(d.limitC)], ...d.attrs.map(a => [tx(a.name), L(a.value)])]));
  batteries().forEach(b => add(T('Battery', 'باتری'), [[T('Model', 'مدل'), L([b.maker, b.model].filter(Boolean).join(' '))], [T('Serial number', 'سریال'), b.serial && L(b.serial)], [T('Chemistry', 'نوع'), b.tech && L(b.tech)], [T('Capacity when new', 'ظرفیت روز اول'), b.designWh ? L(b.designWh + ' Wh') : missing()], [T('Capacity now', 'ظرفیت فعلی'), b.fullWh ? L(b.fullWh + ' Wh') : missing()], [T('Health', 'سلامت'), b.health != null ? L(Math.round(b.health) + '%') : missing()], [T('Charge cycles', 'سایکل شارژ'), b.cycles ? L(b.cycles) : missing()], [T('Charge at save', 'شارژ هنگام ذخیره'), L(Math.round(b.charge) + '%')]]));
  add(T('Display and graphics', 'نمایشگر و گرافیک'), [...i.displays.map(d => [d.internal ? T('Built-in display', 'نمایشگر داخلی') : T('External display', 'نمایشگر خارجی'), L([d.name, d.inches && d.inches + '"', d.mode, d.hz && d.hz + ' Hz', d.year].filter(Boolean).join(', '))]), [T('Touchscreen', 'صفحه لمسی'), i.touch && T('Yes', 'دارد')], ...i.gpus.map(x => [T('Graphics', 'گرافیک'), L(x.name + (x.memoryMB ? `, ${plain(mb(x.memoryMB))}` : ''))])]);
  add(T('Network', 'شبکه'), [...i.nics.map(n => [n.kind === 'wifi' ? T('Wi-Fi', 'وای‌فای') : T('Wired', 'کابلی'), L([n.model, n.mac].filter(Boolean).join(', '))]), [T('Bluetooth', 'بلوتوث'), i.bluetooth ? T('Available', 'دارد') : T('Not found', 'پیدا نشد')]]);
  add(T('Sound and camera', 'صدا و وبکم'), [[T('Sound', 'صدا'), L((i.codecs?.length ? i.codecs : i.audio).join(', '))], [T('Camera', 'وبکم'), i.cameras.length ? L(i.cameras.join(', ')) : T('Not found', 'پیدا نشد')]]);
  return g;
}

function chart(title, data, { unit, min, max, limit, limitText, below }) {
  if (data.length < 2) return '';
  const w = 360, h = 132, t1 = Math.max(data.at(-1)[0], 1), X = t => 30 + t / t1 * (w - 36), Y = v => h - 20 - (Math.min(Math.max(v, min), max) - min) / (max - min) * (h - 34);
  const line = data.map(([t, v]) => `${X(t).toFixed(1)},${Y(v).toFixed(1)}`).join(' ');
  return `<figure><figcaption>${esc(title)}</figcaption><svg viewBox="0 0 ${w} ${h}" direction="ltr">${[min, (min + max) / 2, max].map(v => `<line x1="30" x2="${w - 6}" y1="${Y(v)}" y2="${Y(v)}" stroke="#D3DEE8"/><text x="25" y="${Y(v) + 3.5}" text-anchor="end">${Math.round(v * 10) / 10}</text>`).join('')}<polygon points="30,${h - 20} ${line} ${X(t1)},${h - 20}" fill="#1F5590" opacity=".1"/>${limit ? `<line x1="30" x2="${w - 6}" y1="${Y(limit)}" y2="${Y(limit)}" stroke="#C93B2F" stroke-dasharray="4 3"/><text x="${w - 6}" y="${Y(limit) + (below ? 11 : -4)}" direction="${T('ltr', 'rtl')}" text-anchor="${T('end', 'start')}" fill="#B3281C">${esc(limitText)}</text>` : ''}<polyline points="${line}" fill="none" stroke="#1F5590" stroke-width="2" stroke-linejoin="round"/><text x="30" y="${h - 5}">0 s</text><text x="${w - 6}" y="${h - 5}" text-anchor="end">${Math.round(t1)} s</text><text x="${w / 2}" y="${h - 5}" text-anchor="middle">${esc(unit)}</text></svg></figure>`;
}

let fonts;
const font = async url => { const b = new Uint8Array(await (await fetch(url)).arrayBuffer()); let s = ''; for (let i = 0; i < b.length; i += 8192) s += String.fromCharCode(...b.subarray(i, i + 8192)); return `url(data:font/woff2;base64,${btoa(s)})`; };
const loadFonts = () => fonts ??= Promise.all([font(latin), font(arabic)]).catch(() => { fonts = null; return ['local(Arial)', 'local(Tahoma)']; });
const markup = node => { const d = document.createElement('div'); render(node, d); const h = d.innerHTML; render(null, d); return h; };

export async function reportHTML() {
  const [la, ar] = await loadFonts();
  const i = inv.value, s = i.system, o = overall.value, f = form.value, b = batteries()[0], ds = disksOf(i);
  const cpu = finished('cpu:'), ram = finished('ram:'), cm = cpu?.metrics ?? {}, rm = ram?.metrics ?? {}, limit = i.cpu.limits.tempC;
  const color = { ok: '#1C8353', watch: '#B8520F', bad: '#B3281C', unknown: '#53697E' };
  const table = rows => `<table class="kv">${rows.map(([k, v]) => `<tr><th>${esc(k)}</th><td>${esc(v)}</td></tr>`).join('')}</table>`;
  const life = ds.filter(d => d.life != null).sort((x, y) => x.life - y.life)[0];
  const lvl = id => color[parts.value.find(p => p.id === id)?.level ?? 'unknown'];
  const pending = T('Not tested', 'تست نشده');
  const figures = [
    b && [T('Battery', 'باتری'), b.health != null ? L(Math.round(b.health) + '%') : missing(), b.health != null ? T('of its original capacity', 'از ظرفیت روز اول') + (b.cycles ? T(`, ${b.cycles} cycles`, `، ${L(b.cycles)} سایکل`) : '') : '', b.health, 'battery'],
    [T('Processor', 'پردازنده'), cm.maxTemp ? L(Math.round(cm.maxTemp) + ' °C') : cpu ? cpu.verdict.level === 'bad' ? T('Faulty', 'خراب') : T('Passed', 'قبول') : pending, cm.maxTemp ? limit ? T(`peak, its own limit is ${Math.round(limit)} °C`, `بیشترین دما، حد مجاز خودش ${L(Math.round(limit) + ' °C')}`) : T('peak, limit not reported', 'بیشترین دما، حد مجاز گزارش نمی‌شود') : cpu ? T('temperature not reported', 'دما گزارش نمی‌شود') : '', cm.maxTemp && limit ? cm.maxTemp / limit * 100 : null, 'cpu'],
    [T('Memory', 'رم'), rm.gbps ? T(`${rm.errors} ${rm.errors === 1 ? 'error' : 'errors'}`, `${L(rm.errors)} خطا`) : pending, rm.gbps ? T(`in ${rm.coverage}% of ${plain(mb(i.memory.totalMB))}`, `در ${L(rm.coverage + '%')} از ${mb(i.memory.totalMB)}`) : '', rm.gbps ? rm.coverage : null, 'ram'],
    [T('Storage', 'دیسک'), life ? L(Math.round(life.life) + '%') : ds.length ? parts.value.find(p => p.id === 'disk').word : T('No drive', 'بدون دیسک'), life ? T('of its rated life left', 'از عمر مفید باقی مانده') : '', life?.life, 'disk'],
  ].filter(Boolean);
  const measured = [
    cpu && [T('Processor', 'پردازنده'), [[T('Temperature before the test', 'دما پیش از تست'), cm.idleTemp ? deg(cm.idleTemp) : ''], [T('Highest temperature', 'بیشترین دما'), deg(cm.maxTemp)], [T('Settled speed at full load', 'سرعت پایدار زیر فشار'), cm.sustainedMHz ? ghz(cm.sustainedMHz) : missing()], [T('Settled power at full load', 'توان پایدار زیر فشار'), watt(cm.watt)], [T('Known-answer calculations', 'محاسبه با جواب معلوم'), nf(cm.checks ?? 0)], [T('Hardware errors logged', 'خطای سخت‌افزاری ثبت‌شده'), L(cm.hardwareErrors ?? 0)], [T('Power source', 'منبع برق'), cm.battery ? T('Battery', 'باتری') : T('Mains', 'برق شهر')]]],
    ram && rm.gbps && [T('Memory', 'رم'), [[T('Tested', 'تست‌شده'), T(`${plain(mb(rm.testedMB))} (${rm.coverage}%)`, L(`${plain(mb(rm.testedMB))} (${rm.coverage}%)`))], [T('Patterns × passes', 'الگو × دور'), L(`${rm.patterns} × ${rm.passes}`)], [T('Errors', 'خطا'), L(rm.errors)], [T('First error address', 'آدرس اولین خطا'), rm.address && L(rm.address)], [T('Test speed', 'سرعت تست'), L(rm.gbps + ' GB/s')]]],
    ...ds.map(d => { const m = finished('disk:' + d.name)?.metrics; return m?.readMBs && [T('Storage', 'دیسک') + ' ' + L(d.model), [[T('Read in this test', 'خوانده‌شده در این تست'), L(`${m.scannedGB} GB (${m.scannedPct}%)`)], [T('Read speed', 'سرعت خواندن'), L(nf(m.readMBs) + ' MB/s')], [T('Slowest section', 'کندترین بخش'), L(nf(m.readMinMBs) + ' MB/s')], [T('Random reads', 'خواندن تصادفی'), L(nf(m.iops) + ' IOPS')], [T('Slow regions', 'ناحیه کند'), L(m.slow)], [T('Read errors', 'خطای خواندن'), L(m.errors)]]]; }),
    ...batteries().map(x => { const m = finished('battery:' + x.name)?.metrics; return m?.watts && [T('Battery run', 'تست مصرف باتری'), [[T('Power use', 'توان مصرفی'), watt(m.watts)], [T('Lowest voltage', 'کمترین ولتاژ'), L(m.minVolt + ' V')], [T('Estimated runtime', 'دوام تخمینی'), m.runtimeMin ? T(`${m.runtimeMin} min`, `${L(m.runtimeMin)} دقیقه`) : '']]]; }),
    ...i.gpus.map(g => { const m = finished('gpu:' + g.slot)?.metrics; return m?.pixels > 0 && [T('Graphics', 'گرافیک') + ' ' + L(g.name), [[T('Pixels checked', 'پیکسل بررسی‌شده'), nf(m.pixels)], [T('Wrong pictures', 'تصویر اشتباه'), L(m.wrong)], [T('Video memory checked', 'حافظه گرافیک بررسی‌شده'), mb(m.memoryMB)], [T('Wrong memory blocks', 'بلوک حافظه اشتباه'), L(m.memWrong)], [T('Highest temperature', 'بیشترین دما'), m.maxTemp ? deg(m.maxTemp) : '']]]; }),
  ].filter(Boolean).map(([t, r]) => [t, r.filter(x => x[1])]);
  const erased = erasures().map(j => { const m = j.metrics; return [L(m.model), [[T('Serial number', 'سریال'), L(m.serial || '?')], [T('Capacity', 'ظرفیت'), gb(m.bytes)], [T('Method', 'روش'), tx(METHODS[m.method] ?? { en: 'Not finished', fa: 'ناتمام' })], [T('Started', 'شروع'), L(m.began)], [T('Finished', 'پایان'), m.ended && L(m.ended)], [T('Read back to check', 'خوانده‌شده برای اطمینان'), m.checkedMB != null && L(nf(m.checkedMB) + ' MB')], [T('Result', 'نتیجه'), j.verdict.reasons.map(tx).join(' ')]].filter(r => r[1])]; });
  const smp = cpu?.samples ?? [], groups = specGroups();
  const id = plain([now().replace(/[-:]/g, '').replace(' ', '-'), (s.serial || '').slice(-4)].filter(Boolean).join('-'));
  const block = ([t, r]) => `<section><h3>${esc(t)}</h3>${table(r)}</section>`;
  return `<!doctype html><html lang="${lang.value}" dir="${T('ltr', 'rtl')}"><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; font-src data:; img-src data:"><meta name="viewport" content="width=device-width"><meta name="generator" content="${esc(APP_NAME)} ${esc(version.value)}"><title>${esc(plain(`${s.product} ${s.serial}`))}</title>
<style>
@font-face{font-family:Est;src:${ar};font-weight:100 900;unicode-range:U+0600-06FF,U+0750-077F,U+200C-200E,U+2010-2011,U+FB50-FDFF,U+FE80-FEFC}
@font-face{font-family:Est;src:${la};font-weight:100 900;unicode-range:U+0000-00FF,U+2000-206F,U+2122,U+2212}
@page{size:A4;margin:12mm 13mm 14mm}
*{box-sizing:border-box;margin:0;-webkit-print-color-adjust:exact;print-color-adjust:exact}
body{font:400 13px/1.6 Est,'Segoe UI',Tahoma,sans-serif;color:#0F2438;background:#fff;max-width:860px;margin:0 auto;padding:28px 24px}
.top{display:flex;align-items:center;gap:10px;margin-bottom:14px}.top svg{width:34px;height:34px}.top b{font-size:20px;font-weight:800}.top p{margin-inline-start:auto;text-align:end;color:#53697E;font-size:12px}.top p strong{display:block;color:#0F2438;font-size:14px;font-weight:700}
.hero{display:grid;grid-template-columns:1fr 210px;border-radius:12px;overflow:hidden;color:#fff;background:linear-gradient(#1F5590 1px,transparent 1px) 0 0/100% 26px,linear-gradient(90deg,#1F5590 1px,transparent 1px) 0 0/26px 100%,#17457A}
.hero>div{padding:18px 22px}.hero h1{font-size:27px;font-weight:800;line-height:1.35}.hero .why{color:#D6E5F3;margin-top:4px;max-width:46ch}.hero dl{display:grid;grid-template-columns:auto 1fr;gap:3px 16px;margin-top:12px}.hero dt{color:#B5CDE3}.hero dd{font-weight:600;margin:0}
.hero svg{width:210px;height:212px;padding:8px 14px;display:block}.guides line{stroke:#9DBAD6;stroke-dasharray:2 6;opacity:.6}
.fig{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:22px;margin:16px 0 0}.fig p{color:#53697E;font-size:12px;line-height:1.5}.fig .n{font-size:13px;font-weight:650;color:#0F2438}.fig b{display:block;font-size:25px;font-weight:800;line-height:1.35}.bar{height:6px;border-radius:3px;background:#DCE6EF;overflow:hidden;margin:3px 0 5px}.bar i{display:block;height:100%}
h2{font-size:17px;font-weight:750;margin:20px 0 6px;break-after:avoid}h3{font-size:13.5px;font-weight:700;margin-bottom:3px;color:#17457A;break-after:avoid}
table{width:100%;border-collapse:collapse}th,td{text-align:start;vertical-align:top;font-weight:400;border-bottom:1px solid #D9E3EC;overflow-wrap:anywhere}tr{break-inside:avoid}
.res th,.res td{padding:5px 10px 5px 0}[dir=rtl] .res th,[dir=rtl] .res td{padding:5px 0 5px 10px}.res thead th{color:#53697E;font-size:12px;border-bottom-color:#17457A}.res tbody th{font-weight:650;width:16%}.res .s{font-weight:700;width:21%}.res .m{color:#53697E;width:24%}.dot{display:inline-block;width:9px;height:9px;border-radius:50%;margin-inline-end:7px}
.charts{display:grid;grid-template-columns:1fr 1fr;gap:20px;margin-bottom:16px}figure{break-inside:avoid}figcaption{font-weight:650;margin-bottom:2px}figure text{font:10px Est,sans-serif;fill:#53697E}figure svg{width:100%;display:block}
.cols{columns:2;column-gap:32px}.cols section{break-inside:avoid;margin-bottom:12px}.kv th{color:#53697E;width:38%;padding:2px 0}.kv td{font-weight:550;padding:2px 0;text-align:end}
.notes{padding-inline-start:18px;color:#34495E}.notes li{margin-bottom:3px}
.specs{break-before:page}.sign{display:grid;grid-template-columns:1fr 1fr;gap:40px;margin-top:44px;break-inside:avoid}.sign p{border-top:1px solid #0F2438;padding-top:5px;color:#53697E}
footer{margin-top:14px;padding-top:9px;border-top:1px solid #D9E3EC;color:#53697E;font-size:11.5px;display:flex;justify-content:space-between}
@media print{body{padding:0;max-width:none}}@media (max-width:640px){.hero,.charts,.sign{grid-template-columns:1fr}.hero svg{height:220px;width:100%}.cols{columns:1}}
</style>
<header class="top">${markup(<Logo />)}<b dir="ltr">${esc(APP_NAME)}</b><p><strong>${T('Hardware inspection report', 'گزارش بررسی سخت‌افزار')}</strong>${esc(longDate())}${T(', ', '، ')}${esc(L(now().slice(11)))}${s.clockWrong ? `<br>${esc(CLOCK())}` : ''}</p></header>
<div class="hero"><div><h1>${esc(o.title)}</h1><p class="why">${esc(o.text)}</p><dl>${[[T('Machine', 'دستگاه'), L(`${s.vendor} ${s.product}`)], [T('Serial number', 'سریال'), L(s.serial || '?')], [T('Asset tag', 'کد اموال'), f.tag], [T('Technician', 'تکنسین'), f.tech], [T('Report number', 'شماره گزارش'), L(id)], [T('Note', 'توضیح'), f.note]].filter(r => r[1]).map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join('')}</dl></div>${markup(<Machine parts={parts.value} bare />)}</div>
<div class="fig">${figures.map(([n, v, t, pct, k]) => `<div><p class="n">${esc(n)}</p><b>${esc(v)}</b>${pct != null ? `<div class="bar"><i style="width:${Math.min(pct, 100)}%;background:${lvl(k)}"></i></div>` : ''}<p>${esc(t)}</p></div>`).join('')}</div>
<h2>${T('Results', 'نتیجه بخش‌ها')}</h2>
<table class="res"><thead><tr><th>${T('Part', 'بخش')}</th><th>${T('Result', 'نتیجه')}</th><th>${T('How it was checked', 'روش بررسی')}</th><th>${T('Finding', 'یافته')}</th></tr></thead><tbody>${parts.value.map(p => `<tr><th>${esc(p.name)}</th><td class="s" style="color:${color[p.level]}"><span class="dot" style="background:${color[p.level]}"></span>${esc(p.word)}</td><td class="m">${esc(method(p))}</td><td>${esc(p.reasons.map(r => r.text).join(' '))}</td></tr>`).join('')}</tbody></table>
${measured.length ? `<h2>${T('Measurements', 'اندازه‌گیری‌ها')}</h2>${smp.length > 1 ? `<div class="charts">${smp.some(x => x.temp) ? chart(T('Processor temperature during the test', 'دمای پردازنده هنگام تست'), smp.map(x => [x.t, x.temp]), { unit: '°C', min: 20, max: 120, limit, limitText: T(`Its own limit, ${Math.round(limit)} °C`, `حد مجاز ${L(Math.round(limit) + ' °C')}`) }) : ''}${chart(T('Average core speed during the test', 'سرعت میانگین هسته‌ها هنگام تست'), smp.map(x => [x.t, x.mhz / 1000]), { unit: 'GHz', min: 0, max: Math.ceil(Math.max(i.cpu.maxMHz, ...smp.map(x => x.mhz), 1000) / 1000), limit: i.cpu.limits.baseMHz / 1000, limitText: T(`Rated speed, ${(i.cpu.limits.baseMHz / 1000).toFixed(1)} GHz`, `سرعت پایه ${L((i.cpu.limits.baseMHz / 1000).toFixed(1) + ' GHz')}`), below: true })}</div>` : ''}<div class="cols">${measured.map(block).join('')}</div>` : ''}
${erased.length ? `<h2>${T('Erased drives', 'دیسک‌های پاک‌شده')}</h2><div class="cols">${erased.map(block).join('')}</div>` : ''}
<section style="break-inside:avoid"><h2>${T('How to read this report', 'راهنمای خواندن گزارش')}</h2><ul class="notes">${[
    T('Healthy or passed means that no fault was found within what was tested. The "How it was checked" column says how much that was.', '«سالم» یا «قبول» یعنی در محدوده تست‌شده خطایی پیدا نشد. ستون «روش بررسی» این محدوده را می‌گوید.'),
    T('Temperature, speed and power are judged against the limits that this machine reports about itself. "Not reported" means that no limit was assumed.', 'دما، سرعت و توان با حدهایی سنجیده شده که خود دستگاه گزارش می‌کند. «گزارش نمی‌شود» یعنی حدی فرض نشده است.'),
    T('The memory in use by the test app cannot be tested by it. Memtest86+ in the start menu tests all of it.', 'بخشی از رم که خود برنامه استفاده می‌کند تست نمی‌شود. Memtest86+ در منوی شروع همه رم را تست می‌کند.'),
    erased.length ? T('Except for the erased drives listed above, internal drives were only read.', 'به جز دیسک‌های پاک‌شده که در بالا آمده، دیسک‌های داخلی فقط خوانده شدند.') : T('Internal drives were only read. Nothing on them was changed.', 'دیسک‌های داخلی فقط خوانده شدند و چیزی روی آن‌ها تغییر نکرد.'),
    T('Capacity, hours and serial numbers are what the parts say about themselves. This file can be edited like any document; its SHA-256 fingerprint at the moment of saving is in devices.csv.', 'ظرفیت، ساعت کارکرد و سریال‌ها چیزی است که خود قطعات اعلام می‌کنند. این فایل مثل هر سندی قابل ویرایش است؛ اثر انگشت SHA-256 آن در لحظه ذخیره در devices.csv ثبت شده.')].map(x => `<li>${esc(x)}</li>`).join('')}</ul></section>
<div class="sign"><p>${T('Technician\'s signature', 'امضای تکنسین')}</p><p>${T('Received by', 'امضای تحویل‌گیرنده')}</p></div>
<footer><span>${esc(L(`${APP_NAME} ${version.value}`))}</span><span>${esc(L(id))}</span></footer>
<h2 class="specs">${T('Full specifications', 'مشخصات کامل')}</h2><div class="cols">${groups.map(block).join('')}</div></html>`;
}
