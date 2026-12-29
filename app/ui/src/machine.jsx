// The exploded drawing of the machine on the home screen. Everything is drawn
// from boxes in one oblique projection; each part is a button.
import { route, L, inv, live, disksOf, mb, gb, WORD, T, lang } from './lib.jsx';

const W = 300, D = 200, CX = 415, CY = 486, KX = 0.86, KY = 0.37;
const P = (x, y, z) => [CX + (x - W / 2 - y + D / 2) * KX, CY + (x + y - (W + D) / 2) * KY - z];
const pts = a => a.map(p => p.map(n => n.toFixed(1)).join()).join(' ');
const shade = { unknown: ['#F2F7FB', '#BCCFE0', '#D3E0EC'], ok: ['#3CC486', '#1C8353', '#27A069'], watch: ['#FF9A4D', '#C65D16', '#E5752A'], bad: ['#F2685C', '#A92E24', '#CF4236'], running: ['#FFD63D', '#C79A00', '#E5B50F'], queued: ['#FFEB9C', '#CDB65A', '#E3CD75'], plate: ['#C9DAE9', '#7F9DBB', '#9DB7CF'], board: ['#2E6A5E', '#173F38', '#21524A'], dark: ['#29445F', '#14283B', '#1D354C'], glass: ['#12263A', '#0B1826', '#0F1F30'] };

function Box({ x, y, w, d, z, h, c }) {
  const [t, l, r] = shade[c], z1 = z + h, X = x + w, Y = y + d;
  return <g>
    <polygon points={pts([P(x, Y, z1), P(X, Y, z1), P(X, Y, z), P(x, Y, z)])} fill={l} />
    <polygon points={pts([P(X, y, z1), P(X, Y, z1), P(X, Y, z), P(X, y, z)])} fill={r} />
    <polygon class="top" points={pts([P(x, y, z1), P(X, y, z1), P(X, Y, z1), P(x, Y, z1)])} fill={t} />
  </g>;
}

