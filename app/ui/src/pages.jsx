import { useEffect, useState } from 'preact/hooks';
import { inv, live, jobs, parts, overall, form, start, stop, api, L, gb, mb, ghz, clock, nf, WORD, disksOf, guardKeys, CLOCK, version, T, tx } from './lib.jsx';
import { Icon, Section, Specs, Split } from './ui.jsx';
import { reportHTML, reportData, reportRow } from './report.jsx';

export function JobBar({ k, quick, full, quickLabel = T('Quick test', 'تست سریع'), fullLabel = T('Full test', 'تست کامل') }) {
  const j = jobs.value[k], at = k.indexOf(':'), kind = k.slice(0, at), target = k.slice(at + 1);
  if (j?.state === 'running' || j?.state === 'queued') return <div class="jobbar">
    <div class="meter"><i style={{ width: j.progress * 100 + '%' }} /></div>
    <p><b>{j.state === 'queued' ? T('Waiting for the current test to finish', 'منتظر تمام شدن تست قبلی') : tx(j.phase)}</b><span>{L(Math.round(j.progress * 100) + '%')}</span><span>{clock(j.seconds)}</span>{j.metrics.etaSec > 0 && <span>{T(<>about {clock(j.metrics.etaSec)} left</>, <>حدود {clock(j.metrics.etaSec)} مانده</>)}</span>}</p>
    <button onClick={() => stop(k)}>{T('Stop test', 'توقف تست')}</button></div>;
  return <div class="jobbar idle">
    {quick && <button class="primary" onClick={() => start([{ kind, target, mode: 'quick' }])}>{quickLabel}</button>}
    {full && <button onClick={() => start([{ kind, target, mode: 'full' }])}>{fullLabel}</button>}
    <p class="muted">{j ? (j.state === 'stopped' ? T('The last test was stopped before it finished.', 'تست قبلی پیش از پایان متوقف شد.') : T(`The last test took ${clock(j.seconds)}.`, `آخرین تست ${clock(j.seconds)} طول کشید.`)) : [quick, full].filter(Boolean).join(' ')}</p></div>;
}

export function Line({ data, unit, max, min = 0, label, warn }) {
  if (data.length < 2) return null;
  const w = 460, h = 130, t0 = data[0][0], t1 = data.at(-1)[0] || 1;
  const X = t => 34 + (t - t0) / Math.max(t1 - t0, 1) * (w - 40), Y = v => h - 16 - (v - min) / (max - min) * (h - 26);
  const last = data.at(-1), ticks = [min, (min + max) / 2, max];
  return <figure class="line"><figcaption>{label}<b>{L(Math.round(last[1] * 10) / 10 + ' ' + unit)}</b></figcaption>
    <svg viewBox={`0 0 ${w} ${h}`}>{ticks.map(t => <g><line x1="34" x2={w - 6} y1={Y(t)} y2={Y(t)} class="grid" /><text x="28" y={Y(t) + 4} text-anchor="end">{Math.round(t * 10) / 10}</text></g>)}
      {warn && <line x1="34" x2={w - 6} y1={Y(warn)} y2={Y(warn)} class="limit" />}
      <polyline points={data.map(([t, v]) => `${X(t).toFixed(1)},${Y(Math.min(Math.max(v, min), max)).toFixed(1)}`).join(' ')} /><circle cx={X(last[0])} cy={Y(Math.min(Math.max(last[1], min), max))} r="3.5" /></svg></figure>;
}

