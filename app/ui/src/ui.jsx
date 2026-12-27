import { toChildArray, Fragment } from 'preact';
import { manual, mark, guided, nextHand, T } from './lib.jsx';

// Three plates of the exploded machine, the middle one lit: the app's mark.
export const Logo = () => <svg class="logo" viewBox="0 0 32 32" aria-hidden="true"><path d="M16 15.5l13 6-13 6-13-6z" fill="#1F5590" /><path d="M16 9.8l13 6-13 6-13-6z" fill="#FFD63D" stroke="#fff" stroke-width="1.2" stroke-linejoin="round" /><path d="M16 4l13 6-13 6-13-6z" fill="#8FB4DA" stroke="#fff" stroke-width="1.2" stroke-linejoin="round" /></svg>;
export function Icon({ s }) {
  const d = { ok: 'M5 10.5l3.2 3.2L15 7', bad: 'M6.5 6.5l7 7m0-7l-7 7', watch: 'M10 5.2v5.6m0 3.4v.1' }[s];
  return <svg class={'icon ' + s} viewBox="0 0 20 20" aria-hidden="true"><circle cx="10" cy="10" r="8.5" />{s === 'running' && <path class="spin" d="M10 1.5a8.5 8.5 0 0 1 8.5 8.5" />}{d && <path d={d} />}</svg>;
}
export const Section = ({ title, children }) => <section class="block"><h2>{title}</h2>{children}</section>;
export function Specs({ title, rows }) {
  rows = rows.filter(r => r[1] !== '' && r[1] !== false && r[1] != null);
  return rows.length ? <section class="specs"><h2>{title}</h2><dl>{rows.map(([k, v, bad]) => <div class={bad ? 'bad' : ''}><dt>{k}</dt><dd>{v}</dd></div>)}</dl></section> : null;
}
export function Result({ id, ready, ok, bad, okText, badText }) {
  const m = manual.value[id], t = x => typeof x === 'function' ? x() : x;
  return <section class={'result' + (ready ? ' ready' : '')}><h2>{T('Record the result', 'نتیجه را ثبت کنید')}</h2>
    <div class="row">
      <button class={'pass' + (m?.result === 'ok' || m?.claimed ? ' on' : '')} aria-pressed={m?.result === 'ok' || !!m?.claimed} onClick={() => mark(id, 'ok', t(okText), !!ready)}><Icon s="ok" />{ok}</button>
      <button class={'fail' + (m?.result === 'bad' ? ' on' : '')} aria-pressed={m?.result === 'bad'} onClick={() => mark(id, 'bad', t(badText))}><Icon s="bad" />{bad}</button>
      {guided.value && <button class="quiet" onClick={() => nextHand(id)}>{T('Skip this test', 'رد کردن این تست')}</button>}
    </div>{!ready && <p class="muted early">{T('Not enough of this test has been done yet. If you mark it as fine now, the report will say so.', 'هنوز به اندازه کافی تست نشده. اگر الان سالم ثبت کنید، گزارش همین را می‌نویسد.')}</p>}</section>;
}

// Puts reference tables beside the work area instead of under it.
export function Split({ children }) {
  const flat = c => toChildArray(c).flatMap(x => x?.type === Fragment ? flat(x.props.children) : [x]);
  const all = flat(children), side = all.filter(c => c.type === Specs), used = side.some(c => c.props.rows.some(r => r[1] !== '' && r[1] !== false && r[1] != null));
  return <div class={used ? 'split' : 'split single'}><div>{all.filter(c => c.type !== Specs)}</div>{used && <aside>{side}</aside>}</div>;
}