// bare leaves out the labels, for the printed report.
export function Machine({ parts, bare }) {
  // A laptop is drawn as a laptop; everything else (tower, mini PC, all-in-one) as a
  // desktop tower with its monitor, keyboard and mouse beside it.
  if (!inv.value.system.laptop) return <DesktopMachine parts={parts} bare={bare} />;
  const i = inv.value, by = Object.fromEntries(parts.map(p => [p.id, p]));
  const laptop = i.system.laptop, bat = (live.value?.batteries ?? i.batteries)[0];
  const lift = laptop ? 122 : 150;
  const base = laptop ? 0 : -50;
  const zBat = 0, zBoard = lift + base, zKeys = lift * 2 + base, zScreen = lift * 3 + base - (laptop ? 0 : 20);
  const c = id => by[id]?.show ?? 'plate';
  const Part = ({ id, children }) => by[id] ? <g class={'part ' + by[id].show} onClick={() => { route.value = id; }}>{children}</g> : null;
  const disks = disksOf(i), sticks = Math.min(Math.max(i.memory.slots.length, 1), 4);
  const keys = [];
  for (let r = 0; r < 5; r++) for (let k = 0; k < 13; k++) if (!(r === 4 && k > 3 && k < 9)) keys.push(<Box x={35 + k * 17.8} y={20 + r * 17.8} w={14.5} d={14.5} z={zKeys + 8} h={4} c={c('keyboard')} />);
  keys.push(<Box x={35 + 4 * 17.8} y={20 + 4 * 17.8} w={14.5 + 4 * 17.8} d={14.5} z={zKeys + 8} h={4} c={c('keyboard')} />);

  // [part, anchor on the drawing, side, label height, value]
  const rtl = lang.value === 'fa', anchor = side => (side === 'r') === rtl ? 'end' : 'start';
  const labels = [
    ['camera', P(150, 6, zScreen + 8), 'l', 62, i.cameras.length ? by.camera?.show === 'unknown' ? T('Detected', 'شناسایی شد') : '' : T('Not detected', 'شناسایی نشد')],
    ['display', P(W - 14, 60, zScreen + 8), 'r', 112, i.displays[0]?.mode ? L(i.displays[0].mode) : ''],
    ['keyboard', P(36, 98, zKeys + 12), 'l', 206, ''],
    ['sound', P(W - 10, 40, zKeys + 8), 'r', 232, ''],
    ['pointer', P(150, D - 24, zKeys + 10), 'l', 286, ''],
    ['gpu', P(243, 84, zBoard + 14), 'r', 384, ''],
    ['cpu', P(182, 78, zBoard + 16), 'r', 438, live.value?.cpuTemp ? L(Math.round(live.value.cpuTemp) + ' °C') : T(`${i.cpu.cores} ${i.cpu.cores === 1 ? 'core' : 'cores'}`, `${L(i.cpu.cores)} هسته`)],
    ['ram', P(42, 120, zBoard + 14), 'l', 440, mb(i.memory.totalMB)],
    ['disk', P(262, 150, zBoard + 14), 'r', 492, disks.length > 2 ? T(`${disks.length} drives`, `${L(disks.length)} دیسک`) : disks.map(d => gb(d.bytes)).join(' + ')],
    ['network', P(272, 40, zBoard + 12), 'r', 330, i.nics.some(n => n.kind === 'wifi') ? T('Wi-Fi', 'وای‌فای') + (i.nics.some(n => n.kind === 'ethernet') ? T(' and wired', ' و کابلی') : '') : i.nics.length ? T('Wired', 'کابلی') : T('Not detected', 'شناسایی نشد')],
    ['ports', P(12, D - 28, zBoard + 12), 'l', 368, ''],
    ['battery', P(30, 150, zBat + 18), 'l', 560, bat?.health != null ? L(Math.round(bat.health) + '%') + T(' of original', ' روز اول') : ''],
  ];
  return <svg class="machine" viewBox={bare ? '185 10 460 590' : '-42 0 922 612'} role="group" aria-label={T('Map of the machine\'s parts', 'نقشه قطعات دستگاه')}>
    <g class="guides">{[[0, D], [W, D], [W, 0]].map(([x, y]) => { const a = P(x, y, laptop ? zBat : zBoard), b = P(x, y, zScreen); return <line x1={a[0]} y1={a[1]} x2={b[0]} y2={b[1]} />; })}</g>
    {laptop && <g class="layer l0">
      <Box x={0} y={0} w={W} d={D} z={zBat} h={8} c="plate" />
      <Part id="battery">{[0, 1, 2].map(n => <Box x={22 + n * 87} y={86} w={82} d={94} z={zBat + 8} h={10} c={c('battery')} />)}</Part>
    </g>}
    <g class="layer l1">
      <Box x={0} y={0} w={W} d={D} z={zBoard} h={6} c="board" />
      <Part id="network"><Box x={244} y={26} w={34} d={30} z={zBoard + 6} h={5} c={c('network')} /></Part>
      <g class="fan"><ellipse cx={P(62, 50, zBoard + 12)[0]} cy={P(62, 50, zBoard + 7)[1]} rx={50} ry={21.5} fill="#14283B" /><ellipse cx={P(62, 50, zBoard + 12)[0]} cy={P(62, 50, zBoard + 13)[1]} rx={50} ry={21.5} fill="#3B5A78" /><ellipse cx={P(62, 50, zBoard + 12)[0]} cy={P(62, 50, zBoard + 13)[1]} rx={15} ry={6.5} fill="#14283B" /></g>
      <Box x={96} y={56} w={52} d={12} z={zBoard + 6} h={5} c="dark" />
      <Part id="cpu"><Box x={146} y={38} w={58} d={58} z={zBoard + 6} h={5} c="plate" /><Box x={155} y={47} w={40} d={40} z={zBoard + 11} h={6} c={c('cpu')} /></Part>
      <Part id="gpu"><Box x={222} y={66} w={42} d={36} z={zBoard + 6} h={7} c={c('gpu')} /></Part>
      <Part id="ram">{Array.from({ length: sticks }, (_, n) => <Box x={36} y={108 + n * (sticks > 2 ? 14 : 26)} w={118} d={sticks > 2 ? 9 : 18} z={zBoard + 6} h={i.memory.slots[n]?.sizeMB || !i.memory.slots.length ? 9 : 2} c={i.memory.slots[n]?.sizeMB || !i.memory.slots.length ? c('ram') : 'dark'} />)}</Part>
      <Part id="disk">{(disks.length ? disks : [0]).slice(0, 2).map((_, n) => <Box x={182} y={116 + n * 36} w={92} d={26} z={zBoard + 6} h={8} c={disks.length ? c('disk') : 'dark'} />)}</Part>
      <Part id="ports">{[0, 1].map(n => <Box x={4} y={D - 44 + n * 22} w={18} d={14} z={zBoard + 6} h={7} c={c('ports')} />)}</Part>
    </g>
    <g class="layer l2">
      <Box x={0} y={0} w={W} d={D} z={zKeys} h={8} c="plate" />
      <Part id="sound"><Box x={8} y={16} w={14} d={100} z={zKeys + 8} h={2} c={c('sound')} /><Box x={W - 22} y={16} w={14} d={100} z={zKeys + 8} h={2} c={c('sound')} /></Part>
      <Part id="keyboard">{keys}</Part>
      <Part id="pointer"><Box x={98} y={126} w={104} d={60} z={zKeys + 8} h={2} c={c('pointer')} /></Part>
    </g>
    <g class="layer l3">
      <Box x={0} y={0} w={W} d={D} z={zScreen} h={8} c="plate" />
      <Part id="display"><Box x={10} y={14} w={W - 20} d={D - 24} z={zScreen + 8} h={2} c={c('display')} /></Part>
      <Part id="camera"><Box x={140} y={3} w={20} d={8} z={zScreen + 8} h={3} c={c('camera')} /></Part>
    </g>
    {!bare && <Labels by={by} labels={labels} />}
  </svg>;
}

