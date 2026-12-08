// denma: the block list on the left: every block, those in containers and columns too; a click chooses one, a drag or its Move menu moves it.
import React, { useEffect, useMemo, useRef, useState } from 'react';

import { ChevronRight, CloseOutlined, ExpandMore, MoreVert, ViewColumnOutlined } from '@mui/icons-material';
import { Box, Drawer, IconButton, Menu, MenuItem, Stack, Tooltip, Typography } from '@mui/material';

import { onScreen, scrollPage } from '../../documents/blocks/helpers/blockDrag';
import { BUTTONS } from '../../documents/blocks/helpers/EditorChildrenIds/AddBlockMenu/buttons';
import { blockNodes } from '../../documents/editor/blockNodes';
import {
  setBlockListOpen,
  setDocument,
  setHoveredBlockId,
  setSelectedBlockId,
  setSelectedBlockIdOnly,
  useBlockListOpen,
  useDocument,
  useSelectedBlockId,
  useSelectedMainTab,
} from '../../documents/editor/EditorContext';

import { setMovedFromList } from '../../documents/blocks/Text/TextEditor';
import { bothFit } from '../denmaPanels';

import { childLists, getList, ListKey, moveBlock, parentOf, Row, rows, summary, within } from './tree';

export const BLOCK_LIST_WIDTH = 280;

// The width up to which the list opens over the e-mail.
const PHONE = 600;
const INDENT = 16;
const START_DRAG = 4;

const LABELS: Record<string, string> = { Html: 'HTML' };
const TYPES: Record<string, { label: string; icon: JSX.Element }> = Object.fromEntries(
  BUTTONS.map((b) => [b.block().type, { label: LABELS[b.block().type] ?? b.label, icon: b.icon }])
);

type Drop = { key: ListKey; index: number; row: number; side: 'before' | 'after' | 'into' };
type Move = { label: string; key: ListKey; index: number };
type BlockRow = Extract<Row, { kind: 'block' }>;

const isPhone = () => window.innerWidth <= PHONE;

// rowKey identifies a row: a block's id, or a column's list key.
const rowKey = (r: Row) => (r.kind === 'block' ? r.id : r.key);