export function BatteryPage() {
  const bats = live.value?.batteries ?? inv.value.batteries;
  const status = { Charging: T('Charging', 'در حال شارژ'), Discharging: T('Discharging', 'در حال مصرف'), Full: T('Full', 'پر'), 'Not charging': T('Plugged in, not charging', 'وصل به برق، بدون شارژ'), Unknown: T('Unknown', 'نامشخص') };
  if (!bats.length) return <Section title={T('No battery was detected', 'باتری شناسایی نشد')}><p>{T('Check that the battery is fitted and its cable is connected. A completely dead battery can also go undetected.', 'چک کنید باتری سر جایش باشد و کابلش وصل باشد. باتری کاملاً خراب هم ممکن است شناسایی نشود.')}</p></Section>;
  return bats.map(b => { const j = jobs.value['battery:' + b.name]; return <Split>
    {bats.length > 1 && <h2 class="unit">{L(b.name)}</h2>}
    <Section title={b.health != null ? <>{T(<>{L(Math.round(b.health) + '%')} of the original capacity is left</>, <>{L(Math.round(b.health) + '%')} از ظرفیت روز اول مانده</>)}</> : T('Battery capacity is not reported', 'ظرفیت باتری گزارش نمی‌شود')}>
      {b.designWh > 0 && <><div class="cell" dir="ltr"><div class="body"><i class={'full ' + b.verdict.level} style={{ width: b.fullWh / Math.max(b.designWh, b.fullWh) * 100 + '%' }}><i class="now" style={{ width: Math.min(b.charge, 100) + '%' }} /></i><span class="lost" /></div></div>
        <ul class="legend"><li class={'k-now ' + b.verdict.level}>{T(<>Charge now {L(b.nowWh + ' Wh')}</>, <>شارژ الان {L(b.nowWh + ' Wh')}</>)}</li><li class={'k-full ' + b.verdict.level}>{T(<>Capacity now {L(b.fullWh + ' Wh')}</>, <>ظرفیت فعلی {L(b.fullWh + ' Wh')}</>)}</li><li class="k-lost">{T(<>Capacity when new {L(b.designWh + ' Wh')}</>, <>ظرفیت روز اول {L(b.designWh + ' Wh')}</>)}</li></ul></>}
    </Section>
    <Section title={T('Run on battery', 'تست دوام با باتری')}><p>{T('Unplug the charger. The app puts a steady load on the machine and measures real power use and sudden drops in charge.', 'شارژر را جدا کنید. اپ بار ثابتی روی دستگاه می‌گذارد و مصرف واقعی و افت ناگهانی شارژ را می‌سنجد.')}</p>
      <JobBar k={'battery:' + b.name} quick={T('The quick test takes 3 minutes, the full test 10.', 'تست سریع 3 دقیقه و تست کامل 10 دقیقه است.')} full=" " />
      {j?.samples.length > 1 && <Line data={j.samples.map(s => [s.t, s.watt])} unit="W" label={T('Power use', 'توان مصرفی')} max={Math.max(20, ...j.samples.map(s => s.watt)) * 1.1} />}
    </Section>
    <Specs title={T('Details', 'مشخصات')} rows={[[T('Charge cycles', 'سایکل شارژ'), b.cycles ? L(b.cycles) : T('Not reported by this model', 'این مدل گزارش نمی‌کند')], [T('Charge', 'شارژ'), L(Math.round(b.charge) + '%')], [T('Status', 'وضعیت'), status[b.status] ?? b.status], [T('Voltage', 'ولتاژ'), L(b.volt + ' V')], [T('Power in or out now', 'مصرف یا شارژ لحظه‌ای'), b.powerW ? L(b.powerW + ' W') : ''], [T('Maker', 'سازنده'), L(b.maker)], [T('Model', 'مدل'), L(b.model)], [T('Serial number', 'سریال'), b.serial && L(b.serial)], [T('Type', 'نوع'), b.tech && L(b.tech)], [T('Estimated runtime', 'دوام تخمینی'), j?.metrics.runtimeMin ? T(`${j.metrics.runtimeMin} min`, `${L(j.metrics.runtimeMin)} دقیقه`) : '']]} />
  </Split>; });
}

