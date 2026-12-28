import { signal, computed } from './signal.js';

export const inv = signal(null);
export const live = signal(null);
export const jobs = signal({});
export const version = signal('');
export const route = signal('home');
export const guided = signal(false); // walking through the hands-on tests in order
// Kept outside the page, so that results survive if the browser is ever restarted.
const stored = (k, d) => { try { return JSON.parse(localStorage[k]) ?? d; } catch { return d; } };
export const manual = signal(stored('manual', {}));
// The interface is English first; Persian is one button away.
export const lang = signal(stored('lang', 'en'));
export const T = (en, fa) => lang.value === 'fa' ? fa : en;
export const TT = (en, fa) => ({ en, fa }); // kept in both languages, for results
export const tx = t => t[lang.value];
const words = f => new Proxy({}, { get: (_, k) => f()[k] });
const setLang = v => { localStorage.lang = JSON.stringify(v); document.documentElement.lang = v; document.documentElement.dir = v === 'fa' ? 'rtl' : 'ltr'; };
lang.subscribe(setLang); setLang(lang.value);
export const form = signal(stored('form', { tag: '', tech: '', note: '' }));
manual.subscribe(v => { localStorage.manual = JSON.stringify(v); });
form.subscribe(v => { localStorage.form = JSON.stringify(v); });

export const api = async (path, body) => {
  const r = await fetch('/api/' + path, body === undefined ? {} : { method: 'POST', body: JSON.stringify(body) });
  const j = await r.json();
  if (j && j.error && path !== 'wifi') throw new Error(tx(j.error));
  return j;
};
export const loadInventory = async fresh => { inv.value = await api('inventory' + (fresh ? '?fresh' : '')); };
export async function poll() {
  try {
    const d = await api('live');
    const was = jobs.value;
    live.value = d.live; jobs.value = d.jobs; version.value = d.version;
    // SMART numbers can change after a disk test.
    for (const k in d.jobs) if (/^(disk|smart|erase)/.test(k) && was[k]?.state === 'running' && d.jobs[k].state !== 'running') loadInventory(true);
  } catch { /* the service restarts by itself */ }
}

