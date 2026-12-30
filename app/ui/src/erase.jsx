// Erasing a drive. The rules are enforced by the service (erase.go); this page only leads
// the person through them, slowly on purpose.
import { useEffect, useRef, useState } from 'preact/hooks';
import { api, jobs, stop, poll, clock, gb, L, T, TT, tx } from './lib.jsx';
import { Section } from './ui.jsx';

export const Lock = () => <svg class="icon lock" viewBox="0 0 20 20" aria-hidden="true"><rect x="4" y="9" width="12" height="8.5" rx="1.5" /><path d="M6.7 9V6.3a3.3 3.3 0 0 1 6.6 0V9" /></svg>;
export const METHODS = { format: TT("The drive's own erase command (NVMe Format)", 'دستور پاک‌سازی خود دیسک (NVMe Format)'), zeros: TT('Overwritten once with zeros', 'یک بار بازنویسی با صفر'), random: TT('Overwritten once with random data, then freed (TRIM)', 'یک بار بازنویسی با داده تصادفی و بعد آزادسازی (TRIM)') };

// The stop button of a running erase. It says so when stopping takes time or is not possible.
export const StopErase = ({ j, ...rest }) => <button {...rest} disabled={j.noStop || j.stopping} onClick={() => stop('erase:' + j.target)}>{j.noStop ? T('Cannot be stopped now', 'الان قابل توقف نیست') : j.stopping ? T('Stopping', 'در حال توقف') : T('Stop', 'توقف')}</button>;
export const eraseNote = j => j.stuck ? T('This is taking unusually long. You can wait, or switch the machine off from the power menu.', 'این کار بیش از حد معمول طول کشیده. می‌توانید صبر کنید یا دستگاه را از منوی خاموشی خاموش کنید.')
  : j.noStop ? T('The drive is running its own erase command, which cannot be interrupted. It usually ends within a few minutes.', 'دیسک دستور پاک‌سازی خودش را اجرا می‌کند و وسط کار نمی‌شود قطعش کرد. معمولاً ظرف چند دقیقه تمام می‌شود.')
  : j.stopping ? T('Waiting for the drive to finish its last write. A failing drive can take a while.', 'منتظر تمام شدن آخرین نوشتن دیسک. اگر دیسک خراب باشد ممکن است طول بکشد.') : '';

const HOLD = 3000, READ = 6;
// Must be held down, so that a stray click or key press does nothing.
function Hold({ disabled, onDone, children }) {
  const [on, setOn] = useState(false), t = useRef();
  const end = () => { clearTimeout(t.current); setOn(false); };
  const begin = () => { if (disabled) return; clearTimeout(t.current); setOn(true); t.current = setTimeout(() => { setOn(false); onDone(); }, HOLD); };
  useEffect(() => end, []); useEffect(() => { if (disabled) end(); }, [disabled]);
  return <button class={'hold' + (on ? ' on' : '')} disabled={disabled} onPointerDown={e => { if (e.button === 0) begin(); }} onPointerUp={end} onPointerLeave={end} onPointerCancel={end} onBlur={end}
    onKeyDown={e => { if (e.key === ' ' || e.key === 'Enter') { e.preventDefault(); if (!e.repeat) begin(); } }} onKeyUp={end}><i style={{ transitionDuration: on ? HOLD + 'ms' : '0ms' }} /><span>{children}</span></button>;
}

const fsName = v => ({ ntfs: 'NTFS (Windows)', BitLocker: 'BitLocker', vfat: 'FAT32', ext4: 'ext4 (Linux)', crypto_LUKS: 'LUKS' })[v.fs] ?? v.fs;
const Contents = ({ list }) => list.length ? <ul class="volumes">{list.map(v => <li><b>{L(v.label || v.name)}</b><span>{L(fsName(v)) || T('Unknown contents', 'محتوای نامشخص')}</span><span>{v.bytes >= 1e9 ? gb(v.bytes) : L(Math.round(v.bytes / 1e6) + ' MB')}</span></li>)}</ul> : <p class="muted">{T('No partitions were found on it. It may still hold data.', 'پارتیشنی روی آن پیدا نشد، ولی ممکن است هنوز داده داشته باشد.')}</p>;

