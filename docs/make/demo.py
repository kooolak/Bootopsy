"""Draws docs/demo.gif and docs/demo-fa.gif: the real interface on a made-up laptop, sped up.
Build the interface first (app/ui/build.sh). Needs Pillow, playwright and Chrome.
usage: demo.py WEBDIR OUTDIR
Author: Kooolak"""
import io, json, math, mimetypes, pathlib, sys
from PIL import Image, ImageDraw
from playwright.sync_api import sync_playwright
WEB, OUT = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
VERSION = '1.4.2'; SIZE = (1366, 768); GIF = (960, 540); SLOT = '0000:00:02.0'
T = lambda en, fa: {'en': en, 'fa': fa}
V = lambda level='unknown', *r: {'level': level, 'reasons': list(r)}
BAT = {'name': 'BAT0', 'maker': 'LGC-LGC4.0', 'model': 'DELL 9JRYT', 'serial': '2417', 'tech': 'Li-poly', 'cycles': 412, 'designWh': 63, 'fullWh': 45.3, 'nowWh': 36.7, 'health': 71.9, 'charge': 81, 'status': 'Not charging', 'volt': 15.6, 'powerW': 0,
       'verdict': V('watch', T('The battery holds 72% of its original capacity.', 'ظرفیت باتری به 72% روز اول رسیده است.'))}
NICS = [{'name': 'wlp0s20f3', 'kind': 'wifi', 'model': '', 'mac': '00:00:5e:00:53:01', 'link': False, 'speed': 0}, {'name': 'enp0s31f6', 'kind': 'ethernet', 'model': '', 'mac': '00:00:5e:00:53:02', 'link': True, 'speed': 1000}]
INV = {'system': {'vendor': 'Dell Inc.', 'product': 'Latitude 5420', 'serial': 'DEMO123', 'board': 'Dell Inc. 0DEMO1', 'bios': '1.38.0', 'biosDate': '06/12/2026', 'laptop': True, 'form': 'laptop', 'virtual': False, 'clockWrong': False, 'uefi': True, 'secureBoot': 'on', 'tpm': '2.0', 'sku': '0A20', 'winKeyTail': '7Q2WK'},
  'cpu': {'model': '11th Gen Intel Core i5-1145G7 @ 2.60GHz', 'sockets': 1, 'cores': 4, 'threads': 8, 'maxMHz': 4400, 'cacheKB': 8192, 'virt': True, 'codeName': 'Tiger Lake', 'signature': 'family 6, model 140, stepping 1', 'microcode': '0xb8', 'features': ['SSE4.2', 'AES', 'AVX', 'AVX2', 'AVX-512', 'SHA'],
          'limits': {'tempC': 100, 'baseMHz': 2600, 'sustainW': 28, 'boostW': 60, 'designW': 28, 'shutdownC': 107}},
  'memory': {'totalMB': 16384, 'maxGB': 64, 'verdict': V(), 'slots': [{'slot': 'DIMM A', 'sizeMB': 16384, 'type': 'DDR4', 'speed': '3200 MT/s', 'rated': '3200 MT/s', 'form': 'SODIMM', 'maker': 'SK Hynix', 'part': 'HMAA2GS6CJR8N-XN', 'serial': '1234'}, {'slot': 'DIMM B', 'sizeMB': 0, 'type': '', 'speed': '', 'rated': '', 'form': '', 'maker': '', 'part': '', 'serial': ''}]},
  'disks': [{'name': 'nvme0n1', 'model': 'SAMSUNG MZVLB512HBJQ-000L7', 'serial': 'S4EMNX0R', 'firmware': '5M2QEXF7', 'bytes': 512110190592, 'kind': 'nvme', 'boot': False, 'smart': True, 'passed': True, 'life': 93, 'hours': 9120, 'cycles': 2210, 'tempC': 39, 'limitC': 81, 'link': 'PCIe 3.0 x4', 'linkMax': 'PCIe 3.0 x4', 'writtenTB': 31.2,
     'attrs': [{'name': T('Spare blocks left', 'بلوک یدکی مانده'), 'value': '100%', 'bad': False}, {'name': T('Media errors', 'خطای حافظه'), 'value': '0', 'bad': False}, {'name': T('Unsafe shutdowns', 'خاموشی ناگهانی'), 'value': '88', 'bad': False}],
     'verdict': V('ok', T('The drive is healthy, with 93% of its rated life left.', 'دیسک سالم است و 93% عمر مفید آن باقی مانده.'))}],
  'batteries': [BAT], 'gpus': [{'name': 'Intel Iris Xe Graphics', 'driver': 'i915', 'slot': SLOT, 'testable': True, 'memoryMB': 0, 'limitC': 100, 'slow': False}],
  'displays': [{'connector': 'eDP-1', 'name': 'LGD LP140WFA', 'mode': '1920x1080', 'inches': 13.9, 'internal': True, 'year': 2021, 'hz': 60}],
  'nics': NICS, 'bluetooth': True, 'cameras': ['Integrated_Webcam_HD'], 'audio': ['HDA Analog'], 'codecs': ['Realtek ALC3204'], 'touch': False, 'touchpad': True}
