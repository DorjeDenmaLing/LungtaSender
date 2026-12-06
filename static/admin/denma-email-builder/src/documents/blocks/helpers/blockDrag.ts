// denma: dragging a block by its handle within its list (TuneMenu, EditorChildrenIds).
import { createContext, PointerEvent, useEffect, useRef, useState } from 'react';

// Starts dragging a block by its handle, within the list of blocks it's in.
export const BlockDragContext = createContext<(id: string, event: PointerEvent<HTMLElement>) => void>(() => {});

// The nearest ancestor of el that scrolls vertically.
export function scrollParent(el: HTMLElement): HTMLElement {
  for (let p = el.parentElement; p; p = p.parentElement) {
    const o = getComputedStyle(p).overflowY;
    if ((o === 'auto' || o === 'scroll') && p.scrollHeight > p.clientHeight) {
      return p;
    }
  }
  return (el.ownerDocument.scrollingElement as HTMLElement) || el.ownerDocument.documentElement;
}

// The part of win's page on screen, in its own coordinates, when it's in a frame.
export function onScreen(win: Window) {
  let top = 0;
  let bottom = win.innerHeight;
  try {
    const f = win.parent !== win ? win.frameElement?.getBoundingClientRect() : null;
    if (f) {
      top = Math.max(top, -f.top);
      bottom = Math.min(bottom, win.parent.innerHeight - f.top);
    }
  } catch {
    // A frame of another origin: its own window.
  }
  return { top, bottom };
}

// scrollPage scrolls the page win is framed in by step, giving how far it moved.
export function scrollPage(win: Window, step: number) {
  try {
    if (win.parent === win) {
      return 0;
    }
    const was = win.parent.scrollY;
    win.parent.scrollBy(0, step);
    return win.parent.scrollY - was;
  } catch {
    return 0;
  }
}

// The order with block id dropped at height y: before the first other block whose middle is below it.
function dropAt(ids: string[], nodes: Map<string, HTMLElement>, id: string, y: number) {
  const others = ids.filter((c) => c !== id);
  let i = others.findIndex((c) => {
    const r = nodes.get(c)?.getBoundingClientRect();
    return !!r && y < (r.top + r.bottom) / 2;
  });
  if (i < 0) {
    i = others.length;
  }
  const order = [...others];
  order.splice(i, 0, id);
  const same = order.every((c, k) => c === ids[k]);
  let mark = '';
  if (!same) {
    mark = i < others.length ? `${others[i]}:before` : `${others[others.length - 1]}:after`;
  }
  return { order, same, mark };
}

// useBlockDrag drags a list's blocks by their handles: drag starts one, mark is where it would go
// ("<id>:before" or "<id>:after"), nodeRef(id) registers each block's element.
export function useBlockDrag(childrenIds: string[] | null | undefined, onMove: (id: string, order: string[]) => void) {
  const [mark, setMark] = useState('');
  const nodes = useRef(new Map<string, HTMLElement>());
  const refs = useRef(new Map<string, (n: HTMLElement | null) => void>());
  const latest = useRef({ childrenIds, onMove });
  latest.current = { childrenIds, onMove };
  const stop = useRef(() => {});
  useEffect(() => () => stop.current(), []);

  const nodeRef = (id: string) => {
    let r = refs.current.get(id);
    if (!r) {
      r = (n) => {
        if (n) {
          nodes.current.set(id, n);
        } else {
          nodes.current.delete(id);
          refs.current.delete(id);
        }
      };
      refs.current.set(id, r);
    }
    return r;
  };

  // Drags block id until the pointer is let go; Escape, or a change to the list, cancels.
  const drag = (id: string, event: PointerEvent<HTMLElement>) => {
    const ids = childrenIds;
    if (event.button !== 0 || !ids?.includes(id)) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    stop.current();
    const handle = event.currentTarget;
    const pointer = event.pointerId;
    const doc = handle.ownerDocument;
    const win = doc.defaultView!;
    const wins = win.parent !== win ? [win, win.parent] : [win];
    const scroller = scrollParent(handle);
    let y = event.clientY;
    let frame = 0;

    const update = () => setMark(dropAt(ids, nodes.current, id, y).mark);
    const scroll = () => {
      const box = scroller === doc.scrollingElement ? { top: 0, bottom: win.innerHeight } : scroller.getBoundingClientRect();
      const vis = onScreen(win);
      const top = Math.max(box.top, vis.top);
      const bottom = Math.min(box.bottom, vis.bottom);
      const step = y < top + 48 ? -12 : y > bottom - 48 ? 12 : 0;
      if (step) {
        const was = scroller.scrollTop;
        scroller.scrollTop += step;
        if (scroller.scrollTop === was) {
          y += scrollPage(win, step);
        }
        update();
      }
      frame = win.requestAnimationFrame(scroll);
    };
    const move = (e: globalThis.PointerEvent) => {
      if (e.pointerId === pointer) {
        y = e.clientY;
        update();
      }
    };
    const finish = () => {
      doc.removeEventListener('pointermove', move);
      doc.removeEventListener('pointerup', done);
      doc.removeEventListener('pointercancel', done);
      handle.removeEventListener('lostpointercapture', done);
      wins.forEach((w) => w.removeEventListener('keydown', key, true));
      win.cancelAnimationFrame(frame);
      if (handle.hasPointerCapture(pointer)) {
        handle.releasePointerCapture(pointer);
      }
      stop.current = () => {};
      setMark('');
    };
    const done = (e: globalThis.PointerEvent) => {
      if (e.pointerId !== pointer) {
        return;
      }
      finish();
      const now = latest.current.childrenIds || [];
      if (e.type !== 'pointerup' || now.length !== ids.length || now.some((c, k) => c !== ids[k])) {
        return;
      }
      const { order, same } = dropAt(ids, nodes.current, id, e.clientY);
      if (!same) {
        latest.current.onMove(id, order);
      }
    };
    const key = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        finish();
      }
    };
    handle.setPointerCapture(pointer);
    doc.addEventListener('pointermove', move);
    doc.addEventListener('pointerup', done);
    doc.addEventListener('pointercancel', done);
    handle.addEventListener('lostpointercapture', done);
    wins.forEach((w) => w.addEventListener('keydown', key, true));
    frame = win.requestAnimationFrame(scroll);
    stop.current = finish;
  };

  return { drag, mark, nodeRef };
}