function Confirm({ t, k, close }) {
  const [sure, setSure] = useState(false), [typed, setTyped] = useState(''), [full, setFull] = useState(false), [wait, setWait] = useState(READ), [err, setErr] = useState(''), d = t.disk;
  useEffect(() => { const i = setInterval(() => setWait(w => Math.max(w - 1, 0)), 1000), e = setTimeout(close, 170000), f = x => { if (x.key === 'Escape') close(); }; addEventListener('keydown', f); return () => { clearInterval(i); clearTimeout(e); removeEventListener('keydown', f); }; }, []);
  const go = async () => { try { await api('erase/confirm', { key: k, typed, sure, full }); await poll(); close(); } catch (e) { setErr(e.message); } };
  return <div class="veil"><div class="confirm" role="alertdialog" aria-modal="true" aria-label={T('Confirm erasing', 'تأیید پاک‌سازی')}>
    <h2>{T(<>Everything on this drive will be lost for good</>, <>همه چیز روی این دیسک برای همیشه از بین می‌رود</>)}</h2>
    <p class="drive"><b>{L(d.model)}</b><span>{gb(d.bytes)}</span><span>{T('Serial', 'سریال')} {L(d.serial || '?')}</span></p>
    <Contents list={t.volumes} />
    <p>{T('Windows and all files go too. No program can bring them back.', 'ویندوز و همه فایل‌ها هم پاک می‌شوند و هیچ برنامه‌ای برشان نمی‌گرداند.')}</p>
    <label class="tick"><input type="checkbox" checked={sure} onChange={e => setSure(e.target.checked)} />{T('I checked that nothing on this drive is needed any more.', 'مطمئن شدم که چیزی از این دیسک لازم نیست.')}</label>
    <label class="tick"><input type="checkbox" checked={full} onChange={e => setFull(e.target.checked)} />{T('Also read the whole drive back afterwards. This takes about twice as long.', 'بعد از پاک‌سازی، کل دیسک هم برای اطمینان خوانده شود. حدود دو برابر طول می‌کشد.')}</label>
    <label class="phrase"><span>{T(<>Type <b dir="ltr">{t.phrase}</b> to go on. The last part comes from this drive's {d.serial ? 'serial number' : 'size'}.</>, <>برای ادامه بنویسید <b dir="ltr">{t.phrase}</b>. بخش آخر از {d.serial ? 'سریال' : 'ظرفیت'} همین دیسک است.</>)}</span><input dir="ltr" value={typed} autocomplete="off" spellcheck={false} onPaste={e => e.preventDefault()} onDrop={e => e.preventDefault()} onInput={e => setTyped(e.target.value.toUpperCase())} /></label>
    {/[\u0600-\u06FF]/.test(typed) && <p class="muted">{T(<>The keyboard is set to Persian. Press {L('Alt+Shift')}.</>, <>کیبورد روی فارسی است. {L('Alt+Shift')} را بزنید.</>)}</p>}
    {err && <p class="warn" role="alert">{err}</p>}
    <div class="row"><button class="primary" autofocus onClick={close}>{T('Cancel, erase nothing', 'انصراف، چیزی پاک نشود')}</button>
      <Hold disabled={wait > 0 || !sure || typed !== t.phrase} onDone={go}>{wait > 0 ? T(`Read this first (${wait})`, `اول متن را بخوانید (${L(wait)})`) : T('Hold for 3 seconds to erase', 'برای پاک‌سازی 3 ثانیه نگه دارید')}</Hold></div>
  </div></div>;
}

export function ErasePage() {
  const [e, setE] = useState(null), [pick, setPick] = useState(null), [err, setErr] = useState('');
  const list = Object.values(jobs.value).filter(j => j.kind === 'erase'), run = list.find(j => ['running', 'queued'].includes(j.state)), busy = Object.values(jobs.value).some(j => ['running', 'queued'].includes(j.state));
  const state = list.map(j => j.target + j.state).join();
  useEffect(() => { api('erase').then(setE).catch(x => setErr(x.message)); }, [state]);
  if (!e) return <p>{err || T('Looking at the drives', 'در حال بررسی دیسک‌ها')}</p>;
  const ask = async t => { setErr(''); try { setPick({ t, k: (await api('erase/ask', { target: t.disk.name })).key }); } catch (x) { setErr(x.message); } };
  if (!e.allowed) return <div class="split single"><div>
    <Section title={T('Locked in this session', 'در این حالت قفل است')}><p>{T('The app was started in its normal way, in which nothing on an internal drive can be erased or changed.', 'برنامه به شکل عادی بالا آمده و در این حالت هیچ چیز روی دیسک‌های داخلی پاک یا عوض نمی‌شود.')}</p></Section>
    <Section title={T('To erase a drive', 'برای پاک‌سازی دیسک')}><ol class="steps"><li>{T('Save the report first, if you need this machine\'s results.', 'اگر نتیجه این دستگاه را لازم دارید، اول گزارش را ذخیره کنید.')}</li><li>{T('Restart, and start from this stick again.', 'دستگاه را ری‌استارت کنید و دوباره از همین فلش بالا بیایید.')}</li><li>{T(<>In the start menu choose <b>{L('Start with drive erasing unlocked')}</b>.</>, <>در منوی شروع، گزینه <b>{L('Start with drive erasing unlocked')}</b> را انتخاب کنید.</>)}</li></ol></Section>
  </div></div>;
  return <div class="split single"><div>
    {run && <Section title={run.metrics.countdown ? T('Nothing is erased yet', 'هنوز چیزی پاک نشده') : T('Erasing', 'در حال پاک‌سازی')}>
      <p class="drive"><b>{L(run.metrics.model)}</b><span>{T('Serial', 'سریال')} {L(run.metrics.serial || '?')}</span></p>
      {run.metrics.countdown ? <><p class="count" role="timer">{L(run.metrics.countdown)}</p><button class="go" onClick={() => stop('erase:' + run.target)}>{T('Cancel now, nothing is lost', 'همین حالا لغو کن، چیزی از دست نمی‌رود')}</button></>
        : <div class="jobbar"><div class="meter"><i style={{ width: run.progress * 100 + '%' }} /></div><p><b>{tx(run.phase)}</b><span>{L(Math.round(run.progress * 100) + '%')}</span><span>{clock(run.seconds)}</span>{run.metrics.etaSec > 0 && <span>{T(<>about {clock(run.metrics.etaSec)} left</>, <>حدود {clock(run.metrics.etaSec)} مانده</>)}</span>}</p><StopErase j={run} /></div>}
      {!run.metrics.countdown && eraseNote(run) && <p class={run.stuck ? 'warn' : ''} role="status">{eraseNote(run)}</p>}
      {!run.metrics.countdown && !run.stuck && <p class="muted">{T('Keep the machine plugged in and switched on.', 'دستگاه را روشن و وصل به برق نگه دارید.')}</p>}
    </Section>}
    {err && <p class="warn" role="alert">{err}</p>}
    {!run && !e.drives.length && <Section title={T('No internal drive was found', 'دیسک داخلی پیدا نشد')}><p>{T('USB drives and the stick itself are never listed here.', 'دیسک‌های USB و خود این فلش هیچ‌وقت اینجا نمی‌آیند.')}</p></Section>}
    {!run && e.drives.map(t => { const j = jobs.value['erase:' + t.disk.name], d = t.disk; return <Section title={<>{L(d.model || d.name)} <small>{gb(d.bytes)}, {T('serial', 'سریال')} {L(d.serial || '?')}</small></>}>
      {j && j.metrics.serial === d.serial && <p class={j.verdict.level === 'ok' ? 'good' : 'warn'} role="status">{j.verdict.reasons.map(tx).join(' ')}{j.verdict.level === 'ok' && ' ' + T('Save the report to keep a record of it.', 'برای ثبت آن، گزارش را ذخیره کنید.')}</p>}
      {!(j && j.verdict.level === 'ok' && j.metrics.serial === d.serial && !t.volumes.length) && <Contents list={t.volumes} />}
      {t.blocked ? <p class="muted">{tx(t.blocked)}</p> : <button class="fail" disabled={busy} onClick={() => ask(t)}>{T('Erase this drive', 'پاک‌سازی این دیسک')}</button>}
      {busy && !t.blocked && <p class="muted">{T('Wait until the running test has finished.', 'صبر کنید تست در حال اجرا تمام شود.')}</p>}
    </Section>; })}
    {pick && !run && <Confirm t={pick.t} k={pick.k} close={() => setPick(null)} />}
  </div></div>;
}
