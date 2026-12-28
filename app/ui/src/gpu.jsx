// Graphics: an automatic test where the stick has a driver, and a look at a moving picture.
import { useEffect, useRef, useState } from 'preact/hooks';
import { inv, jobs, manual, gpusOf, L, mb, nf, T, TT, tx } from './lib.jsx';
import { Result, Section, Specs, Split } from './ui.jsx';
import { JobBar, Line } from './pages.jsx';

const WATCH = 10; // seconds of the moving picture that count as a look

function Moving({ done }) {
  const ref = useRef(), start = useRef(performance.now());
  useEffect(() => {
    const c = ref.current, g = c.getContext('2d'); let id;
    c.width = innerWidth; c.height = innerHeight;
    const draw = now => {
      const t = (now - start.current) / 1000, w = c.width, h = c.height;
      const sky = g.createLinearGradient(0, 0, w, h);
      sky.addColorStop(0, `hsl(${t * 24} 70% 30%)`); sky.addColorStop(1, `hsl(${t * 24 + 140} 70% 45%)`);
      g.fillStyle = sky; g.fillRect(0, 0, w, h);
      g.fillStyle = '#fff'; for (let x = -80 + t * 260 % 80; x < w; x += 80) g.fillRect(x, 0, 3, h);
      g.fillStyle = '#000'; for (let y = -80 + t * 180 % 80; y < h; y += 80) g.fillRect(0, y, w, 3);
      for (let k = 0; k < 7; k++) {
        const a = t * (0.5 + k * 0.13) + k, r = h * 0.09, x = w / 2 + Math.cos(a) * w * 0.33, y = h / 2 + Math.sin(a * 1.3) * h * 0.32;
        g.save(); g.translate(x, y); g.rotate(a * 2); g.fillStyle = `hsl(${k * 51} 90% 60%)`; g.fillRect(-r, -r, r * 2, r * 2); g.strokeStyle = '#fff'; g.lineWidth = 4; g.strokeRect(-r, -r, r * 2, r * 2); g.restore();
      }
      id = requestAnimationFrame(draw);
    };
    id = requestAnimationFrame(draw);
    const end = e => { e.preventDefault(); done((performance.now() - start.current) / 1000); };
    addEventListener('keydown', end); return () => { cancelAnimationFrame(id); removeEventListener('keydown', end); };
  }, []);
  return <div class="fill" onClick={() => done((performance.now() - start.current) / 1000)}><canvas ref={ref} /><p>{T('Look for flicker, wrong blocks of colour, torn or missing pieces', 'دنبال پرش تصویر، بلوک رنگی اشتباه و تکه‌های بریده یا جاافتاده بگردید')}<small>{T(`Watch for ${WATCH} seconds, then click or press a key`, `${L(WATCH)} ثانیه نگاه کنید، بعد کلیک کنید یا کلیدی بزنید`)}</small></p></div>;
}

// Display-only chips of servers and very old machines. They have no 3D part to test.
const PLAIN = ['ast', 'mgag200', 'gma500', 'bochs-drm', 'cirrus', 'udl'];
const why = g => PLAIN.includes(g.driver) ? T('This chip only shows a picture and has no 3D part, so there is nothing more to test than the moving picture below.', 'این تراشه فقط تصویر نشان می‌دهد و بخش سه‌بعدی ندارد؛ پس جز تصویر متحرک پایین چیزی برای تست ندارد.')
  : ['nouveau', 'i915', 'xe', 'amdgpu', 'radeon'].includes(g.driver) ? T('The driver of this card started without its 3D part, so the card cannot be tested here. Use the moving picture below if a monitor is connected to it, and test it under load in Windows.', 'درایور این کارت بدون بخش سه‌بعدی بالا آمد و کارت اینجا قابل تست نیست. اگر نمایشگر به همین کارت وصل است تصویر متحرک پایین را ببینید و کارت را در ویندوز زیر فشار تست کنید.')
  : T('No driver on the stick took over this card, or the app was started with safe graphics. If you chose safe graphics, start again without it. Otherwise use the moving picture below.', 'هیچ درایوری روی فلش این کارت را راه نینداخت یا برنامه با گرافیک امن بالا آمده. اگر گرافیک امن را انتخاب کرده‌اید، دوباره بدون آن بالا بیاورید؛ وگرنه از تصویر متحرک پایین استفاده کنید.');

