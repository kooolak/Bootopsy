// Hands-on tests: the person looks, presses or listens and records the result.
import { useEffect, useRef, useState } from 'preact/hooks';
import { api, inv, live, manual, mark, guided, nextHand, loadInventory, poll, L, T, TT, tx } from './lib.jsx';
import { Result, Specs, Section, Icon, Split } from './ui.jsx';

/* ---------- display ---------- */
const FIELDS = () => [['#fff', T('White: look for dark dots and stains', 'سفید: دنبال نقطه تیره یا لکه بگردید')], ['#000', T('Black: look for bright dots and light bleed', 'سیاه: دنبال نقطه روشن و نشت نور بگردید')], ['#f00', T('Red', 'قرمز')], ['#0f0', T('Green', 'سبز')], ['#00f', T('Blue', 'آبی')], ['linear-gradient(90deg,#000,#fff)', T('Grey ramp: should be smooth, with no steps', 'طیف خاکستری: باید یکدست و بدون پله باشد')], ['repeating-linear-gradient(0deg,#fff 0 1px,#0000 1px 4vmin),repeating-linear-gradient(90deg,#fff 0 1px,#000 1px 4vmin)', T('Grid: lines should be straight and unbroken', 'شبکه: خط‌ها باید صاف و کامل باشند')]];
export function DisplayTest() {
  const [n, setN] = useState(-1), [seen, setSeen] = useState(false), far = useRef(0), i = inv.value;
  far.current = Math.max(far.current, n + 1);
  const go = d => setN(v => { const x = v + d; if (x >= FIELDS().length) { setSeen(true); return -1; } return Math.max(x, 0); });
  useEffect(() => {
    if (n < 0) return;
    const f = e => { e.preventDefault(); if (e.key === 'Escape') { setSeen(far.current >= FIELDS().length); setN(-1); } else go(['ArrowRight', 'Backspace'].includes(e.key) ? -1 : 1); };
    addEventListener('keydown', f); return () => removeEventListener('keydown', f);
  }, [n < 0]);
  return <Split>
    {n >= 0 && <div class="fill" style={{ background: FIELDS()[n][0] }} onClick={() => go(1)}><p key={n}>{FIELDS()[n][1]}<small>{T(<>Click or press Space for the next one, {L('Esc')} to finish</>, <>کلیک یا فاصله: بعدی، {L('Esc')}: پایان</>)}</small></p></div>}
    <Section title={T('Dead pixels, stains and light bleed', 'پیکسل سوخته، لکه و نشت نور')}>
      <p>{T('Seven solid colours fill the screen, one at a time. Look over the whole screen on each.', 'هفت صفحه رنگی تمام‌صفحه نشان داده می‌شود. در هر رنگ به کل صفحه نگاه کنید.')}</p>
      <button class="primary" onClick={() => setN(0)}>{seen ? T('Show the colours again', 'نمایش دوباره رنگ‌ها') : T('Show the colours', 'نمایش رنگ‌ها')}</button>
    </Section>
    <Result id="display" ready={seen} ok={T('Display is fine', 'نمایشگر سالم است')} bad={T('Has dead pixels or stains', 'لکه یا پیکسل سوخته دارد')} okText={TT('No dead pixels or stains.', 'صفحه بدون پیکسل سوخته و لکه است.')} badText={TT('The display has dead pixels, stains or light bleed.', 'نمایشگر پیکسل سوخته، لکه یا نشت نور دارد.')} />
    {i.displays.map(d => <Specs title={d.internal ? T('Built-in display', 'نمایشگر داخلی') : T(`Display ${d.connector}`, `نمایشگر ${L(d.connector)}`)} rows={[[T('Model', 'مدل'), L(d.name || '?')], [T('Resolution', 'رزولوشن'), L(d.mode)], [T('Size', 'اندازه'), d.inches ? L(d.inches + '″') : ''], [T('Year made', 'سال ساخت'), d.year ? L(d.year) : '']]} />)}
    <Specs title={T('Graphics', 'کارت گرافیک')} rows={i.gpus.map((g, k) => [i.gpus.length > 1 ? T(`Graphics ${k + 1}`, `گرافیک ${L(k + 1)}`) : T('Model', 'مدل'), L(g.name)])} />
  </Split>;
}