def temp(t):
    u = t / 14 if t < 14 else 1 if t < 84 else (90 - t) / 6
    return 47 + 24 * u + (min((t - 14) * .9, 15) * (1 if t < 84 else .8) if t > 14 else 0) + math.sin(t * 1.7)
CPU = [{'t': t + 1, 'temp': temp(t), 'mhz': 3500 if t < 14 else 3900 - (t - 14) * 32 if t < 42 else 3010 + math.sin(t) * 40 if t < 84 else 3300, 'watt': 30 if t < 14 else 48 - (t - 14) * .7 if t < 42 else 28} for t in range(90)]
GPU = [{'t': t + 1, 'temp': 48 + 26 * (1 - math.exp(-t / 14)) + math.sin(t * 1.3) * .6, 'mhz': 60, 'watt': 0} for t in range(62)]
def phase(kind, p):
    if kind == 'cpu': return T("Checking each core's calculations", 'بررسی درستی محاسبات هر هسته') if p < .16 else T('Full load on every core, measuring cooling', 'فشار کامل روی همه هسته‌ها و سنجش خنک‌کننده') if p < .84 else T('Checking the calculations again while hot', 'بررسی دوباره محاسبات در حالت داغ')
    if kind == 'gpu': return T('Drawing pictures with known answers', 'کشیدن تصویرهایی با جواب معلوم') if p < .2 else T('Filling video memory and reading it back', 'پر کردن حافظه گرافیک و خواندن دوباره آن') if p < .4 else T('Full load, comparing every picture', 'فشار کامل و مقایسه همه تصویرها')
    if kind == 'ram': return T('Writing patterns and reading them back', 'نوشتن الگوها و خواندن دوباره آن‌ها')
    return T('Reading a sample of the drive', 'خواندن نمونه‌ای از دیسک')
ORDER = [('cpu', '', 96, 12), ('ram', '', 14, 6), ('gpu', SLOT, 62, 8), ('disk', 'nvme0n1', 26, 6)]
DONE = {'cpu': ({'cores': 8, 'maxTemp': 87, 'idleTemp': 47, 'tempLimit': 100, 'maxWatt': 48, 'watt': 27.9, 'sustainedMHz': 3010, 'checks': 412880, 'hardwareErrors': 0, 'battery': False, 'throttle': 0}, T('All 8 threads gave the known correct answers, cold and hot. Peaked at 87 °C, 13 degrees below its own limit.', 'همه 8 رشته پردازشی، سرد و داغ، جواب درست و از پیش معلوم را دادند. دما تا 87 درجه رفت، 13 درجه پایین‌تر از حد مجاز خود پردازنده.'), CPU, []),
  'ram': ({'testedMB': 14912, 'coverage': 91, 'passes': 1, 'patterns': 4, 'errors': 0, 'gbps': 14.6, 'hardwareErrors': 0}, T('No errors in 14.6 GB, 91% of the installed memory.', 'در 14.6 گیگابایت، یعنی 91% از رم نصب‌شده، خطایی پیدا نشد.'), [], [2] * 233),
  'gpu': ({'pixels': 2140000000, 'wrong': 0, 'memWrong': 0, 'memoryMB': 256, 'idleTemp': 48, 'maxTemp': 74, 'tempLimit': 100, 'rate': 60, 'rateMax': 62, 'old': False, 'slow': False}, T('2140 million pixels and 256 MB of video memory were correct, cold and hot.', '2140 میلیون پیکسل و 256 مگابایت حافظه گرافیک، سرد و داغ، درست بود.'), GPU, []),
  'disk': ({'readMBs': 3120, 'readMinMBs': 2890, 'iops': 11800, 'p99ms': .2, 'slow': 0, 'errors': 0, 'scannedGB': 31.4, 'scannedPct': 6.1}, T('A sample of 31.4 GB (6.1% of the drive) was read without errors.', 'نمونه‌ای به اندازه 31.4 گیگابایت (6.1% از دیسک) بدون خطا خوانده شد.'), [], [1] * 400)}