function Chip({ g, many }) {
  const j = jobs.value['gpu:' + g.slot], m = j?.metrics ?? {}, s = j?.samples ?? [];
  return <Split>
    <Section title={many ? L(g.name) : T('Graphics test', 'تست گرافیک')}>
      {g.testable ? <><p>{T('The chip draws pictures whose every pixel is known in advance, cold and hot, and its memory is filled and read back. One wrong pixel is a fault.', 'تراشه تصویرهایی می‌کشد که جواب تک‌تک پیکسل‌هایش از قبل معلوم است، یک بار سرد و یک بار داغ. حافظه‌اش هم پر و دوباره خوانده می‌شود. حتی یک پیکسل اشتباه یعنی خرابی.')}</p>
        {g.slow && <p>{T(<>Linux's free driver runs this {L('NVIDIA')} card only at its low start-up speed. Wrong pictures and bad memory are found, but heat and full load are not tested.</>, <>درایور آزاد لینوکس این کارت {L('NVIDIA')} را فقط با سرعت پایین اولیه راه می‌اندازد. تصویر اشتباه و خرابی حافظه پیدا می‌شود، ولی دما و فشار کامل تست نمی‌شود.</>)}</p>}
        <JobBar k={'gpu:' + g.slot} quick={T('The quick test takes about a minute, the full test about 6.', 'تست سریع حدود یک دقیقه و تست کامل حدود 6 دقیقه است.')} full=" " />
        {j && !['running', 'queued'].includes(j.state) && j.verdict.reasons.map(r => <p class={['bad', 'watch'].includes(j.verdict.level) ? 'warn' : ''}>{tx(r)}</p>)}
        {s.some(x => x.temp) && <Line data={s.map(x => [x.t, x.temp])} unit="°C" label={T('Graphics temperature', 'دمای گرافیک')} max={120} min={20} warn={g.limitC} />}</>
        : <p>{why(g)}</p>}
    </Section>
    <Specs title={T('Test result', 'نتیجه تست')} rows={m.pixels > 0 ? [[T('Pixels checked', 'پیکسل بررسی‌شده'), nf(m.pixels)], [T('Wrong pictures', 'تصویر اشتباه'), L(m.wrong), m.wrong > 0], [T('Memory checked', 'حافظه بررسی‌شده'), mb(m.memoryMB)], [T('Wrong memory blocks', 'بلوک حافظه اشتباه'), L(m.memWrong), m.memWrong > 0], [T('Highest temperature', 'بیشترین دما'), m.maxTemp ? L(Math.round(m.maxTemp) + ' °C') : T('Not reported', 'گزارش نمی‌شود')]] : []} />
    <Specs title={T('Details', 'مشخصات')} rows={[[T('Model', 'مدل'), L(g.name)], [T('Own memory', 'حافظه اختصاصی'), g.memoryMB ? mb(g.memoryMB) : ''], [T('Temperature limit', 'حد دما'), g.limitC ? L(g.limitC + ' °C') : ''], [T('Driver', 'درایور'), g.driver && L(g.driver)]]} />
  </Split>;
}

export function GpuPage() {
  const all = inv.value.gpus, [on, setOn] = useState(false), [seen, setSeen] = useState(false), auto = gpusOf(inv.value).length;
  return <>
    {on && <Moving done={s => { setSeen(v => v || s >= WATCH); setOn(false); }} />}
    {all.map(g => <Chip g={g} many={all.length > 1} />)}
    <div class="split single"><div>
      <Section title={T('Moving picture', 'تصویر متحرک')}><p>{auto ? T('Optional. Shows faults on the way to the screen, which the test above cannot see.', 'اختیاری است. ایرادهای مسیر تا نمایشگر را نشان می‌دهد که تست بالا نمی‌بیند.') : T('Shows faults of the card and of the way to the screen.', 'ایرادهای کارت و مسیر آن تا نمایشگر را نشان می‌دهد.')}</p><button onClick={() => setOn(true)}>{T('Show the moving picture', 'نمایش تصویر متحرک')}</button></Section>
      {(!auto || seen || manual.value.gpu) && <Result id="gpu" ready={seen} ok={T('The picture is clean', 'تصویر تمیز است')} bad={T('The picture has faults', 'تصویر ایراد دارد')} okText={TT('The moving picture was clean, checked by eye.', 'تصویر متحرک با چشم بررسی شد و تمیز بود.')} badText={TT('The moving picture has faults.', 'تصویر متحرک ایراد دارد.')} />}
    </div></div>
  </>;
}