/* ---------- keyboard ---------- */
const row = s => s.split(' ').map(t => { const [code, label, w] = t.split('|'); return { code, label: label ?? code.replace(/^Key|^Digit/, ''), w: +(w || 1) }; });
const ROWS = [
  row('Escape|Esc F1 F2 F3 F4 F5 F6 F7 F8 F9 F10 F11 F12 Delete|Del|1.5'),
  row('Backquote|` Digit1 Digit2 Digit3 Digit4 Digit5 Digit6 Digit7 Digit8 Digit9 Digit0 Minus|- Equal|= Backspace|⌫|1.5'),
  row('Tab|Tab|1.4 KeyQ KeyW KeyE KeyR KeyT KeyY KeyU KeyI KeyO KeyP BracketLeft|[ BracketRight|] Backslash|\\|1.1'),
  row('CapsLock|Caps|1.7 KeyA KeyS KeyD KeyF KeyG KeyH KeyJ KeyK KeyL Semicolon|; Quote|\' Enter|Enter|1.8'),
  row('ShiftLeft|Shift|2.2 KeyZ KeyX KeyC KeyV KeyB KeyN KeyM Comma|, Period|. Slash|/ ShiftRight|Shift|2.3'),
  row('ControlLeft|Ctrl|1.2 MetaLeft|Win|1.1 AltLeft|Alt|1.1 Space||5.2 AltRight|Alt|1.1 ControlRight|Ctrl|1.2 ArrowLeft|◂|0.9 ArrowUp|▴|0.9 ArrowDown|▾|0.9 ArrowRight|▸|0.9'),
];
// [code, label, grid area: row / column / row span / column span]
const PAD = [['NumLock', 'Num', '1/1'], ['NumpadDivide', '/', '1/2'], ['NumpadMultiply', '*', '1/3'], ['NumpadSubtract', '-', '1/4'],
  ['Numpad7', '7', '2/1'], ['Numpad8', '8', '2/2'], ['Numpad9', '9', '2/3'], ['NumpadAdd', '+', '2/4/span 2'],
  ['Numpad4', '4', '3/1'], ['Numpad5', '5', '3/2'], ['Numpad6', '6', '3/3'],
  ['Numpad1', '1', '4/1'], ['Numpad2', '2', '4/2'], ['Numpad3', '3', '4/3'], ['NumpadEnter', 'Enter', '4/4/span 2'],
  ['Numpad0', '0', '5/1/auto/span 2'], ['NumpadDecimal', '.', '5/3']].map(([code, label, area]) => ({ code, label, area }));