// Labels draws the clickable callouts in two columns, one on each side.
function Labels({ by, labels }) {
  const rtl = lang.value === 'fa', anchor = side => (side === 'r') === rtl ? 'end' : 'start';
  return <g class="labels">{labels.filter(l => by[l[0]]).map(([id, a, side, y, v]) => {
    const x = side === 'r' ? 672 : 158, p = by[id];
    return <g class={'label ' + p.show} tabIndex={0} role="button" aria-label={T(`${p.name}, ${WORD[p.show]}`, `${p.name}، ${WORD[p.show]}`)} onClick={() => { route.value = id; }} onKeyDown={e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); route.value = id; } }}>
      <rect x={side === 'r' ? x : 0} y={y - 24} width={158} height={56} rx={6} class="hit" />
      <polyline points={pts([[x, y], [x + (side === 'r' ? -28 : 28), y], a])} />
      <circle cx={a[0]} cy={a[1]} r={3.5} />
      <text x={side === 'r' ? x + 10 : x - 10} y={y + 1} text-anchor={anchor(side)} class="n">{p.name}</text>
      <text x={side === 'r' ? x + 10 : x - 10} y={y + 21} text-anchor={anchor(side)} class="v">{p.show === 'unknown' ? (v || WORD.unknown) : v && !p.busy ? T(`${p.quick ? 'Passed' : WORD[p.show]}, ${v}`, `${p.quick ? 'قبول' : WORD[p.show]}، ${v}`) : p.word}</text>
    </g>;
  })}</g>;
}