export function CpuPage() {
  const c = inv.value.cpu, l = live.value, j = jobs.value['cpu:'], m = j?.metrics ?? {}, [hist, setHist] = useState([]);
  useEffect(() => { if (l) setHist(h => [...h, [Date.now() / 1000, l.cpuTemp, l.cpuMHz]].slice(-90)); }, [l]);
  const s = j?.samples.length > 1 ? j.samples.map(x => [x.t, x.temp, x.mhz]) : hist;
  const top = Math.max(c.maxMHz, ...s.map(x => x[2]), 1000) / 1000;
  const lim = c.limits, none = T('Not reported', 'گزارش نمی‌شود');
  return <Split>
    <Section title={T('Stress test', 'تست فشار')}><p>{T('Every core repeats a calculation whose answer is known in advance, cold and again hot. In between, full load shows how the cooling copes. The fan will get loud; that is normal.', 'هر هسته محاسبه‌ای را تکرار می‌کند که جوابش از قبل معلوم است، یک بار سرد و یک بار داغ. بین این دو، فشار کامل وضع خنک‌کننده را نشان می‌دهد. فن بلند می‌شود و این طبیعی است.')}</p>
      <JobBar k="cpu:" quick={T('The quick test takes 90 seconds, the full test 12 minutes.', 'تست سریع 90 ثانیه و تست کامل 12 دقیقه است.')} full=" " />
      <div class="lines">{s.some(x => x[1]) ? <Line data={s.map(x => [x[0], x[1]])} unit="°C" label={T('Temperature', 'دما')} max={120} min={20} warn={c.limits.tempC} /> : <p class="muted">{T('No processor temperature sensor was found.', 'سنسور دمای پردازنده پیدا نشد.')}</p>}
        <Line data={s.map(x => [x[0], x[2] / 1000])} unit="GHz" label={T('Average core speed', 'سرعت میانگین هسته‌ها')} max={Math.ceil(top)} warn={c.limits.baseMHz / 1000} /></div>
    </Section>
    <Specs title={T('Test result', 'نتیجه تست')} rows={m.checks ? [[T('Highest temperature', 'بیشترین دما'), m.maxTemp ? L(Math.round(m.maxTemp) + ' °C') : '', false], [T('Sustained speed under load', 'سرعت پایدار زیر فشار'), m.sustainedMHz ? ghz(m.sustainedMHz) : ''], [T('Highest power', 'بیشترین توان'), m.maxWatt ? L(m.maxWatt + ' W') : ''], [T('Settled power under load', 'توان پایدار زیر فشار'), m.watt ? L(m.watt + ' W') : ''], [T('Hardware errors logged', 'خطای سخت‌افزاری ثبت‌شده'), L(m.hardwareErrors ?? 0), m.hardwareErrors > 0], [T('Calculations checked', 'محاسبه بررسی‌شده'), nf(m.checks)]] : []} />
    <Specs title={T('This processor\'s own limits', 'حدهای خود این پردازنده')} rows={[[T('Temperature limit', 'حد دما'), lim.tempC ? L(lim.tempC + ' °C') : none], [T('Room left now', 'فاصله فعلی تا حد دما'), lim.tempC && l?.cpuTemp ? L(Math.round(lim.tempC - l.cpuTemp) + ' °C') : ''], [T('Rated speed', 'سرعت پایه'), lim.baseMHz ? ghz(lim.baseMHz) : none], [T('Lasting power limit', 'حد توان پیوسته'), lim.sustainW ? L(lim.sustainW + ' W') : none], [T('Short power limit', 'حد توان کوتاه‌مدت'), lim.boostW ? L(lim.boostW + ' W') : ''], [T('Machine shuts down at', 'دمای خاموشی دستگاه'), lim.shutdownC ? L(lim.shutdownC + ' °C') : '']]} />
    <Specs title={T('Details', 'مشخصات')} rows={[[T('Model', 'مدل'), L(c.model)], [T('Code name', 'نام رمز'), c.codeName && L(c.codeName)], [T('Cores / threads', 'هسته و رشته'), L(`${c.cores} / ${c.threads}`)], [T('Top speed', 'بیشترین سرعت'), c.maxMHz ? ghz(c.maxMHz) : ''], [T('L3 cache', 'کش سطح 3'), c.cacheKB ? L(Math.round(c.cacheKB / 1024) + ' MB') : ''], [T('Virtualization', 'مجازی‌سازی'), c.virt ? T('Available', 'دارد') : T('Missing or turned off', 'ندارد یا خاموش است')], [T('Fan', 'فن'), l?.fans.length ? L(l.fans.map(f => f + ' RPM').join(', ')) : ''], [T('Load now', 'مصرف الان'), l ? L(l.cpuUtil + '%') : '']]} />
    <Specs title={T('Temperature sensors', 'سنسورهای دما')} rows={(l?.temps ?? []).slice(0, 10).map(t => [L(t.name), L(Math.round(t.c) + ' °C')])} />
  </Split>;
}