// Not every keyboard has these, so they light up but never count as missing.
const EXTRA = row('Insert|Ins PrintScreen|PrtSc ScrollLock|ScrLk Pause Home End PageUp|PgUp PageDown|PgDn ContextMenu|Menu IntlBackslash|ISO\u00a0\\ AudioVolumeMute|Mute AudioVolumeDown|Vol\u2212 AudioVolumeUp|Vol+ MediaPlayPause|Play MediaStop|Stop MediaTrackPrevious|Prev MediaTrackNext|Next BrightnessDown|Light\u2212 BrightnessUp|Light+');
const NAMED = new Set([...ROWS.flat(), ...PAD, ...EXTRA].map(k => k.code));
export function KeyboardTest() {
  const [hit, setHit] = useState({}), [down, setDown] = useState({}), [double, setDouble] = useState([]), last = useRef({});
  const [esc, setEsc] = useState(false), i = inv.value;
  // 15-inch laptops and desktop keyboards usually have a number pad.
  const [pad, setPad] = useState(() => !i.system.laptop || i.displays.some(d => d.internal && d.inches >= 15));
  const must = [...ROWS.flat(), ...(pad ? PAD : [])];
  useEffect(() => {
    navigator.keyboard?.lock?.().catch(() => {});
    let timer;
    const on = e => {
      if (e.target.matches?.('input,textarea')) return;
      e.preventDefault(); e.stopPropagation();
      const t = e.timeStamp, c = e.code || e.key; // when it was pressed, not when a busy machine got to it
      if (c === 'Escape' && !e.repeat) timer = setTimeout(() => { setEsc(true); document.querySelector('.result button')?.focus(); }, 1500);
      if (e.repeat || !c) return;
      // The same key again within 45 ms of its release is a bouncing switch, not a person.
      if (last.current[c] && t - last.current[c] < 45) setDouble(d => d.includes(c) ? d : [...d, c]);
      if (/^Num/.test(c)) setPad(true);
      setHit(h => ({ ...h, [c]: 1 })); setDown(d => ({ ...d, [c]: 1 }));
    };
    // Print Screen only reports its release on some machines.
    const off = e => { if (e.target.matches?.('input,textarea')) return; e.preventDefault(); clearTimeout(timer); setHit(h => h[e.code] ? h : { ...h, [e.code || e.key]: 1 }); last.current[e.code] = e.timeStamp; setDown(d => ({ ...d, [e.code]: 0 })); };
    if (!esc) { addEventListener('keydown', on, true); addEventListener('keyup', off, true); }
    return () => { removeEventListener('keydown', on, true); removeEventListener('keyup', off, true); clearTimeout(timer); };
  }, [esc]);
  const n = must.filter(k => hit[k.code]).length, extra = Object.keys(hit).filter(c => c && !NAMED.has(c));
  const missing = () => must.filter(k => !hit[k.code]).map(k => (k.area ? 'Num ' : '') + (k.label || 'Space')).join('  ');
  const Key = ({ k }) => <kbd style={k.area ? { gridArea: k.area } : { flexGrow: k.w }} class={(hit[k.code] ? 'hit ' : '') + (down[k.code] ? 'down ' : '') + (double.includes(k.code) ? 'double' : '')}>{k.label}</kbd>;
  return <Split>
    <Section title={n === must.length ? T('Every key works', 'همه کلیدها کار کردند') : T(`${n} of ${must.length} keys pressed`, `${L(n)} کلید از ${L(must.length)} زده شد`)}>
      <p>{T(<>Press every key once. A key that does not light up is not working. {L('Fn')} and some shortcut keys cannot be detected.</>, <>همه کلیدها را یکی‌یکی بزنید. کلیدی که رنگ نگیرد کار نمی‌کند. {L('Fn')} و بعضی کلیدهای میانبر قابل تشخیص نیستند.</>)}</p>
      <div class="board" dir="ltr">
        <div class="keys">{ROWS.map(r => <div>{r.map(k => <Key k={k} />)}</div>)}</div>
        {pad && <div class="numpad">{PAD.map(k => <Key k={k} />)}</div>}
      </div>
      <button class="link" onClick={e => { setPad(!pad); e.currentTarget.blur(); }}>{pad ? T('This keyboard has no number pad', 'این کیبورد بخش عددی ندارد') : T('This keyboard has a number pad', 'این کیبورد بخش عددی دارد')}</button>
      <h3>{T('Extra keys, if this keyboard has them', 'کلیدهای اضافه، اگر این کیبورد دارد')}</h3>
      <div class="extras" dir="ltr">{EXTRA.map(k => <Key k={k} />)}</div>
      {extra.length > 0 && <p>{T(<>Other keys: {L(extra.join('  '))}</>, <>کلیدهای دیگر: {L(extra.join('  '))}</>)}</p>}
      {double.length > 0 && <p class="warn">{T(<>Registered twice on one press: {L(double.map(d => d.replace(/^Key|^Digit/, '')).join('  '))}</>, <>با یک فشار، دو بار ثبت شد: {L(double.map(d => d.replace(/^Key|^Digit/, '')).join('  '))}</>)}</p>}
      <p class="muted">{esc ? T('The test is paused and the keyboard works normally again.', 'تست متوقف شد و کیبورد به حالت عادی برگشت.') : T(`Keys are only tested on this screen. Use the mouse to carry on, or hold ${L('Esc')} for two seconds.`, `در این صفحه کلیدها فقط تست می‌شوند. برای ادامه از موس استفاده کنید یا ${L('Esc')} را دو ثانیه نگه دارید.`)}</p>
    </Section>
    <Result id="keyboard" ready={n >= must.length * .9} ok={T('All keys work', 'همه کلیدها کار می‌کنند')} bad={T('Has faulty keys', 'کلید خراب دارد')} okText={TT(`The keyboard works; ${n} of ${must.length} keys were pressed${n < must.length ? `, all but ${missing()}` : ''}.`, `کیبورد سالم است؛ ${L(n)} کلید از ${L(must.length)} زده شد${n < must.length ? `، به جز ${L(missing())}` : ''}.`)}
      badText={() => { return n < must.length && must.length - n <= 15 ? TT(`These keys did not respond: ${missing()}`, `این کلیدها کار نکردند: ${L(missing())}`) : TT('The keyboard has faulty keys.', 'کیبورد کلید خراب دارد.'); }} />
  </Split>;
}

