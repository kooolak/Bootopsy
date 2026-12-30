// Author: Kooolak
import { render } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { inv, live, jobs, parts, overall, route, guided, activeJob, guardKeys, startAll, stop, api, loadInventory, poll, L, clock, WORD, NAMES, isHand, gpusOf, T, tx, lang } from './lib.jsx';
import { useStore } from './signal.js';
import { Icon, Logo } from './ui.jsx';
import { Machine } from './machine.jsx';
import { BatteryPage, CpuPage, RamPage, DiskPage, ReportPage } from './pages.jsx';
import { GpuPage } from './gpu.jsx';
import { ErasePage, Lock, StopErase, eraseNote } from './erase.jsx';
import { DisplayTest, KeyboardTest, PointerTest, SoundTest, MicTest, CameraTest, NetworkTest, PortsTest } from './tests.jsx';
import './style.css';

const PAGES = { battery: BatteryPage, cpu: CpuPage, ram: RamPage, gpu: GpuPage, disk: DiskPage, display: DisplayTest, keyboard: KeyboardTest, pointer: PointerTest, sound: SoundTest, mic: MicTest, camera: CameraTest, network: NetworkTest, ports: PortsTest };
const go = id => { route.value = id; };

function Rail() {
  const s = inv.value.system, l = live.value, b = l?.batteries?.[0];
  const item = (id, name, show) => <button class="nav" aria-current={route.value === id ? 'page' : undefined} onClick={() => { guided.value = false; go(id); }}>{show === 'lock' ? <Lock /> : show ? <Icon s={show} /> : <span class="icon" />}<span>{name}</span></button>;
  const keys = e => { const d = { ArrowDown: 1, ArrowUp: -1 }[e.key]; if (!d) return; e.preventDefault(); const a = [...e.currentTarget.querySelectorAll('.nav')]; a[(a.indexOf(document.activeElement) + d + a.length) % a.length].focus(); };
  return <aside class="rail">
    <p class="brand" dir="ltr"><Logo />{APP_NAME}</p><header><strong>{L(s.product || 'PC')}</strong><span>{L(s.vendor)}</span>{s.serial && <span>{T(<>Serial {L(s.serial)}</>, <>سریال {L(s.serial)}</>)}</span>}</header>
    <nav onKeyDown={keys}>{item('home', T('Overview', 'نمای کلی'))}{parts.value.map(p => item(p.id, p.name, p.show))}{item('report', T('Report', 'گزارش'))}{item('erase', T('Erase a drive', 'پاک‌سازی دیسک'), 'lock')}</nav>
    <footer>{b && <span class="bat">{L(Math.round(b.charge) + '%')}{T(', ', '، ')}{l.ac ? T('plugged in', 'وصل به برق') : T('on battery', 'روی باتری')}</span>}<span>{L(l?.clock?.slice(11, 16) ?? '')}</span><button class="lang" lang={lang.value === 'en' ? 'fa' : 'en'} onClick={() => { lang.value = lang.value === 'en' ? 'fa' : 'en'; }}>{lang.value === 'en' ? 'فارسی' : 'English'}</button><Power /></footer>
  </aside>;
}
function Power() {
  const [open, setOpen] = useState(false), [cut, setCut] = useState(''), [err, setErr] = useState('');
  // A clicked button that is gone by now was part of the menu.
  useEffect(() => { setCut(''); setErr(''); if (!open) return; const f = e => { if (e.type === 'keydown' ? e.key === 'Escape' : e.target.isConnected && !e.target.closest('.power')) setOpen(false); }; addEventListener('click', f); addEventListener('keydown', f); return () => { removeEventListener('click', f); removeEventListener('keydown', f); }; }, [open]);
  // An erase that does not end must not hold the machine: after a warning the power can be cut.
  const stuck = activeJob.value?.kind === 'erase' && activeJob.value.stuck;
  const send = (action, force) => { setErr(''); api('power', { action, force }).catch(e => setErr(e.message)); };
  const act = action => () => { setErr(''); stuck ? setCut(action) : send(action, false); };
  return <div class="power">{open && <div class="menu">{err && <p class="warn" role="alert">{err}</p>}{stuck && cut ? <><p class="warn" role="alert">{T('The erase has not ended. Old data can still be on the drive, and it has to be erased again.', 'پاک‌سازی تمام نشده. ممکن است داده قدیمی هنوز روی دیسک باشد و باید دوباره پاک شود.')}</p><button onClick={() => send(cut, true)}>{cut === 'off' ? T('Shut down anyway', 'با این حال خاموش شود') : T('Restart anyway', 'با این حال ری‌استارت شود')}</button><button onClick={() => setCut('')}>{T('Go back', 'برگشت')}</button></> : <><button onClick={act('off')}>{T('Shut down', 'خاموش کردن')}</button><button onClick={act('reboot')}>{T('Restart', 'ری‌استارت')}</button></>}{!stuck && inv.value.system.uefi && <button onClick={act('firmware')}>{T(<>Open {L('BIOS')} setup</>, <>ورود به {L('BIOS')}</>)}</button>}</div>}
    <button aria-expanded={open} aria-label={T('Shut down or restart', 'خاموش یا ری‌استارت')} onClick={() => setOpen(!open)}><svg viewBox="0 0 20 20"><path d="M10 2.5v7M5.6 5.2a6.5 6.5 0 1 0 8.8 0" /></svg></button></div>;
}