// Keeps "16 GB" and model names in reading order inside Persian text.
export const L = s => s == null || s === '' ? '' : '\u2066' + s + '\u2069';
export const gb = b => b >= 1e12 ? L((b / 1e12).toFixed(b % 1e12 < 5e10 ? 0 : 1) + ' TB') : L(Math.round(b / 1e9) + ' GB');
export const mb = m => L((m % 1024 === 0 ? m / 1024 : (m / 1024).toFixed(1)) + ' GB');
export const ghz = m => L((m / 1000).toFixed(1) + ' GHz');
export const clock = s => { s = Math.max(0, Math.round(s)); const h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60; return L((h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(s % 60).padStart(2, '0')); };
export const nf = n => L(Number(n).toLocaleString('en-US'));

export const WORD = words(() => ({ ok: T('Healthy', 'سالم'), watch: T('Needs a look', 'نیاز به بررسی'), bad: T('Faulty', 'خراب'), unknown: T('Not tested', 'تست نشده'), running: T('Testing', 'در حال تست'), queued: T('Waiting', 'در صف') }));
const note = both => ({ level: 'unknown', both, get text() { return tx(both); } });
const RANK = { unknown: 0, ok: 1, watch: 2, bad: 3 };

export const disksOf = i => i.disks.filter(d => d.kind !== 'usb' && !d.boot);
// Graphics chips that the stick can test. The others are checked by eye.
export const gpusOf = i => i.gpus.filter(g => g.testable);
const jobsOf = {
  gpu: i => gpusOf(i).map(g => 'gpu:' + g.slot),
  battery: i => i.batteries.map(b => 'battery:' + b.name),
  cpu: () => ['cpu:'], ram: () => ['ram:'],
  disk: i => disksOf(i).flatMap(d => ['disk:' + d.name, 'smart:' + d.name, ...(jobs.value['erase:' + d.name]?.verdict.level === 'bad' ? ['erase:' + d.name] : [])]),
};
const needed = { gpu: i => gpusOf(i).map(g => 'gpu:' + g.slot), cpu: () => ['cpu:'], ram: () => ['ram:'], disk: i => disksOf(i).map(d => 'disk:' + d.name) };
export const isHand = id => HANDS.includes(id) || id === 'gpu' && !gpusOf(inv.value).length;
export const HANDS = ['display', 'keyboard', 'pointer', 'sound', 'mic', 'camera', 'network', 'ports'];

export const NAMES = words(() => ({ battery: T('Battery', 'باتری'), cpu: T('Processor', 'پردازنده'), ram: T('Memory', 'رم'), gpu: T('Graphics', 'گرافیک'), disk: T('Storage', 'دیسک'), display: T('Display', 'نمایشگر'), keyboard: T('Keyboard', 'کیبورد'), pointer: T('Touchpad and mouse', 'تاچ‌پد و موس'), sound: T('Speakers', 'اسپیکر'), mic: T('Microphone', 'میکروفون'), camera: T('Camera', 'وبکم'), network: T('Network', 'شبکه'), ports: T('Ports', 'پورت‌ها') }));

// With several drives, joins each drive's messages into one that starts with its name.
const byDrive = (reasons, drives) => [...new Set(reasons.map(r => r.disk))].map(k => {
  const mine = reasons.filter(r => r.disk === k), d = drives.find(x => x.name === k), say = l => mine.map(r => r.both[l]).join(' ');
  const both = { en: `${d?.model || k}: ${say('en')}`, fa: `${L(d?.model || k)}: ${say('fa')}` };
  return { level: mine[0].level, both, get text() { return tx(both); } };
});

export const NO_BATTERY = TT('No battery was detected in this laptop. It is missing, disconnected or dead.', 'باتری در این لپ‌تاپ شناسایی نشد. باتری نیست، وصل نیست یا کاملاً خراب است.');

export const parts = computed(() => {
  const i = inv.value;
  if (!i) return [];
  const js = jobs.value, m = manual.value, bats = live.value?.batteries ?? i.batteries;
  const has = { battery: bats.length || i.system.laptop, gpu: i.gpus.length, camera: i.cameras.length || i.system.laptop, sound: true, mic: true };
  return ['battery', 'cpu', 'ram', 'gpu', 'disk', ...HANDS].filter(k => has[k] ?? true).map(id => {
    let level = 'unknown', reasons = [], busy = '';
    const take = (v, name) => { if (RANK[v.level] > RANK[level]) level = v.level; reasons.push(...v.reasons.map(both => ({ level: v.level, disk: name, both, get text() { return tx(both); } }))); };
    if (id === 'battery') { bats.forEach(b => take(b.verdict)); if (!bats.length) take({ level: 'watch', reasons: [NO_BATTERY] }); }
    if (id === 'ram') take(i.memory.verdict);
    if (id === 'disk') disksOf(i).forEach(d => take(d.verdict, d.name));
    for (const k of jobsOf[id]?.(i) ?? []) {
      const j = js[k];
      if (!j) continue;
      if (j.state === 'running') busy = 'running';
      else if (j.state === 'queued') busy ||= 'queued';
      else take(j.verdict, id === 'disk' && j.target);
    }
    if (m[id]) take({ level: m[id].result, reasons: [m[id].text] });
    if (id === 'gpu' && gpusOf(i).length) i.gpus.filter(g => !g.testable).forEach(g => reasons.push(note(TT(`${g.name} cannot be tested here; check it in Windows.`, `${L(g.name)} اینجا قابل تست نیست؛ در ویندوز امتحانش کنید.`))));
    if (id === 'camera' && !i.cameras.length && !m.camera) reasons.push(note(TT('No camera was detected.', 'وبکمی شناسایی نشد.')));
    const todo = (needed[id]?.(i) ?? []).some(k => !['done', 'failed'].includes(js[k]?.state));
    if (level === 'ok' && todo) level = 'unknown';
    if (id === 'disk' && !disksOf(i).length) { level = 'unknown'; reasons = [note(TT('No drive was found in this machine.', 'دیسکی روی این دستگاه پیدا نشد.'))]; }
    reasons.sort((a, b) => RANK[b.level] - RANK[a.level]);
    if (id === 'disk' && disksOf(i).length > 1) reasons = byDrive(reasons, disksOf(i));
    // A sample or a single pass is not the same as a full check, so it is named differently.
    const quick = level === 'ok' && (needed[id]?.(i) ?? []).some(k => js[k]?.mode !== 'full');
    return { id, name: NAMES[id], todo, level, reasons, busy, quick, show: busy || level, word: quick && !busy ? T('Passed quick test', 'قبول در تست سریع') : WORD[busy || level] };
  });
});

export const overall = computed(() => {
  const p = parts.value, n = l => p.filter(x => x.level === l);
  const bad = n('bad'), watch = n('watch'), left = p.filter(x => x.level === 'unknown' || x.todo && x.level === 'watch');
  const list = a => a.map(x => x.name).join(T(', ', '، '));
  // What a virtual machine reports about its hardware is made up, so no result counts.
  if (inv.value?.system.virtual) return { level: 'watch', title: T('This is a virtual machine', 'این یک ماشین مجازی است'), text: T('The hardware shown is simulated, so these results say nothing about a real machine.', 'سخت‌افزاری که نشان داده می‌شود شبیه‌سازی شده، پس این نتیجه‌ها درباره دستگاه واقعی چیزی نمی‌گویند.') };
  if (bad.length) return { level: 'bad', title: T('Not ready to hand over', 'این دستگاه آماده تحویل نیست'), text: T(`${list(bad)} ${bad.length > 1 ? 'have' : 'has'} a fault.`, `${list(bad)} مشکل دارد.`) };
  if (left.length) return { level: 'unknown', title: left.length === p.length ? T('This machine has not been tested yet', 'این دستگاه هنوز تست نشده') : T(`${left.length} ${left.length > 1 ? 'parts' : 'part'} still to test`, `${L(left.length)} بخش هنوز تست نشده`), text: watch.length ? T(`${list(watch)} ${watch.length > 1 ? 'need' : 'needs'} a look.`, `${list(watch)} نیاز به بررسی دارد.`) : left.length === p.length ? '' : list(left) };
  if (watch.length) return { level: 'watch', title: T('Usable, with some notes', 'قابل استفاده است، با چند نکته'), text: T(`${list(watch)} ${watch.length > 1 ? 'need' : 'needs'} a look.`, `${list(watch)} نیاز به بررسی دارد.`) };
  return { level: 'ok', title: T('Ready to hand over', 'این دستگاه آماده تحویل است'), text: p.some(x => x.quick) ? T('No fault was found. Some parts had only the quick test; the report says how much was checked.', 'خطایی پیدا نشد. بعضی بخش‌ها فقط تست سریع شدند؛ گزارش می‌گوید چه مقدار بررسی شده.') : T('Every part was fully tested and no fault was found.', 'همه بخش‌ها کامل تست شدند و خطایی پیدا نشد.') };
});

export const activeJob = computed(() => Object.values(jobs.value).find(j => j.state === 'running'));
export const start = list => api('start', list).then(poll);
export const stop = key => api('stop', { key: key ?? '' }).then(poll);
export const startAll = mode => start([
  { kind: 'cpu', target: '', mode }, { kind: 'ram', target: '', mode },
  ...gpusOf(inv.value).map(g => ({ kind: 'gpu', target: g.slot, mode })),
  ...disksOf(inv.value).flatMap(d => [{ kind: 'disk', target: d.name, mode }, ...(mode === 'full' ? [{ kind: 'smart', target: d.name, mode }] : [])]),
]);
// A result given without running the test is kept, but as a note and never as a pass.
const UNTESTED = TT('Marked as fine by the technician, but the test was not run here.', 'تکنسین آن را سالم اعلام کرد، ولی تست اینجا اجرا نشد.');
export function mark(id, result, text, tested = true) {
  const claimed = result === 'ok' && !tested;
  manual.value = { ...manual.value, [id]: claimed ? { result: 'watch', text: UNTESTED, claimed } : { result, text } };
  if (guided.value) nextHand(id);
}
export function nextHand(from) {
  const ids = parts.value.map(p => p.id).filter(isHand);
  const next = ids.slice(ids.indexOf(from) + 1)[0];
  if (next) route.value = next; else { guided.value = false; route.value = 'report'; }
}

// The browser's own shortcuts would open a window over the app or close it.
export const guardKeys = w => w.addEventListener('keydown', e => {
  const typing = e.target.matches?.('input,textarea') && e.ctrlKey && !e.altKey && /^Key[ACVXZ]$/.test(e.code);
  if (!typing && (e.ctrlKey || e.altKey || e.metaKey || /^(F\d+|Browser.*)$/.test(e.code))) e.preventDefault();
}, true);
export const CLOCK = () => T('Wrong date; the clock battery may be empty', 'تاریخ اشتباه است؛ شاید باتری ساعت مادربرد خالی باشد');