/* ---------- pointer ---------- */
const GX = 16, GY = 7;
export function PointerTest() {
  const [cells, setCells] = useState(() => new Uint8Array(GX * GY)), [b, setB] = useState({}), i = inv.value;
  const move = e => {
    const r = e.currentTarget.getBoundingClientRect(), evs = e.getCoalescedEvents?.() ?? [e];
    setCells(c => { const n = c.slice(); for (const v of evs) { const x = Math.floor((v.clientX - r.left) / r.width * GX), y = Math.floor((v.clientY - r.top) / r.height * GY); if (x >= 0 && y >= 0 && x < GX && y < GY) n[y * GX + x] = 1; } return n; });
    if (e.pointerType === 'touch') setB(v => v.touch ? v : { ...v, touch: 1 });
  };
  const on = k => setB(v => ({ ...v, [k]: 1 }));
  const done = cells.reduce((a, c) => a + c, 0), pct = Math.round(done / cells.length * 100);
  const list = [['left', TT('Left click', 'کلیک چپ')], ['right', TT('Right click', 'کلیک راست')], ['scroll', TT('Scroll', 'اسکرول')], ['middle', TT('Middle click', 'کلیک وسط')], ...(i.touch ? [['touch', TT('Touchscreen', 'لمس صفحه')]] : [])];
  const checks = l => list.filter(([k]) => b[k]).map(([, t]) => t[l].toLowerCase()).join(l === 'fa' ? '، ' : ', ');
  return <Split>
    <Section title={pct === 100 ? T('The whole area is covered', 'همه ناحیه‌ها پر شد') : T(`${pct}% of the area covered`, `${L(pct + '%')} از صفحه پر شده`)}>
      <p>{T('Move the pointer over every square, then try both clicks and two-finger scrolling.', 'نشانگر را روی همه خانه‌ها ببرید، بعد هر دو کلیک و اسکرول دوانگشتی را امتحان کنید.')}</p>
      <div class="pad" onPointerMove={move} onPointerDown={e => { move(e); if (e.pointerType !== 'touch') on(['left', 'middle', 'right'][e.button]); }} onWheel={() => on('scroll')} style={{ gridTemplateColumns: `repeat(${GX},1fr)` }}>{[...cells].map(c => <i class={c ? 'on' : ''} />)}</div>
      <ul class="checks">{list.map(([k, t]) => <li class={b[k] ? 'on' : ''}><Icon s={b[k] ? 'ok' : 'unknown'} />{tx(t)}</li>)}</ul>
    </Section>
    <Result id="pointer" ready={pct > 50 && b.left && b.right} ok={T('Works well', 'درست کار می‌کند')} bad={T('Has a problem', 'مشکل دارد')} okText={TT(`Works: movement over ${pct}% of the area, ${checks('en')}.`, `کار می‌کند: حرکت روی ${L(pct + '%')} صفحه، ${checks('fa')}.`)} badText={TT('The touchpad or mouse does not work properly.', 'تاچ‌پد یا موس درست کار نمی‌کند.')} />
  </Split>;
}

