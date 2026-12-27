import { inv, live, jobs, parts, overall, form, manual, version, L, gb, mb, WORD, disksOf, T, tx, lang } from './lib.jsx';
const esc = s => String(s ?? '').replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
const plain = s => String(s ?? '').replace(/[\u2066\u2069]/g, '');
const batteries = () => live.value?.batteries ?? inv.value.batteries;
const now = () => live.value?.clock?.replace('T', ' ').slice(0, 16) ?? '';
const longDate = () => { try { return new Intl.DateTimeFormat(T('en-GB', 'fa-IR-u-nu-latn'), { dateStyle: 'long' }).format(new Date(live.value.clock)); } catch { return ''; } };

export const reportData = () => ({ app: APP_NAME, version: version.value, date: now(), form: form.value, overall: overall.value, parts: parts.value.map(p => ({ id: p.id, level: p.level, reasons: p.reasons.map(r => r.both) })), inventory: { ...inv.value, batteries: batteries() }, tests: Object.fromEntries(Object.entries(jobs.value).map(([k, { cells, samples, ...j }]) => [k, j])), manual: manual.value });
export function reportRow() {
  const i = inv.value, s = i.system, b = batteries()[0], f = form.value;
  return [f.tag, f.tech, s.vendor, s.product, s.serial, i.cpu.model, plain(mb(i.memory.totalMB)).replace(' GB', ''), disksOf(i).map(d => plain(gb(d.bytes)) + ' ' + d.model).join(' + '), b?.health != null ? String(Math.round(b.health)) : '', b?.cycles ? String(b.cycles) : '', { ok: 'Ready', watch: 'Usable with notes', bad: 'Not ready', unknown: 'Not fully tested' }[overall.value.level], [...parts.value.filter(p => p.level === 'bad' || p.level === 'watch').flatMap(p => p.reasons.filter(r => r.level === p.level).map(r => r.both.en)), f.note].filter(Boolean).join(' ')].map(plain);
}
export function reportHTML() {
  const i = inv.value, s = i.system, o = overall.value, f = form.value;
  const color = { ok: '#1C8353', watch: '#B8520F', bad: '#B3281C', unknown: '#5A6F84' };
  const info = [[T('Model', 'مدل'), L(`${s.vendor} ${s.product}`)], [T('Serial number', 'سریال'), L(s.serial || '?')], [T('Asset tag', 'کد اموال'), f.tag], [T('Technician', 'تکنسین'), f.tech], [T('Processor', 'پردازنده'), L(i.cpu.model)], [T('Memory', 'رم'), mb(i.memory.totalMB)], ...disksOf(i).map(d => [T('Storage', 'دیسک'), `${gb(d.bytes)} ${L(d.model)}`]), ...batteries().map(b => [T('Battery', 'باتری'), T(`${b.health != null ? Math.round(b.health) + '% of original capacity' : 'Unknown'}${b.cycles ? `, ${b.cycles} cycles` : ''}`, `${b.health != null ? L(Math.round(b.health) + '%') + ' ظرفیت روز اول' : 'نامشخص'}${b.cycles ? `، ${L(b.cycles)} سایکل` : ''}`)]), [T('Graphics', 'گرافیک'), L(i.gpus.map(g => g.name).join(', '))], [L('BIOS'), L(s.bios)], [T('Note', 'توضیح'), f.note]].filter(r => r[1]);
  return `<!doctype html><html lang="${lang.value}" dir="${T('ltr', 'rtl')}"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>${esc(plain(`${s.product} ${s.serial}`))}</title>
<style>@page{size:A4;margin:14mm}body{font:15px/1.75 'Segoe UI',Vazirmatn,Tahoma,sans-serif;color:#0F2438;max-width:760px;margin:32px auto;padding:0 20px}header{background:#17457A;color:#fff;padding:22px 26px;border-radius:14px;-webkit-print-color-adjust:exact;print-color-adjust:exact}h1{margin:0;font-size:25px}header p{margin:4px 0 0;opacity:.85}h2{font-size:17px;margin:26px 0 6px}table{width:100%;border-collapse:collapse}td,th{text-align:start;vertical-align:top;padding:7px 4px;border-bottom:1px solid #D5DEE7;font-weight:400}th{color:#5A6F84;width:130px}td.s{width:110px;font-weight:700}tr{break-inside:avoid}</style>
<header><h1>${esc(o.title)}</h1><p>${esc(o.text)}</p><p>${esc(longDate())}, ${esc(L(now()))}</p></header>
<h2>${T('Machine', 'دستگاه')}</h2><table>${info.map(([k, v]) => `<tr><th>${esc(k)}</th><td>${esc(v)}</td></tr>`).join('')}</table>
<h2>${T('Results', 'نتیجه بخش‌ها')}</h2><table>${parts.value.map(p => `<tr><th>${esc(p.name)}</th><td class="s" style="color:${color[p.level]}">${WORD[p.level]}</td><td>${esc(p.reasons.map(r => r.text).join(' '))}</td></tr>`).join('')}</table></html>`;
}