export default function BlockList() {
  const open = useBlockListOpen();
  const tab = useSelectedMainTab();
  const doc = useDocument();
  const selected = useSelectedBlockId();
  const [collapsed, setCollapsed] = useState<Set<string>>(new Set());
  const [dragId, setDragId] = useState<string | null>(null);
  const [drop, setDrop] = useState<Drop | null>(null);
  const [focus, setFocus] = useState<string | null>(null);
  const els = useRef<(HTMLElement | null)[]>([]);
  const endEl = useRef<HTMLElement | null>(null);
  const scroller = useRef<HTMLElement | null>(null);
  const dragged = useRef(false);
  const [menu, setMenu] = useState<{ id: string; at: HTMLElement } | null>(null);
  const refocus = useRef<string | null>(null);
  const docRef = useRef(doc);
  docRef.current = doc;

  const list = useMemo(() => rows(doc, collapsed), [doc, collapsed]);

  // A block chosen: its containers opened, and its row shown.
  useEffect(() => {
    if (!open || !selected || !doc[selected]) return;
    const shut = new Set(collapsed);
    let changed = false;
    for (let p = parentOf(doc, selected); p && p.key !== 'root'; p = parentOf(doc, p.key.split(':')[0])) {
      for (const k of [p.key, p.key.split(':')[0]]) {
        if (shut.delete(k)) changed = true;
      }
    }
    if (changed) setCollapsed(shut);
  }, [selected, open]);
  const shown = useRef('');
  useEffect(() => {
    const i = list.findIndex((r) => r.kind === 'block' && r.id === selected);
    if (i < 0 || shown.current === `${selected}|${open}`) return; // each chosen block's row is scrolled to once
    shown.current = `${selected}|${open}`;
    els.current[i]?.scrollIntoView({ block: 'nearest' });
  }, [selected, open, list.length]);
  useEffect(() => {
    if (!open || tab !== 'editor') setHoveredBlockId(null);
  }, [open, tab]);
  // A block moved from its menu or the keyboard keeps the focus.
  useEffect(() => {
    const id = refocus.current;
    if (!id) return;
    refocus.current = null;
    const i = list.findIndex((r) => r.kind === 'block' && r.id === id);
    setFocus(id);
    els.current[i]?.focus();
    els.current[i]?.scrollIntoView({ block: 'nearest' });
  }, [list]);

  if (!open || tab !== 'editor') return null;

  const toggle = (k: string) => {
    const next = new Set(collapsed);
    if (!next.delete(k)) next.add(k);
    setCollapsed(next);
  };

  // choose selects a block and scrolls the e-mail to it.
  const choose = (id: string) => {
    setMovedFromList(null);
    setSelectedBlockId(id);
    if (isPhone()) setBlockListOpen(false, false);
    requestAnimationFrame(() => blockNodes.get(id)?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }));
  };

  // place moves a block to index in list key, chooses it, and opens what it went into.
  const place = (id: string, key: ListKey, index: number) => {
    const changed = moveBlock(docRef.current, id, key, index);
    if (!changed) return false;
    setDocument(changed);
    if (bothFit()) setSelectedBlockId(id);
    else setSelectedBlockIdOnly(id);
    const owner = key === 'root' ? null : key;
    if (owner && (collapsed.has(owner) || collapsed.has(owner.split(':')[0]))) {
      const next = new Set(collapsed);
      next.delete(owner);
      next.delete(owner.split(':')[0]);
      setCollapsed(next);
    }
    return true;
  };

  // movesOf are the places a block's menu offers: up and down its list, into the block above or below, out of what it's in.
  const movesOf = (r: BlockRow): Move[] => {
    const ids = getList(doc, r.key);
    const out: Move[] = [];
    if (r.index > 0) out.push({ label: 'Up', key: r.key, index: r.index - 1 });
    if (r.index < ids.length - 1) out.push({ label: 'Down', key: r.key, index: r.index + 2 });
    const into = (id: string | undefined, where: string, end: boolean) => {
      if (!id) return;
      const lists = childLists(doc, id);
      lists.forEach((k, n) => out.push({
        label: lists.length > 1 ? `Into column ${n + 1} of the columns ${where}` : `Into the container ${where}`,
        key: k,
        index: end ? getList(doc, k).length : 0,
      }));
    };
    into(ids[r.index - 1], 'above', true);
    into(ids[r.index + 1], 'below', false);
    if (r.key !== 'root') {
      const [owner, col] = r.key.split(':');
      const p = parentOf(doc, owner);
      if (p) out.push({ label: col === undefined ? 'Out of the container' : `Out of column ${Number(col) + 1}`, key: p.key, index: p.index + 1 });
    }
    return out;
  };

  // moveBy moves a block from its menu or the keyboard, keeping the focus on its row.
  const moveBy = (id: string, m: Move) => {
    if (docRef.current !== doc) return;
    refocus.current = id;
    setMovedFromList(id);
    if (!place(id, m.key, m.index)) {
      refocus.current = null;
      setMovedFromList(null);
    }
  };

  // dropAt is where a block dragged to height y would go, or null where it can't.
  const dropAt = (id: string, y: number): Drop | null => {
    const end = endEl.current?.getBoundingClientRect();
    const rootLen = getList(doc, 'root').length;
    if (end && y >= end.top) return { key: 'root', index: rootLen, row: list.length, side: 'before' };
    let i = list.findIndex((_, k) => {
      const r = els.current[k]?.getBoundingClientRect();
      return !!r && y < r.bottom;
    });
    if (i < 0) return { key: 'root', index: rootLen, row: list.length, side: 'before' };
    const r = list[i];
    const box = els.current[i]!.getBoundingClientRect();
    const f = (y - box.top) / box.height;
    if (r.kind === 'column') {
      return within(doc, r.key, id) ? null : { key: r.key, index: getList(doc, r.key).length, row: i, side: 'into' };
    }
    if (r.id === id || within(doc, r.key, id)) return null;
    const type = (doc[r.id] as any)?.type;
    const open = r.lists.length > 0 && !collapsed.has(r.id);
    if (type === 'Container' && f >= 0.3 && (open || f <= 0.7)) {
      return { key: r.id, index: getList(doc, r.id).length, row: i, side: 'into' };
    }
    if (f < 0.5 || (open && f < 0.3)) return { key: r.key, index: r.index, row: i, side: 'before' };
    if (open) return null;
    return { key: r.key, index: r.index + 1, row: i, side: 'after' };
  };

  // startDrag follows a pointer pressed on a block's row: a move past a few pixels drags it.
  const startDrag = (id: string, ev: React.PointerEvent<HTMLElement>) => {
    if (ev.button !== 0) return;
    const el = ev.currentTarget;
    const pointer = ev.pointerId;
    const y0 = ev.clientY;
    const win = el.ownerDocument.defaultView!;
    let y = y0;
    let on = false;
    let frame = 0;
    let target: Drop | null = null;
    dragged.current = false;

    // Near the top or bottom of the part of the list on screen, the list scrolls, and once it can't, the admin page.
    const scroll = () => {
      const s = scroller.current;
      if (s) {
        const b = s.getBoundingClientRect();
        const vis = onScreen(win);
        const top = Math.max(b.top, vis.top);
        const bottom = Math.min(b.bottom, vis.bottom);
        const step = y < top + 32 ? -8 : y > bottom - 32 ? 8 : 0;
        if (step) {
          const was = s.scrollTop;
          s.scrollTop += step;
          if (s.scrollTop === was) y += scrollPage(win, step);
          target = dropAt(id, y);
          setDrop(target);
        }
      }
      frame = win.requestAnimationFrame(scroll);
    };
    const move = (e: PointerEvent) => {
      if (e.pointerId !== pointer) return;
      y = e.clientY;
      if (!on && Math.abs(y - y0) < START_DRAG) return;
      if (!on) {
        on = true;
        dragged.current = true;
        el.setPointerCapture(pointer);
        setDragId(id);
        frame = win.requestAnimationFrame(scroll);
      }
      target = dropAt(id, y);
      setDrop(target);
    };
    const finish = () => {
      el.ownerDocument.removeEventListener('pointermove', move);
      el.ownerDocument.removeEventListener('pointerup', up);
      el.ownerDocument.removeEventListener('pointercancel', cancel);
      win.removeEventListener('keydown', key, true);
      win.cancelAnimationFrame(frame);
      if (el.hasPointerCapture(pointer)) el.releasePointerCapture(pointer);
      setDragId(null);
      setDrop(null);
      win.setTimeout(() => { dragged.current = false; }, 0); // after the click that ends a drag
    };
    const up = (e: PointerEvent) => {
      if (e.pointerId !== pointer) return;
      finish();
      // Nothing moves if the e-mail changed during the drag.
      if (!on || !target || docRef.current !== doc) return;
      place(id, target.key, target.index);
    };
    const cancel = (e: PointerEvent) => e.pointerId === pointer && finish();
    const key = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && on) {
        e.preventDefault();
        e.stopPropagation();
        target = null;
        finish();
      }
    };
    el.ownerDocument.addEventListener('pointermove', move);
    el.ownerDocument.addEventListener('pointerup', up);
    el.ownerDocument.addEventListener('pointercancel', cancel);
    win.addEventListener('keydown', key, true);
  };

  // onKey moves through the rows with the arrow keys, opens and closes with right and left (left again goes to the row it's in),
  // and chooses with Enter; Alt+up and Alt+down move a block, and Shift+F10 or the menu key opens its Move menu.
  const onKey = (i: number, ev: React.KeyboardEvent) => {
    const r = list[i];
    const k = rowKey(r);
    if (r.kind === 'block' && ev.altKey && (ev.key === 'ArrowUp' || ev.key === 'ArrowDown')) {
      const m = movesOf(r).find((x) => x.label === (ev.key === 'ArrowUp' ? 'Up' : 'Down'));
      if (m) moveBy(r.id, m);
      ev.preventDefault();
      return;
    }
    if (r.kind === 'block' && (ev.key === 'ContextMenu' || (ev.shiftKey && ev.key === 'F10'))) {
      setMenu({ id: r.id, at: ev.currentTarget as HTMLElement });
      ev.preventDefault();
      return;
    }
    const hasKids = r.kind === 'column' || r.lists.length > 0;
    const go = (j: number) => {
      if (j < 0 || j >= list.length) return;
      setFocus(rowKey(list[j]));
      els.current[j]?.focus();
    };
    switch (ev.key) {
      case 'ArrowDown': go(i + 1); break;
      case 'ArrowUp': go(i - 1); break;
      case 'Home': go(0); break;
      case 'End': go(list.length - 1); break;
      case 'ArrowRight': if (hasKids && collapsed.has(k)) toggle(k); else go(i + 1); break;
      case 'ArrowLeft':
        if (hasKids && !collapsed.has(k)) toggle(k);
        else {
          let j = i - 1;
          while (j >= 0 && list[j].depth >= r.depth) j -= 1;
          go(j);
        }
        break;
      case 'Enter':
      case ' ':
        choose(r.kind === 'block' ? r.id : r.key.split(':')[0]);
        break;
      default:
        return;
    }
    ev.preventDefault();
  };

  const focusKey = focus && list.some((r) => rowKey(r) === focus) ? focus : selected && list.some((r) => rowKey(r) === selected) ? selected : list[0] ? rowKey(list[0]) : null;
  const line = (side: 'before' | 'after', depth: number) => (
    <Box className="denma-block-drop" sx={{ position: 'absolute', left: 8 + depth * INDENT, right: 8, [side === 'before' ? 'top' : 'bottom']: -1, height: 2, bgcolor: 'primary.main', pointerEvents: 'none' }} />
  );

  return (
    <Drawer
      variant="persistent"
      anchor="left"
      className="denma-block-list"
      open
      sx={{ width: BLOCK_LIST_WIDTH }}
      PaperProps={{ style: { position: 'absolute', zIndex: 0 } }}
    >
      <Stack direction="row" alignItems="center" justifyContent="space-between" sx={{ width: BLOCK_LIST_WIDTH, height: 49, flexShrink: 0, borderBottom: 1, borderColor: 'divider', pl: 2, pr: 1 }}>
        <Typography variant="subtitle2" component="h2">Blocks</Typography>
        <Tooltip title="Close the block list">
          <IconButton size="small" aria-label="Close the block list" onClick={() => setBlockListOpen(false)}>
            <CloseOutlined fontSize="small" />
          </IconButton>
        </Tooltip>
      </Stack>
      <Box
        ref={scroller}
        role="tree"
        aria-label="Blocks"
        sx={{ width: BLOCK_LIST_WIDTH, flexGrow: 1, overflow: 'auto', py: 1, userSelect: 'none' }}
        onPointerLeave={() => setHoveredBlockId(null)}
      >
        {list.map((r, i) => {
          const k = rowKey(r);
          const block = r.kind === 'block' ? (doc[r.id] as any) : null;
          const t = block ? TYPES[block.type] : null;
          const hasKids = r.kind === 'column' || r.lists.length > 0;
          const isOpen = hasKids && !collapsed.has(k);
          const isSel = r.kind === 'block' && r.id === selected;
          const text = r.kind === 'block' ? summary(doc, r.id) : '';
          const label = r.kind === 'block' ? t?.label ?? block?.type : `Column ${r.n + 1}`;
          return (
            <Box
              key={k}
              ref={(el: HTMLElement | null) => { els.current[i] = el; }}
              role="treeitem"
              aria-level={r.depth + 1}
              aria-selected={isSel}
              aria-expanded={hasKids ? isOpen : undefined}
              aria-label={text ? `${label}: ${text}` : label}
              tabIndex={k === focusKey ? 0 : -1}
              className="denma-block-row"
              data-row={k}
              data-drop={drop?.row === i ? drop.side : undefined}
              onKeyDown={(ev) => onKey(i, ev)}
              onFocus={() => setFocus(k)}
              onPointerDown={r.kind === 'block' ? (ev) => startDrag(r.id, ev) : undefined}
              onPointerEnter={() => setHoveredBlockId(r.kind === 'block' ? r.id : null)}
              onClick={() => {
                if (dragged.current) {
                  dragged.current = false;
                  return;
                }
                choose(r.kind === 'block' ? r.id : r.key.split(':')[0]);
              }}
              sx={{
                position: 'relative',
                display: 'flex',
                alignItems: 'center',
                gap: 0.5,
                height: 32,
                pl: `${4 + r.depth * INDENT}px`,
                pr: 1,
                mx: 0.5,
                borderRadius: 1,
                cursor: r.kind === 'block' ? 'grab' : 'pointer',
                opacity: r.kind === 'block' && dragId === r.id ? 0.4 : 1,
                bgcolor: isSel ? 'rgba(0,121,204,0.12)' : drop?.row === i && drop.side === 'into' ? 'rgba(0,121,204,0.08)' : undefined,
                outline: drop?.row === i && drop.side === 'into' ? '2px solid rgba(0,121,204,1)' : undefined,
                outlineOffset: '-2px',
                '&:hover': { bgcolor: isSel ? 'rgba(0,121,204,0.16)' : 'action.hover' },
                '&:hover .denma-row-move, &:focus-visible .denma-row-move': { opacity: 1 },
                '&:focus-visible': { outline: '2px solid rgba(0,121,204,1)', outlineOffset: '-2px' },
              }}
            >
              {drop?.row === i && drop.side !== 'into' && line(drop.side, r.depth)}
              <Box sx={{ width: 24, flexShrink: 0, display: 'flex', justifyContent: 'center' }}>
                {hasKids && (
                  <IconButton
                    size="small"
                    tabIndex={-1}
                    aria-label={isOpen ? 'Close' : 'Open'}
                    sx={{ p: 0.25 }}
                    onPointerDown={(ev) => ev.stopPropagation()}
                    onClick={(ev) => { ev.stopPropagation(); toggle(k); }}
                  >
                    {isOpen ? <ExpandMore fontSize="small" /> : <ChevronRight fontSize="small" />}
                  </IconButton>
                )}
              </Box>
              <Box sx={{ display: 'flex', color: 'text.secondary', '& svg': { fontSize: 18 } }}>
                {r.kind === 'block' ? t?.icon : <ViewColumnOutlined />}
              </Box>
              <Typography variant="body2" noWrap sx={{ flexShrink: 0, fontWeight: isSel ? 600 : 400 }}>{label}</Typography>
              {text && (
                <Typography variant="body2" noWrap sx={{ color: 'text.secondary', minWidth: 0 }}>
                  {text}
                </Typography>
              )}
              {r.kind === 'block' && (
                <IconButton
                  size="small"
                  tabIndex={-1}
                  className="denma-row-move"
                  aria-label="Move"
                  aria-haspopup="menu"
                  sx={{ p: 0.25, ml: 'auto', flexShrink: 0, opacity: isSel || menu?.id === r.id ? 1 : 0, '@media (pointer: coarse)': { opacity: 1 } }}
                  onPointerDown={(ev) => ev.stopPropagation()}
                  onClick={(ev) => { ev.stopPropagation(); setMenu({ id: r.id, at: ev.currentTarget }); }}
                >
                  <MoreVert fontSize="small" />
                </IconButton>
              )}
            </Box>
          );
        })}
        <Box ref={endEl} sx={{ position: 'relative', height: 32, mx: 0.5 }}>
          {drop?.row === list.length && line('before', 0)}
        </Box>
      </Box>
      {menu && (() => {
        const r = list.find((x): x is BlockRow => x.kind === 'block' && x.id === menu.id);
        const moves = r ? movesOf(r) : [];
        const close = () => {
          setMenu(null);
          const i = list.findIndex((x) => x.kind === 'block' && x.id === menu.id);
          window.setTimeout(() => els.current[i]?.focus(), 0); // once the menu has let go of the focus
        };
        return (
          <Menu anchorEl={menu.at} open onClose={close} disableRestoreFocus MenuListProps={{ 'aria-label': 'Move the block' }}>
            {moves.length === 0 && <MenuItem disabled>It can't move</MenuItem>}
            {moves.map((m) => (
              <MenuItem key={m.label} onClick={() => { setMenu(null); moveBy(menu.id, m); }}>{m.label}</MenuItem>
            ))}
          </Menu>
        );
      })()}
    </Drawer>
  );
}