/* ---------- sound and microphone ---------- */
function useAudio() {
  const [a, setA] = useState(null), [out, setOut] = useState(''), [inp, setIn] = useState('');
  useEffect(() => { api('audio').then(d => { setA(d); setOut(d.out[0]?.dev ?? ''); setIn(d.in[0]?.dev ?? ''); }); }, []);
  return { a, out, setOut, inp, setIn };
}
const Pick = ({ label, list, value, set }) => list.length > 1 ? <label class="pick">{label}<select value={value} onChange={e => set(e.target.value)}>{list.map(d => <option value={d.dev}>{d.name}</option>)}</select></label> : null;
export function SoundTest() {
  const { a, out, setOut } = useAudio(), [on, setOn] = useState(''), [err, setErr] = useState(''), [heard, setHeard] = useState({});
  const play = async side => { setOn(side); setErr(''); try { await api('tone', { dev: out, side }); setHeard(h => ({ ...h, [side]: 1 })); } catch (e) { setErr(T(`Could not play sound. Choose another output. (${e.message})`, `صدا پخش نشد. خروجی دیگری را انتخاب کنید. (${L(e.message)})`)); } setOn(''); };
  return <Split>
    <Section title={T('Play sound from each speaker', 'پخش صدا از هر اسپیکر')}>
      {a && !a.out.length ? <p class="warn">{T('No sound card was detected. Check this machine\'s speakers in Windows.', 'کارت صدایی شناسایی نشد. اسپیکر این دستگاه را در ویندوز امتحان کنید.')}</p> : <>
        <p>{T('Each side should come only from the speaker on that side. The low-to-high sweep brings out buzzing and rattling.', 'هر سمت باید فقط از اسپیکر همان سمت شنیده شود. صدای بم تا زیر، خش‌خش و لرزش اسپیکر را مشخص می‌کند.')}</p>
        <div class="speakers" dir="ltr">{[['left', T('Left', 'چپ')], ['sweep', T('Low to high, both sides', 'بم تا زیر، هر دو سمت')], ['right', T('Right', 'راست')]].map(([k, t]) => <button disabled={!!on || !out} class={(on === k ? 'playing ' : '') + (heard[k] ? 'heard' : '')} onClick={() => play(k)}><Speaker on={on === k} wide={k === 'sweep'} /><span dir="auto">{t}</span></button>)}</div>
        <Pick label={T('Sound output', 'خروجی صدا')} list={a?.out ?? []} value={out} set={setOut} />{err && <p class="warn">{err}</p>}</>}
    </Section>
    <Result id="sound" ready={heard.left && heard.right} ok={T('Both speakers are fine', 'هر دو اسپیکر سالم است')} bad={T('Sound has a problem', 'صدا مشکل دارد')} okText={TT('Both speakers sound clean.', 'هر دو اسپیکر صدای صاف دارند.')} badText={TT('A speaker is silent or distorted.', 'اسپیکر صدا ندارد یا خش دارد.')} />
    <Specs title={T('Sound card', 'کارت صدا')} rows={inv.value.audio.map(n => [T('Model', 'مدل'), L(n)])} />
  </Split>;
}
const Speaker = ({ on, wide }) => <svg viewBox="0 0 64 40" class={on ? 'on' : ''}>{(wide ? [18, 46] : [32]).map(x => <g><circle cx={x} cy="20" r="12" /><circle cx={x} cy="20" r="4.5" class="c" /></g>)}</svg>;
export function MicTest() {
  const { a, out, setOut, inp, setIn } = useAudio(), [busy, setBusy] = useState(false), [res, setRes] = useState(null), [err, setErr] = useState(''), [bars, setBars] = useState([]);
  const rec = async () => {
    setBusy(true); setErr(''); setRes(null); setBars([]);
    const t = setInterval(async () => { const d = await api('live'); setBars(b => [...b, d.live.micLevel].slice(-60)); }, 120);
    try { setRes((await api('mic', { in: inp, out })).peak); } catch (e) { setErr(T(`Could not record. Choose another input. (${e.message})`, `ضبط نشد. ورودی دیگری را انتخاب کنید. (${L(e.message)})`)); }
    clearInterval(t); setBusy(false);
  };
  return <Split>
    <Section title={T('Record and play back', 'ضبط و پخش صدا')}>
      {a && !a.in.length ? <p class="warn">{T('No microphone was detected. Check this machine\'s microphone in Windows.', 'میکروفونی شناسایی نشد. میکروفون این دستگاه را در ویندوز امتحان کنید.')}</p> : <>
        <p>{T('Press the button and talk for 4 seconds. The recording then plays back.', 'دکمه را بزنید و 4 ثانیه حرف بزنید. بعد صدای ضبط‌شده پخش می‌شود.')}</p>
        <div class="wave" dir="ltr">{Array.from({ length: 60 }, (_, k) => <i style={{ height: 4 + (bars[k] ?? 0) * 96 + '%' }} />)}</div>
        <button class="primary" disabled={busy || !inp} onClick={rec}>{busy ? T('Recording and playing back', 'در حال ضبط و پخش') : T('Record', 'ضبط صدا')}</button>
        {res != null && <p class={res < 0.25 ? 'warn' : ''}>{res < 0.25 ? T('Almost nothing was recorded. The microphone is muted or faulty.', 'تقریباً صدایی ضبط نشد. میکروفون خاموش یا خراب است.') : T('The microphone picked up sound. If the playback was clear, it is fine.', 'میکروفون صدا را گرفت. اگر پخش آن واضح بود، سالم است.')}</p>}
        <Pick label={T('Sound input', 'ورودی صدا')} list={a?.in ?? []} value={inp} set={setIn} /><Pick label={T('Sound output', 'خروجی صدا')} list={a?.out ?? []} value={out} set={setOut} />{err && <p class="warn">{err}</p>}</>}
    </Section>
    <Result id="mic" ready={res >= 0.25} ok={T('My voice was clear', 'صدایم واضح بود')} bad={T('Microphone has a problem', 'میکروفون مشکل دارد')} okText={TT('The microphone recorded clearly.', 'میکروفون صدا را واضح ضبط کرد.')} badText={TT('The microphone recorded nothing, or not clearly.', 'میکروفون صدا را ضبط نکرد یا واضح نبود.')} />
  </Split>;
}