def jobs(at, p):
    """at: how many tests are finished, or None before the start. p: progress of the next one."""
    r = {}
    for n, (kind, target, secs, _) in enumerate(ORDER if at is not None else []):
        m, text, samples, cells = DONE[kind]; done, run = n < at, n == at
        r[f'{kind}:{target}'] = {'kind': kind, 'target': target, 'mode': 'quick', 'state': 'done' if done else 'running' if run else 'queued', 'progress': 1 if done else p if run else 0, 'phase': phase(kind, p) if run else T('', ''),
            'seconds': secs if done else secs * p if run else 0, 'verdict': V('ok', text) if done else V(), 'metrics': m if done else {}, 'samples': samples if done else samples[:int(len(samples) * p)] if run else [], 'cells': cells if done else []}
    return r
ok = lambda en, fa: {'result': 'ok', 'text': T(en, fa)}
HANDS = {'display': ok('No dead pixels or stains.', 'پیکسل سوخته یا لکه ندارد.'), 'keyboard': ok('All 77 keys work.', 'هر 77 کلید کار می‌کند.'), 'pointer': ok('The pointer reaches the whole pad.', 'همه سطح تاچ‌پد کار می‌کند.'), 'sound': ok('Left and right are clear.', 'چپ و راست صدای واضح دارند.'), 'mic': ok('The recording was clear.', 'صدای ضبط‌شده واضح بود.'), 'camera': ok('The picture is clear.', 'تصویر واضح است.'), 'network': ok('Wi-Fi found 9 networks.', 'وای‌فای 9 شبکه پیدا کرد.'), 'ports': ok('3 of 3 ports work.', 'هر 3 پورت کار می‌کند.')}