function Home() {
  const o = overall.value, j = activeJob.value, ps = parts.value, js = Object.values(jobs.value), waiting = js.filter(x => x.state === 'queued').length;
  const autoDone = ps.filter(p => ['cpu', 'ram', 'disk', ...(gpusOf(inv.value).length ? ['gpu'] : [])].includes(p.id)).every(p => p.level !== 'unknown' && !p.todo);
  const hands = ps.filter(p => isHand(p.id) && p.level === 'unknown');
  const guide = () => { guided.value = true; go(hands[0]?.id ?? 'display'); };
  return <main class="stage">
    <div class={'verdict ' + o.level}>
      <h1>{j?.kind === 'erase' ? T('Erasing a drive', 'در حال پاک‌سازی دیسک') : j ? T(`Testing ${{ cpu: 'the processor', ram: 'memory', gpu: 'the graphics chip', disk: 'storage', smart: 'storage', battery: 'the battery' }[j.kind]}`, `در حال تست ${{ cpu: 'پردازنده', ram: 'رم', gpu: 'گرافیک', disk: 'دیسک', smart: 'دیسک', battery: 'باتری' }[j.kind]}`) : o.title}</h1>
      {j ? <><p>{tx(j.phase)}{waiting ? T(`. ${waiting} more waiting`, `، ${L(waiting)} تست دیگر در صف`) : ''}</p><div class="meter"><i style={{ width: j.progress * 100 + '%' }} /></div>{j.kind !== 'erase' ? <button class="ghost" onClick={() => stop()}>{T('Stop all tests', 'توقف همه تست‌ها')}</button> : <><StopErase j={j} class="ghost" />{eraseNote(j) && <p class="note" role="status">{eraseNote(j)}</p>}</>}</>
        : <>{o.text && <p>{o.text}</p>}
          {!autoDone ? <><button class="go" onClick={() => startAll('quick')}>{T('Start automatic tests', 'شروع تست خودکار')}</button><button class="ghost" onClick={() => startAll('full')}>{T('Full test (takes longer)', 'تست کامل و طولانی')}</button></>
            : hands.length ? <><button class="go" onClick={guide}>{T('Start hands-on tests', 'شروع تست‌های دستی')}</button><button class="ghost" onClick={() => go('report')}>{T('View report', 'دیدن گزارش')}</button></>
            : <button class="go" onClick={() => go('report')}>{T('Save report', 'ذخیره گزارش')}</button>}
          {!autoDone && hands.length > 0 && <button class="ghost" onClick={guide}>{T('Hands-on tests', 'تست‌های دستی')}</button>}</>}
    </div>
    <Machine parts={ps} />
  </main>;
}

function Detail({ id }) {
  const p = parts.value.find(x => x.id === id), Page = PAGES[id];
  if (!p) return <Home />;
  const hands = parts.value.filter(x => isHand(x.id)), at = hands.findIndex(x => x.id === id);
  return <main class="page" key={id}>
    <header class={'head ' + p.level}><Icon s={p.show} /><div><h1>{p.name}</h1>{p.reasons.length ? p.reasons.slice(0, 3).map(r => <p>{r.text}</p>) : <p>{p.word}</p>}</div>{guided.value && at >= 0 && <span class="step">{T(<>Test {L(at + 1)} of {L(hands.length)}</>, <>تست {L(at + 1)} از {L(hands.length)}</>)}</span>}</header>
    <div class={'content ' + id}><Page /></div>
  </main>;
}

function App() {
  useStore();
  useEffect(() => {
    loadInventory(); let on = true;
    (async () => { while (on) { await poll(); await new Promise(r => setTimeout(r, 1000)); } })();
    const t = setInterval(() => { if (!inv.value) loadInventory(); }, 2000);
    addEventListener('contextmenu', e => e.preventDefault()); guardKeys(window);
    return () => { on = false; clearInterval(t); };
  }, []);
  useEffect(() => { document.querySelector('main')?.scrollTo(0, 0); }, [route.value]);
  if (!inv.value) return <div class="boot"><p class="brand" dir="ltr"><Logo />{APP_NAME}</p>{T('Detecting this machine\'s parts', 'در حال شناسایی قطعات دستگاه')}</div>;
  return <><Rail />{route.value === 'home' ? <Home /> : route.value === 'report' ? <main class="page"><header class={'head ' + overall.value.level}><Icon s={overall.value.level} /><div><h1>{overall.value.title}</h1><p>{overall.value.text}</p></div></header><div class="content report"><ReportPage /></div></main> : route.value === 'erase' ? <main class="page"><header class="head danger"><Lock /><div><h1>{T('Erase a drive', 'پاک‌سازی دیسک')}</h1><p>{T('Destroys everything on one internal drive, for example before the machine changes hands.', 'همه چیز را از روی یک دیسک داخلی برای همیشه پاک می‌کند، مثلاً قبل از تحویل دستگاه به نفر دیگر.')}</p></div></header><div class="content erase"><ErasePage /></div></main> : <Detail id={route.value} />}</>;
}
render(<App />, document.getElementById('app'));