/* ---------- camera ---------- */
export function CameraTest() {
  const v = useRef(), [st, setSt] = useState('wait'), [info, setInfo] = useState('');
  useEffect(() => {
    let s, gone = false;
    navigator.mediaDevices?.getUserMedia({ video: { width: { ideal: 1920 }, height: { ideal: 1080 } } }).then(x => {
      s = x; if (gone) return s.getTracks().forEach(t => t.stop());
      v.current.srcObject = s; const q = s.getVideoTracks()[0].getSettings(); setInfo(L(`${q.width}×${q.height}`)); setSt('on');
    }).catch(() => setSt('none'));
    return () => { gone = true; s?.getTracks().forEach(t => t.stop()); };
  }, []);
  return <Split>
    <Section title={st === 'on' ? T('Live camera picture', 'تصویر زنده وبکم') : st === 'none' ? T('No picture from the camera', 'تصویری از وبکم نرسید') : T('Turning the camera on', 'در حال روشن کردن وبکم')}>
      {st === 'none' && <p class="warn">{T('Check the camera switch or shutter. The camera of some newer Intel laptops only works with its Windows driver, so try it in Windows before calling it faulty.', 'کلید یا درپوش وبکم را چک کنید. وبکم بعضی لپ‌تاپ‌های جدید اینتل فقط با درایور ویندوز کار می‌کند، پس قبل از خراب اعلام کردن، در ویندوز هم امتحان کنید.')}</p>}
      <video ref={v} autoplay muted playsInline class={'cam ' + st} />{info && <p class="muted">{T('Picture size ', 'رزولوشن تصویر')} {info}</p>}
    </Section>
    <Result id="camera" ready={st === 'on'} ok={T('The picture is clear', 'تصویر واضح است')} bad={T('Camera has a problem', 'وبکم مشکل دارد')} okText={TT('The camera picture is clear.', 'تصویر وبکم واضح است.')} badText={TT('The camera gives no picture or a bad one.', 'وبکم تصویر ندارد یا تصویر آن خراب است.')} />
    <Specs title={T('Camera', 'وبکم')} rows={inv.value.cameras.map(c => [T('Model', 'مدل'), L(c)])} />
  </Split>;
}