// DesktopMachine draws a desktop PC in the same exploded, oblique-box style as the
// laptop, but with desktop parts: a power supply and drive bays at the base, the
// motherboard with a tall cooler and a graphics card, then the keyboard, mouse and
// speakers, and a monitor on a stand on top. No battery, touchpad or webcam.
function DesktopMachine({ parts, bare }) {
  const i = inv.value, by = Object.fromEntries(parts.map(p => [p.id, p]));
  const c = id => by[id]?.show ?? 'plate';
  const Part = ({ id, children }) => by[id] ? <g class={'part ' + by[id].show} onClick={() => { route.value = id; }}>{children}</g> : null;
  const disks = disksOf(i), sticks = Math.min(Math.max(i.memory.slots.length, 1), 4);
  const lift = 104;
  const zBase = 0, zBoard = lift, zDeck = lift * 2, zMon = lift * 3;
  const keys = [];
  for (let r = 0; r < 5; r++) for (let k = 0; k < 13; k++) if (!(r === 4 && k > 3 && k < 9)) keys.push(<Box x={35 + k * 17.8} y={20 + r * 17.8} w={14.5} d={14.5} z={zDeck + 8} h={4} c={c('keyboard')} />);
  keys.push(<Box x={35 + 4 * 17.8} y={20 + 4 * 17.8} w={14.5 + 4 * 17.8} d={14.5} z={zDeck + 8} h={4} c={c('keyboard')} />);

  const labels = [
    ['display', P(W - 60, 70, zMon + 90), 'r', 118, i.displays[0]?.mode ? L(i.displays[0].mode) : ''],
    ['sound', P(W - 10, 40, zDeck + 20), 'r', 236, ''],
    ['keyboard', P(36, 98, zDeck + 12), 'l', 206, ''],
    ['pointer', P(250, 150, zDeck + 14), 'l', 300, ''],
    ['network', P(272, 40, zBoard + 12), 'r', 320, i.nics.some(n => n.kind === 'wifi') ? T('Wi-Fi', 'وای‌فای') + (i.nics.some(n => n.kind === 'ethernet') ? T(' and wired', ' و کابلی') : '') : i.nics.length ? T('Wired', 'کابلی') : T('Not detected', 'شناسایی نشد')],
    ['gpu', P(243, 150, zBoard + 18), 'r', 388, ''],
    ['cpu', P(182, 78, zBoard + 30), 'r', 456, live.value?.cpuTemp ? L(Math.round(live.value.cpuTemp) + ' °C') : T(`${i.cpu.cores} ${i.cpu.cores === 1 ? 'core' : 'cores'}`, `${L(i.cpu.cores)} هسته`)],
    ['ram', P(42, 120, zBoard + 14), 'l', 440, mb(i.memory.totalMB)],
    ['disk', P(230, 150, zBase + 18), 'l', 496, disks.length > 2 ? T(`${disks.length} drives`, `${L(disks.length)} دیسک`) : disks.map(d => gb(d.bytes)).join(' + ')],
    ['ports', P(12, 150, zBoard + 12), 'l', 552, ''],
  ];
  return <svg class="machine" viewBox={bare ? '150 10 540 600' : '-42 0 922 612'} role="group" aria-label={T('Map of the machine\'s parts', 'نقشه قطعات دستگاه')}>
    <g class="guides">{[[0, D], [W, D], [W, 0]].map(([x, y]) => { const a = P(x, y, zBase), b = P(x, y, zMon); return <line x1={a[0]} y1={a[1]} x2={b[0]} y2={b[1]} />; })}</g>

    {/* base: power supply + drive bays */}
    <g class="layer l0">
      <Box x={0} y={0} w={W} d={D} z={zBase} h={8} c="plate" />
      <Box x={20} y={92} w={120} d={92} z={zBase + 8} h={20} c="dark" />
      <Part id="disk">{(disks.length ? disks : [0]).slice(0, 3).map((_, n) => <Box x={168} y={30 + n * 52} w={120} d={42} z={zBase + 8} h={12} c={disks.length ? c('disk') : 'dark'} />)}</Part>
    </g>

    {/* motherboard */}
    <g class="layer l1">
      <Box x={0} y={0} w={W} d={D} z={zBoard} h={6} c="board" />
      <Part id="network"><Box x={244} y={26} w={34} d={30} z={zBoard + 6} h={5} c={c('network')} /></Part>
      <g class="fan"><ellipse cx={P(62, 50, zBoard + 12)[0]} cy={P(62, 50, zBoard + 7)[1]} rx={50} ry={21.5} fill="#14283B" /><ellipse cx={P(62, 50, zBoard + 12)[0]} cy={P(62, 50, zBoard + 13)[1]} rx={50} ry={21.5} fill="#3B5A78" /><ellipse cx={P(62, 50, zBoard + 12)[0]} cy={P(62, 50, zBoard + 13)[1]} rx={15} ry={6.5} fill="#14283B" /></g>
      <Part id="cpu"><Box x={146} y={38} w={58} d={58} z={zBoard + 6} h={5} c="plate" /><Box x={155} y={47} w={40} d={40} z={zBoard + 11} h={22} c={c('cpu')} /></Part>
      <Part id="ram">{Array.from({ length: sticks }, (_, n) => <Box x={36} y={104 + n * 18} w={118} d={11} z={zBoard + 6} h={24} c={i.memory.slots[n]?.sizeMB || !i.memory.slots.length ? c('ram') : 'dark'} />)}</Part>
      <Part id="gpu"><Box x={150} y={128} w={138} d={44} z={zBoard + 6} h={20} c={c('gpu')} /></Part>
      <Part id="ports">{[0, 1, 2].map(n => <Box x={4} y={D - 58 + n * 18} w={18} d={14} z={zBoard + 6} h={7} c={c('ports')} />)}</Part>
    </g>

    {/* keyboard, mouse, speakers */}
    <g class="layer l2">
      <Box x={0} y={0} w={W} d={D} z={zDeck} h={6} c="plate" />
      <Part id="keyboard">{keys}</Part>
      <Part id="pointer"><Box x={228} y={128} w={46} d={70} z={zDeck + 6} h={14} c={c('pointer')} /></Part>
      <Part id="sound">{[0, 1].map(n => <Box x={8 + n * (W - 30)} y={14} w={22} d={110} z={zDeck + 6} h={6} c={c('sound')} />)}</Part>
    </g>

    {/* monitor on a stand */}
    <g class="layer l3">
      <Box x={110} y={150} w={80} d={34} z={zMon} h={6} c="plate" />
      <Box x={142} y={160} w={16} d={14} z={zMon + 6} h={44} c="dark" />
      <Part id="display">
        <Box x={20} y={150} w={W - 40} d={12} z={zMon + 46} h={118} c="plate" />
        <Box x={28} y={152} w={W - 56} d={6} z={zMon + 52} h={104} c={c('display')} />
      </Part>
    </g>

    {!bare && <Labels by={by} labels={labels} />}
  </svg>;
}