const CellMap = ({ cells, legend, cols }) => <><div class="map" dir="ltr" style={{ gridTemplateColumns: `repeat(${cols},1fr)` }}>{cells.map(c => <i class={'s' + c} />)}</div><ul class="legend">{legend.map(([s, t]) => <li class={'k-s' + s}>{t}</li>)}</ul></>;

export function RamPage() {
  const r = inv.value.memory, j = jobs.value['ram:'], m = j?.metrics ?? {}, l = live.value;
  return <Split>
    <Section title={T(`${mb(r.totalMB)} of memory${r.slots.length ? ` in ${r.slots.filter(s => s.sizeMB).length} ${r.slots.filter(s => s.sizeMB).length === 1 ? 'module' : 'modules'}` : ''}`, `${mb(r.totalMB)} رم${r.slots.length ? ` در ${L(r.slots.filter(s => s.sizeMB).length)} ماژول` : ''}`)}>
      {r.slots.length > 0 && <div class="sticks">{r.slots.map(s => <div class={s.sizeMB ? '' : 'empty'}><b>{s.sizeMB ? mb(s.sizeMB) : T('Empty', 'خالی')}</b><span>{L(s.slot)}</span>{s.sizeMB > 0 && <><span>{L([s.type, s.speed].filter(Boolean).join(' '))}</span><span>{L([s.maker, s.part].filter(Boolean).join(' '))}</span></>}</div>)}</div>}
    </Section>
    <Section title={T('Memory error test', 'تست خطای رم')}><p>{T('Writes different patterns to memory and reads them back to find faulty bits.', 'الگوهای مختلف در رم نوشته و دوباره خوانده می‌شود تا بیت خراب پیدا شود.')}</p>
      <JobBar k="ram:" quick={T('The quick test writes and reads four patterns once in all free memory. The full test does eight patterns, three times.', 'تست سریع چهار الگو را یک دور در همه رم آزاد می‌نویسد و می‌خواند. تست کامل هشت الگو را سه دور اجرا می‌کند.')} full=" " />
      {j?.cells.length > 0 && <CellMap cells={j.cells} cols={Math.min(Math.max(Math.ceil(Math.sqrt(j.cells.length * 6)), 12), 64)} legend={[[1, T('Written', 'نوشته شد')], [2, T('Read back correctly', 'خوانده شد و درست بود')], [3, T('Error', 'خطا')]]} />}
      <p class="muted">{T(<>Memory the app itself uses is not tested. To test all of it, choose {L('Memtest86+')} in the start menu.</>, <>بخشی از رم که خود اپ استفاده می‌کند تست نمی‌شود. برای تست 100 درصد، در منوی شروع {L('Memtest86+')} را انتخاب کنید.</>)}</p>
    </Section>
    <Specs title={T('Test result', 'نتیجه تست')} rows={m.gbps ? [[T('Errors', 'خطا'), L(m.errors), m.errors > 0], [T('Tested', 'مقدار تست‌شده'), `${mb(m.testedMB)} (${L(m.coverage + '%')})`], [T('Test speed', 'سرعت تست'), L(m.gbps + ' GB/s')], [T('First error address', 'آدرس اولین خطا'), m.address && L(m.address), true]] : []} />
    <Specs title={T('Details', 'مشخصات')} rows={[[T('In use', 'در حال استفاده'), l ? `${mb(l.memUsedMB)}` : ''], [T('Most memory supported', 'بیشترین رم قابل نصب'), r.maxGB ? L(r.maxGB + ' GB') : '']]} />
  </Split>;
}