/* ---------- network ---------- */
const join = a => a.length ? { en: a.map(t => t.en).join(' '), fa: a.map(t => t.fa).join(' ') } : null;
export function NetworkTest() {
  const [w, setW] = useState(null), [busy, setBusy] = useState(false), nics = live.value?.nics ?? inv.value.nics;
  const wifi = nics.filter(n => n.kind === 'wifi'), lan = nics.filter(n => n.kind === 'ethernet');
  const scan = async () => { setBusy(true); try { setW(await api('wifi')); } finally { setBusy(false); } };
  useEffect(() => { if (wifi.length) scan(); }, []);
  return <Split>
    {wifi.length > 0 && <Section title={busy ? T('Looking for Wi-Fi networks', 'در حال جستجوی شبکه‌های وای‌فای') : w?.count ? T(`Wi-Fi found ${w.count} ${w.count > 1 ? 'networks' : 'network'}`, `وای‌فای ${L(w.count)} شبکه پیدا کرد`) : T('Wi-Fi found no networks', 'وای‌فای شبکه‌ای پیدا نکرد')}>
      {w && !busy && (w.count ? <><Signal dbm={w.best} /><p>{w.best < -75 ? T('The signal is weak. If the access point is close, check the antenna leads on the card.', 'سیگنال ضعیف است. اگر مودم نزدیک است، اتصال آنتن کارت را چک کنید.') : T('The Wi-Fi card and antenna work.', 'کارت وای‌فای و آنتن کار می‌کنند.')} {w.has5g ? T('A 5 GHz network was seen too.', `شبکه ${L('5 GHz')} هم دیده شد.`) : ''}</p></> : <p class="warn">{tx(w.error)}</p>)}
      <button onClick={scan} disabled={busy}>{T('Search again', 'جستجوی دوباره')}</button>
    </Section>}
    {lan.length > 0 && <Section title={lan.some(n => n.link) ? T('Network cable connected', 'کابل شبکه وصل است') : T('Try the network port', 'پورت شبکه را امتحان کنید')}>
      {lan.map(n => <p>{n.link ? n.speed <= 0 ? T('Connected.', 'وصل است.') : <>{T(<>Link speed {L((n.speed >= 1000 ? n.speed / 1000 + ' Gbps' : n.speed + ' Mbps'))}</>, <>سرعت لینک {L((n.speed >= 1000 ? n.speed / 1000 + ' Gbps' : n.speed + ' Mbps'))}</>)}{n.speed < 1000 ? T('. That is below gigabit; check the cable or port.', '. کمتر از گیگابیت است؛ کابل یا پورت را چک کنید.') : ''}</> : T('Plug in a network cable to see the link speed.', 'کابل شبکه را وصل کنید تا سرعت لینک نشان داده شود.')}</p>)}
    </Section>}
    {!nics.length && <Section title={T('No network card was found', 'کارت شبکه‌ای پیدا نشد')}><p class="warn">{T('This machine\'s network card was not detected. Try it in Windows too.', 'کارت شبکه این دستگاه شناسایی نشد. در ویندوز هم امتحان کنید.')}</p></Section>}
    <Result id="network" ready={w?.count > 0 || lan.some(n => n.link)} ok={T('Network is fine', 'شبکه سالم است')} bad={T('Network has a problem', 'شبکه مشکل دارد')} okText={join([w?.count ? TT('Wi-Fi works.', 'وای‌فای کار می‌کند.') : '', lan.some(n => n.link) ? TT('The network port works.', 'پورت شبکه کار می‌کند.') : ''].filter(Boolean)) || TT('Network confirmed.', 'شبکه تأیید شد.')} badText={TT('Wi-Fi or the network port has a problem.', 'وای‌فای یا پورت شبکه مشکل دارد.')} />
    {nics.map(n => <Specs title={n.kind === 'wifi' ? T('Wi-Fi', 'وای‌فای') : T('Wired network', 'شبکه کابلی')} rows={[[T('Model', 'مدل'), L(n.model || n.name)], [L('MAC'), L(n.mac.toUpperCase())]]} />)}
    <Specs title={T('Bluetooth', 'بلوتوث')} rows={[[T('Status', 'وضعیت'), inv.value.bluetooth ? T('Detected', 'شناسایی شد') : T('Not detected', 'شناسایی نشد')]]} />
  </Split>;
}
const Signal = ({ dbm }) => <div class="signal" dir="ltr">{[-85, -75, -67, -60, -50].map((t, k) => <i class={dbm >= t ? 'on' : ''} style={{ height: 20 + k * 20 + '%' }} />)}<b>{Math.round(dbm)} dBm</b></div>;