def record(browser, lang):
    state, frames, mouse = {'jobs': {}, 'temp': 47}, [], [700, 560]
    ctx = browser.new_context(viewport=dict(zip(('width', 'height'), SIZE)), reduced_motion='reduce'); page = ctx.new_page()
    page.on('pageerror', lambda e: sys.exit(f'page error: {e}'))
    def serve(route):
        path = route.request.url.split('/', 3)[3].split('?')[0]
        if path == 'api/inventory': return route.fulfill(json=INV)
        if path == 'api/live': return route.fulfill(json={'version': VERSION, 'jobs': state['jobs'], 'live': {'cpuTemp': state['temp'], 'cpuUtil': 3, 'cpuMHz': 1700, 'cpuWatt': 6, 'memUsedMB': 1450, 'memMB': 16384, 'fans': [2480], 'temps': [{'name': 'Package id 0', 'c': state['temp']}], 'ac': True, 'batteries': [BAT], 'nics': NICS, 'usb': [], 'micLevel': 0, 'throttle': 0, 'clock': '2026-12-29T10:42:00'}})
        if path == 'api/targets': return route.fulfill(json=[{'dev': 'sdb3', 'label': 'HWREPORTS', 'gb': 30, 'own': True}])
        if path.startswith('api/'): return route.fulfill(json={'ok': True})
        f = WEB / (path or 'index.html'); return route.fulfill(body=f.read_bytes(), content_type=mimetypes.guess_type(f.name)[0] or 'font/woff2') if f.exists() else route.fulfill(status=404)
    page.route('**/*', serve)
    # The app asks for news once a second; here it asks faster, so that recording is quick.
    page.add_init_script(f"localStorage.lang=JSON.stringify('{lang}');const s=setTimeout;window.setTimeout=(f,t,...a)=>s(f,t===1000?40:t,...a);addEventListener('DOMContentLoaded',()=>{{const e=document.createElement('style');e.textContent='.meter i{{transition:none!important}}';document.head.append(e)}})")
    def snap(ms, press=False):
        im = Image.open(io.BytesIO(page.screenshot())).convert('RGB').resize(GIF, Image.LANCZOS)
        k = GIF[0] / SIZE[0]; x, y = mouse[0] * k, mouse[1] * k; d = ImageDraw.Draw(im)
        if press: d.ellipse((x - 13, y - 13, x + 13, y + 13), outline='#FFD63D', width=3)
        d.polygon([(x + a, y + b) for a, b in ((0, 0), (0, 17), (4, 13.5), (7, 20), (10, 18.7), (7.2, 12.4), (12.5, 12))], fill='#fff', outline='#0B1E30'); frames.append((im, ms))
    def click(loc, ms=350):
        b = loc.bounding_box(); to = [b['x'] + b['width'] * .5, b['y'] + b['height'] * .6]; a = mouse[:]
        for i in (.45, .8, 1): mouse[:] = [a[0] + (to[0] - a[0]) * i, a[1] + (to[1] - a[1]) * i]; snap(70)
        snap(ms, True); loc.click()
    page.goto('http://bootopsy.test/'); page.wait_for_selector('.nav'); page.evaluate('document.fonts.ready'); page.wait_for_timeout(500)
    snap(1500); click(page.locator('.go'))
    for n, (kind, _, _, steps) in enumerate(ORDER):
        for s in range(steps):
            p = (s + .5) / steps; state['jobs'] = jobs(n, p); state['temp'] = temp(p * 90) if kind == 'cpu' else 55
            page.wait_for_timeout(170); snap(170)
    state['jobs'], state['temp'] = jobs(4, 0), 49; page.wait_for_timeout(250); snap(900)
    nav = page.locator('.nav')
    click(nav.nth(2)); page.wait_for_timeout(200); snap(2300)
    click(nav.nth(5)); page.wait_for_timeout(200); snap(1700)
    page.evaluate("m=>{localStorage.manual=JSON.stringify(m);localStorage.form=JSON.stringify({tag:'IT-0142',tech:'A. Tester',note:''})}", HANDS)
    page.reload(); page.wait_for_selector('.nav'); page.wait_for_timeout(500); snap(2300)
    click(page.locator('.go')); page.wait_for_selector('.row button:nth-of-type(2)'); page.wait_for_timeout(300); snap(700)
    click(page.locator('.row button').nth(1)); page.wait_for_selector('iframe'); page.wait_for_timeout(700); snap(3200)
    ctx.close()
    # One palette for all frames, so that nothing flickers and unchanged parts cost nothing.
    pick = [f for f, _ in frames][::6] + [frames[-1][0]]; sheet = Image.new('RGB', (GIF[0], GIF[1] * len(pick)))
    for i, f in enumerate(pick): sheet.paste(f, (0, i * GIF[1]))
    pal = sheet.quantize(128, method=Image.Quantize.MEDIANCUT); q = [f.quantize(palette=pal, dither=Image.Dither.NONE) for f, _ in frames]
    name = OUT / ('demo.gif' if lang == 'en' else 'demo-fa.gif'); q[0].save(name, save_all=True, append_images=q[1:], duration=[m for _, m in frames], loop=0, optimize=False, disposal=1)
    print(name.name, len(frames), 'frames', sum(m for _, m in frames) / 1000, 's', name.stat().st_size // 1024, 'KB')

with sync_playwright() as p:
    b = p.chromium.launch(channel='chrome')
    for lang in ('en', 'fa'): record(b, lang)
    b.close()
