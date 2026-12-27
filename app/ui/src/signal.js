// Minimal observable values; components subscribe through useStore().
import { useEffect, useReducer } from 'preact/hooks';
const all = new Set();
export function signal(v) {
  const subs = new Set();
  return {
    get value() { return v; },
    set value(n) { v = n; subs.forEach(f => f(n)); all.forEach(f => f()); },
    subscribe(f) { subs.add(f); return () => subs.delete(f); },
  };
}
export const computed = f => ({ get value() { return f(); } });
export function useStore() {
  const [, tick] = useReducer(n => n + 1, 0);
  useEffect(() => { all.add(tick); return () => all.delete(tick); }, []);
}
