// denma: the e-mail's blocks as a tree, for the block list: its lists, rows, and moving a block between lists.
import { TEditorBlock, TEditorConfiguration } from '../../documents/editor/core';

// A list of blocks: "root" (the e-mail), "<id>" (a Container) or "<id>:<n>" (a column of a Columns block).
export type ListKey = string;

const EMPTY_COLUMNS = [{ childrenIds: [] }, { childrenIds: [] }, { childrenIds: [] }];

// columnsOf is a Columns block's three columns.
const columnsOf = (b: any): { childrenIds: string[] }[] => b?.data?.props?.columns ?? EMPTY_COLUMNS;

// columnsCount is how many of its columns a Columns block shows.
export const columnsCount = (b: any): number => b?.data?.props?.columnsCount ?? 2;

// getList is the ids in a list.
export function getList(doc: TEditorConfiguration, key: ListKey): string[] {
  if (key === 'root') return (doc.root as any)?.data?.childrenIds ?? [];
  const [id, col] = key.split(':');
  const b = doc[id] as any;
  if (col !== undefined) return columnsOf(b)[Number(col)]?.childrenIds ?? [];
  return b?.data?.props?.childrenIds ?? [];
}

// withList is the block that owns a list, with the list set to ids.
function withList(doc: TEditorConfiguration, key: ListKey, ids: string[]): [string, TEditorBlock] {
  if (key === 'root') {
    const root = doc.root as any;
    return ['root', { ...root, data: { ...root.data, childrenIds: ids } }];
  }
  const [id, col] = key.split(':');
  const b = doc[id] as any;
  if (col !== undefined) {
    const columns = columnsOf(b).map((c, i) => (i === Number(col) ? { childrenIds: ids } : { childrenIds: c.childrenIds ?? [] }));
    return [id, { ...b, data: { ...b.data, props: { ...b.data?.props, columns } } }];
  }
  return [id, { ...b, data: { ...b.data, props: { ...b.data?.props, childrenIds: ids } } }];
}

// childLists are the lists a block holds.
export function childLists(doc: TEditorConfiguration, id: string): ListKey[] {
  const b = doc[id] as any;
  if (b?.type === 'Container') return [id];
  if (b?.type === 'ColumnsContainer') return [...Array(columnsCount(b)).keys()].map((i) => `${id}:${i}`);
  return [];
}

// parentOf is the list a block is in, and where.
export function parentOf(doc: TEditorConfiguration, id: string): { key: ListKey; index: number } | null {
  const walk = (key: ListKey): { key: ListKey; index: number } | null => {
    const ids = getList(doc, key);
    const index = ids.indexOf(id);
    if (index >= 0) return { key, index };
    for (const c of ids) {
      for (const k of childLists(doc, c)) {
        const found = walk(k);
        if (found) return found;
      }
    }
    return null;
  };
  return walk('root');
}

// within tells whether a list is a block's own or one inside it.
export function within(doc: TEditorConfiguration, key: ListKey, id: string): boolean {
  if (key === 'root') return false;
  const owner = key.split(':')[0];
  if (owner === id) return true;
  const p = parentOf(doc, owner);
  return p ? within(doc, p.key, id) : false;
}

// moveBlock gives the blocks changed by moving id to index in list key, or null if it can't go there or stays put.
export function moveBlock(doc: TEditorConfiguration, id: string, key: ListKey, index: number): TEditorConfiguration | null {
  const from = parentOf(doc, id);
  if (!from || within(doc, key, id)) return null;
  let at = index;
  if (from.key === key) {
    if (at > from.index) at -= 1;
    if (at === from.index) return null;
  }
  const out: TEditorConfiguration = {};
  const src = getList(doc, from.key).filter((c) => c !== id);
  const [srcId, srcBlock] = withList(doc, from.key, src);
  out[srcId] = srcBlock;
  const next = { ...doc, ...out };
  const dst = from.key === key ? src : [...getList(next, key)];
  const ids = [...dst];
  ids.splice(Math.min(at, ids.length), 0, id);
  const [dstId, dstBlock] = withList(next, key, ids);
  out[dstId] = dstBlock;
  return out;
}

export type Row =
  | { kind: 'block'; id: string; depth: number; key: ListKey; index: number; lists: ListKey[] }
  | { kind: 'column'; key: ListKey; depth: number; n: number };

// rows are the tree's rows in order, leaving out what's inside collapsed blocks.
export function rows(doc: TEditorConfiguration, collapsed: Set<string>): Row[] {
  const out: Row[] = [];
  const list = (key: ListKey, depth: number) => {
    getList(doc, key).forEach((id, index) => {
      if (!doc[id]) return;
      const lists = childLists(doc, id);
      out.push({ kind: 'block', id, depth, key, index, lists });
      if (collapsed.has(id)) return;
      const b = doc[id] as any;
      if (b.type === 'ColumnsContainer') {
        lists.forEach((k, n) => {
          out.push({ kind: 'column', key: k, depth: depth + 1, n });
          if (!collapsed.has(k)) list(k, depth + 2);
        });
      } else {
        lists.forEach((k) => list(k, depth + 1));
      }
    });
  };
  list('root', 0);
  return out;
}

// plain is HTML's text, whitespace collapsed.
const plain = (html: string) => html.replace(/<br\s*\/?>/gi, ' ').replace(/<[^>]*>/g, '').replace(/&nbsp;/g, ' ').replace(/&amp;/g, '&').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/\s+/g, ' ').trim();

// fileName is the last part of an address.
const fileName = (url?: string | null) => {
  const name = url ? url.split(/[?#]/)[0].split('/').pop() ?? '' : '';
  try {
    return decodeURIComponent(name);
  } catch {
    return name;
  }
};

// summary is a short description of a block's content.
export function summary(doc: TEditorConfiguration, id: string): string {
  const b = doc[id] as any;
  const p = b?.data?.props ?? {};
  switch (b?.type) {
    case 'Heading':
    case 'Text':
      return plain(String(p.text ?? ''));
    case 'Button':
      return String(p.text ?? '');
    case 'Image':
      return p.alt || fileName(p.url);
    case 'Avatar':
      return p.alt || fileName(p.imageUrl);
    case 'Html':
      return plain(String(p.contents ?? ''));
    case 'Container': {
      const n = getList(doc, id).length;
      return n === 1 ? '1 block' : `${n} blocks`;
    }
    case 'ColumnsContainer':
      return `${columnsCount(b)} columns`;
    default:
      return '';
  }
}