const KIND = new Proxy({}, { get: (_, k) => ({ nvme: T('NVMe SSD', 'SSD از نوع NVMe'), ssd: 'SSD', hdd: T('Hard drive', 'هارد مکانیکی'), emmc: T('eMMC storage', 'حافظه eMMC') })[k] });
export function DiskPage() {
  const all = disksOf(inv.value), [sel, setSel] = useState(all[0]?.name), d = all.find(x => x.name === sel) ?? all[0];
  if (!d) return <Section title={T('No drive was found', 'دیسکی پیدا نشد')}><p>{T(<>If the machine has a drive, check its connection. On some laptops the {L('BIOS')} storage mode must change from {L('RAID/RST')} to {L('AHCI')} before the drive shows up. First make sure the installed Windows does not depend on the current mode.</>, <>اگر دستگاه دیسک دارد، اتصال آن را چک کنید. در بعضی لپ‌تاپ‌ها باید در {L('BIOS')} حالت {L('RAID/RST')} به {L('AHCI')} تغییر کند تا دیسک دیده شود. قبل از این تغییر مطمئن شوید ویندوز نصب‌شده به آن وابسته نیست.</>)}</p></Section>;
  const j = jobs.value['disk:' + d.name], s = jobs.value['smart:' + d.name], m = j?.metrics ?? {};
  return <Split>
    {all.length > 1 && <div class="tabs" role="tablist">{all.map(x => <button role="tab" aria-selected={x === d} onClick={() => setSel(x.name)}><Icon s={x.verdict.level} /><b>{gb(x.bytes)}</b> {KIND[x.kind]}</button>)}</div>}
    <Section title={d.life != null ? <>{T(<>{L(Math.round(d.life) + '%')} of the SSD's rated life is left</>, <>{L(Math.round(d.life) + '%')} از عمر مفید SSD مانده</>)}</> : tx(d.verdict.reasons[0])}>
      {d.life != null && <div class="life" dir="ltr"><i class={d.verdict.level} style={{ width: d.life + '%' }} /></div>}
      {all.length > 1 && d.life != null && d.verdict.level !== 'ok' && d.verdict.reasons.map(r => <p class="warn">{tx(r)}</p>)}
      <div class="figures">{d.hours != null && <p><b>{nf(d.hours)}</b>{T('hours in use', 'ساعت کارکرد')}</p>}{d.cycles != null && <p><b>{nf(d.cycles)}</b>{T('power-ons', 'بار روشن شدن')}</p>}{d.writtenTB > 0 && <p><b>{L(d.writtenTB + ' TB')}</b>{T('written', 'داده نوشته‌شده')}</p>}{d.tempC != null && <p><b>{L(d.tempC + ' °C')}</b>{T('temperature', 'دما')}</p>}</div>
    </Section>
    <Section title={T('Read test', 'تست خواندن')}><p>{T('Only reads the drive. Nothing on it changes.', 'فقط از دیسک خوانده می‌شود و هیچ اطلاعاتی تغییر نمی‌کند.')}</p>
      <JobBar k={'disk:' + d.name} quick={T('The quick test reads a sample spread over 400 regions and says how much it covered. The full test reads the whole drive, which takes hours on a hard drive.', 'تست سریع از 400 ناحیه نمونه می‌خواند و مقدار پوشش را می‌گوید. تست کامل کل دیسک را می‌خواند و برای هارد چند ساعت طول می‌کشد.')} full=" " />
      {j?.cells.length > 0 && <CellMap cells={j.cells} cols={50} legend={[[1, T('Healthy', 'سالم')], [2, T('Slow', 'کند')], [3, T('Unreadable', 'خوانده نشد')]]} />}
    </Section>
    {d.smart && <Section title={T('Drive self-test', 'تست داخلی دیسک')}><p>{T('The drive checks its own parts. This takes about 2 minutes.', 'خود دیسک قطعاتش را بررسی می‌کند. حدود 2 دقیقه طول می‌کشد.')}</p><JobBar k={'smart:' + d.name} quick=" " quickLabel={T('Start self-test', 'شروع تست داخلی')} />{s && !['running', 'queued'].includes(s.state) && s.verdict.reasons.map(r => <p class={s.verdict.level === 'bad' ? 'warn' : ''}>{tx(r)}</p>)}</Section>}
    <Specs title={T('Read test result', 'نتیجه تست خواندن')} rows={m.readMBs ? [[T('Covered', 'مقدار خوانده‌شده'), m.scannedGB ? L(`${m.scannedGB} GB (${m.scannedPct}%)`) : ''], [T('Read speed', 'سرعت خواندن'), L(nf(m.readMBs) + ' MB/s')], [T('Slowest section', 'کندترین بخش'), L(nf(m.readMinMBs) + ' MB/s')], [T('Random reads', 'خواندن تصادفی'), L(nf(m.iops) + ' IOPS')], [T('Slow regions', 'ناحیه کند'), m.slow != null ? L(m.slow) : '', m.slow > 4], [T('Read errors', 'خطای خواندن'), m.errors != null ? L(m.errors) : '', m.errors > 0]] : []} />
    <Specs title={T('Error counters', 'شمارنده‌های خطا')} rows={d.attrs.map(a => [tx(a.name), L(a.value), a.bad])} />
    <Specs title={T('Details', 'مشخصات')} rows={[[T('Model', 'مدل'), L(d.model)], [T('Capacity', 'ظرفیت'), gb(d.bytes)], [T('Type', 'نوع'), KIND[d.kind]], [T('Connection', 'اتصال'), d.link && L(d.link)], [T('Best connection', 'بیشترین توان اتصال'), d.linkMax && d.linkMax !== d.link && L(d.linkMax)], [T('Temperature limit', 'حد دما'), d.limitC ? L(d.limitC + ' °C') : T('Not reported', 'گزارش نمی‌شود')], [T('Serial number', 'سریال'), L(d.serial)], [T('Firmware', 'فریمور'), L(d.firmware)]]} />
  </Split>;
}

export function ReportPage() {
  const f = form.value, set = k => e => { form.value = { ...form.value, [k]: e.target.value }; };
  const [t, setT] = useState(null), [dev, setDev] = useState(''), [msg, setMsg] = useState(null), [busy, setBusy] = useState(false), [view, setView] = useState(null), s = inv.value.system;
  useEffect(() => { if (!view) return; const f = e => { if (e.key === 'Escape') setView(null); }; addEventListener('keydown', f); return () => removeEventListener('keydown', f); }, [view]);
  const look = () => api('targets').then(x => { setT(x); setDev(d => x.some(y => y.dev === d) ? d : x[0]?.dev ?? ''); });
  useEffect(() => { look(); const i = setInterval(look, 3000); return () => clearInterval(i); }, []);
  const save = async () => { setBusy(true); setMsg(null); try { const r = await api('save', { dev, html: await reportHTML(), data: reportData(), row: reportRow() }); setMsg({ path: r.path, sum: r.sum, own: t.find(x => x.dev === dev)?.own }); } catch (e) { setMsg({ text: e.message }); } setBusy(false); };
  return <Split>
    <Section title={T('Handover details', 'مشخصات تحویل')}><div class="fields">
      <label>{T('Asset tag', 'کد اموال')}<input dir="auto" value={f.tag} onInput={set('tag')} /></label><label>{T('Technician', 'نام تکنسین')}<input dir="auto" value={f.tech} onInput={set('tech')} /></label>
      <label class="wide">{T('Note', 'توضیح')}<input dir="auto" value={f.note} onInput={set('note')} /></label></div><p class="muted">{T(<>{L('Alt+Shift')} switches the keyboard between English and Persian.</>, <>{L('Alt+Shift')} زبان کیبورد را بین فارسی و انگلیسی عوض می‌کند.</>)}</p></Section>
    <Section title={T('Save to USB', 'ذخیره روی فلش')}>
      {t && !t.length ? <p>{T(<>No USB stick to save to was found. Connect one formatted as {L('FAT32')} or {L('exFAT')}.</>, <>فلشی برای ذخیره پیدا نشد. یک فلش با فرمت {L('FAT32')} یا {L('exFAT')} وصل کنید.</>)}</p> : <p>{T(<>Saves this machine's report and adds a row to {L('devices.csv')}, a list of every machine tested. It opens in Excel.</>, <>گزارش این دستگاه و یک ردیف در فایل {L('devices.csv')} ذخیره می‌شود. این فایل با اکسل باز می‌شود و فهرست همه دستگاه‌های تست‌شده است.</>)}</p>}
      {t?.length > 1 && <label class="pick">{T('Save to', 'محل ذخیره')}<select value={dev} onChange={e => setDev(e.target.value)}>{t.map(x => <option value={x.dev}>{x.own ? T('This stick', 'همین فلش') : L(x.label || x.dev)} ({L(x.gb + ' GB')})</option>)}</select></label>}
      <div class="row"><button class="primary" disabled={!dev || busy} onClick={save}>{busy ? T('Saving', 'در حال ذخیره') : T('Save report', 'ذخیره گزارش')}</button> <button onClick={async () => setView(await reportHTML())}>{T('Preview report', 'پیش‌نمایش گزارش')}</button></div>{msg && <p class={msg.path ? 'good' : 'warn'} role="status">{!msg.path ? msg.text : <>{T(<>Report saved to {L(msg.path)}.</>, <>گزارش در {L(msg.path)} ذخیره شد.</>)} {msg.own
        ? T('Shut the machine down before you remove this stick.', 'قبل از جدا کردن این فلش، دستگاه را خاموش کنید.')
        : T('You can remove that stick now.', 'حالا می‌توانید آن فلش را جدا کنید.')}</>}</p>}{msg?.sum && <p class="muted">{T('Fingerprint of this report (SHA-256). Any later change to the file changes it, so keep it in your own records too:', 'اثر انگشت این گزارش (SHA-256). هر تغییری در فایل آن را عوض می‌کند، پس در سیستم خودتان هم ثبتش کنید:')} <span class="sum" dir="ltr">{msg.sum}</span></p>}
    </Section>
    {view && <div class="preview" role="dialog" aria-label={T('Report preview', 'پیش‌نمایش گزارش')}><button class="primary" autofocus onClick={() => setView(null)}>{T('Close preview', 'بستن پیش‌نمایش')}</button><iframe sandbox="allow-same-origin" srcdoc={view} onLoad={e => { const w = e.currentTarget.contentWindow; guardKeys(w); w.addEventListener('keydown', k => { if (k.key === 'Escape') setView(null); }); }} title={T('Report preview', 'پیش‌نمایش گزارش')} /></div>}
    <section class="summary"><h2>{T('Results', 'خلاصه نتیجه')}</h2><table><tbody>{parts.value.map(p => <tr class={p.level}><th>{p.name}</th><td class="st"><Icon s={p.level} />{p.level === p.show ? p.word : WORD[p.level]}</td><td>{p.reasons.map(r => r.text).join(' ')}</td></tr>)}</tbody></table></section>
    <Specs title={T('Machine', 'دستگاه')} rows={[[T('Maker', 'سازنده'), L(s.vendor)], [T('Model', 'مدل'), L(s.product)], [T('Type', 'نوع'), { laptop: T('Laptop', 'لپ‌تاپ'), allinone: T('All-in-one', 'آل‌این‌وان'), mini: T('Mini PC', 'مینی‌پی‌سی') }[s.form] ?? T('Desktop', 'کیس رومیزی')], [T('Clock', 'ساعت دستگاه'), s.clockWrong ? CLOCK() : ''], [T('Serial number', 'سریال'), L(s.serial || '?')], [T('Motherboard', 'مادربرد'), L(s.board)], [L('BIOS'), L(`${s.bios} (${s.biosDate})`)], [L('TPM'), s.tpm ? L(s.tpm) : T('Not found', 'پیدا نشد')], [L('Secure Boot'), { on: T('On', 'روشن'), off: T('Off', 'خاموش') }[s.secureBoot] ?? (s.uefi ? T('Unknown', 'نامشخص') : T('Started in legacy BIOS mode', 'بوت با BIOS قدیمی'))], [T('Windows licence', 'لایسنس ویندوز'), s.winKeyTail ? T(`In firmware, …-${s.winKeyTail}`, `روی مادربرد هست، ${L('…-' + s.winKeyTail)}`) : T('Not found in firmware', 'روی مادربرد پیدا نشد')], [T('App', 'برنامه'), L(`${APP_NAME} ${version.value}`)], [T('Author', 'نویسنده'), L(APP_AUTHOR)]]} />
  </Split>;
}