/* ---------- ports ---------- */
export function PortsTest() {
  const l = live.value, usb = l?.usb ?? [], [seen, setSeen] = useState({}), base = useRef(null), ac = useRef({});
  if (!base.current && l) base.current = new Set(usb.map(u => u.port));
  if (l) ac.current[l.ac] = 1;
  useEffect(() => { const add = usb.filter(u => seen[u.port]?.name !== u.name || seen[u.port].mbps !== u.mbps); if (add.length) setSeen(s => ({ ...s, ...Object.fromEntries(add.map(u => [u.port, u])) })); }, [usb.map(u => u.port + u.name + u.mbps).join()]);
  // Looks for new monitors; waits for each answer, as some drives reply slowly.
  useEffect(() => { let t, on = true; const look = async () => { await loadInventory(true).catch(() => {}); if (on) t = setTimeout(look, 5000); }; t = setTimeout(look, 5000); return () => { on = false; clearTimeout(t); }; }, []);
  const speed = m => +m >= 10000 ? '10 Gbps+' : +m >= 5000 ? 'USB 3, 5 Gbps' : +m >= 480 ? 'USB 2' : 'USB 1';
  const now = new Set(usb.map(u => u.port)), fresh = Object.values(seen).filter(u => base.current && !base.current.has(u.port)), ext = inv.value.displays.filter(d => !d.internal);
  return <Split>
    <Section title={fresh.length ? T(`${fresh.length} new ${fresh.length > 1 ? 'connections' : 'connection'} seen`, `${L(fresh.length)} اتصال جدید دیده شد`) : T('Plug a USB stick into each USB port in turn', `یک فلش را به‌ترتیب به همه پورت‌های ${L('USB')} بزنید`)}>
      <p>{T(<>Each connection adds a row. If a {L('USB 3')} stick shows only {L('USB 2')} in a blue port, that port has a problem.</>, <>با هر اتصال، یک ردیف اضافه می‌شود. اگر فلش {L('USB 3')} در پورت آبی فقط {L('USB 2')} نشان داد، پورت مشکل دارد.</>)}</p>
      <ul class="portlist">{Object.values(seen).map(u => <li class={(now.has(u.port) ? 'on ' : '') + (base.current?.has(u.port) ? '' : 'new')}><Icon s={now.has(u.port) ? 'ok' : 'unknown'} /><b>{L(u.name)}</b><span>{L(speed(u.mbps))}</span><span>{now.has(u.port) ? T('Connected', 'وصل') : T('Removed', 'جدا شد')}</span></li>)}</ul>
    </Section>
    <Section title={T('Other ports', 'پورت‌های دیگر')}><ul class="checks">
      <li class={ext.length ? 'on' : ''}><Icon s={ext.length ? 'ok' : 'unknown'} />{ext.length ? T(`Video output: ${ext.map(d => d.connector).join(', ')}`, `خروجی تصویر: ${L(ext.map(d => d.connector).join(', '))}`) : T('Connect a monitor to HDMI or DisplayPort', `یک مانیتور به ${L('HDMI')} یا ${L('DisplayPort')} وصل کنید`)}</li>
      {inv.value.batteries.length > 0 && <li class={l?.ac ? 'on' : ''}><Icon s={l?.ac ? 'ok' : 'unknown'} />{l?.ac ? T('Charger connected', 'شارژر وصل است') : T('Charger not connected', 'شارژر وصل نیست')}</li>}</ul>
    </Section>
    <Result id="ports" ready={fresh.length > 0} ok={T('Ports are fine', 'پورت‌ها سالم هستند')} bad={T('Has a faulty port', 'پورت خراب دارد')} okText={TT(`Seen working: ${fresh.length} USB ${fresh.length === 1 ? 'connection' : 'connections'}${ext.length ? ' and a video output' : ''}.`, `کار کرد: ${L(fresh.length)} اتصال ${L('USB')}${ext.length ? ' و خروجی تصویر' : ''}.`)} badText={TT('At least one port does not work.', 'حداقل یکی از پورت‌ها کار نمی‌کند.')} />
  </Split>;
}
