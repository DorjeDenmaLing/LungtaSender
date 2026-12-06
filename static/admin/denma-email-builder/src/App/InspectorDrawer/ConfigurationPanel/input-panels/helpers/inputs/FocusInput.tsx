// denma: an Image block's focus point: a click on the image picks the part kept when the hub crops it to the block's size.
import React, { useEffect, useRef, useState } from 'react';

import { Box, Button, InputLabel, Stack, Typography } from '@mui/material';

export type Focus = { x: number; y: number };

type Crop = { url: string; width: number; height: number; x: number; y: number; replaces?: string | null };

// apiRoot is the admin API's address, as the page's own config gives it.
function apiRoot() {
  const c = (window.parent as any)._LM_CONFIG || {};
  if (typeof c.admin_root === 'string') return `${c.admin_root}/api`;
  try {
    return `${new URL(c.root_url).pathname.replace(/\/+$/, '')}/api`;
  } catch {
    return '/api';
  }
}

// requestCrop asks the hub for the image cropped at the focus, giving the copy's address.
export async function requestCrop(c: Crop): Promise<string> {
  const resp = await fetch(`${apiRoot()}/denma/media/crop`, {
    method: 'POST',
    headers: { Accept: 'application/json', 'Content-Type': 'application/json; charset=utf-8' },
    body: JSON.stringify(c),
  });
  const out = await resp.json().catch(() => ({}));
  if (resp.status === 403) throw new Error('Cropping needs permission to manage Media.');
  if (!resp.ok) throw new Error(out.message || 'The image couldn\'t be cropped.');
  return out.data.url;
}

// cropBox is the part of a w×h image kept for a block of the given shape, as fractions of the image.
export function cropBox(w: number, h: number, shape: number, f: Focus) {
  const cw = w / h > shape ? h * shape : w;
  const ch = w / h > shape ? h : w / shape;
  const clamp = (v: number, max: number) => Math.min(Math.max(v, 0), max);
  const left = clamp(f.x * w - cw / 2, w - cw);
  const top = clamp(f.y * h - ch / 2, h - ch);
  return { left: left / w, top: top / h, width: cw / w, height: ch / h };
}

const round = (v: number) => Math.round(Math.min(Math.max(v, 0), 1) * 100) / 100;

type Props = {
  url: string;
  width: number;
  height: number;
  focus: Focus | null;
  status: string;
  onChange: (f: Focus | null) => void;
};

export default function FocusInput({ url, width, height, focus, status, onChange }: Props) {
  const [natural, setNatural] = useState<{ w: number; h: number } | null>(null);
  const [drag, setDrag] = useState<Focus | null>(null);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => setNatural(null), [url]);

  const shown = drag ?? focus;
  const at = (ev: React.PointerEvent) => {
    const r = box.current!.getBoundingClientRect();
    return { x: round((ev.clientX - r.left) / r.width), y: round((ev.clientY - r.top) / r.height) };
  };
  const crop = natural && shown ? cropBox(natural.w, natural.h, width / height, shown) : null;

  // Arrow keys move the point a twentieth of the image.
  const onKey = (ev: React.KeyboardEvent) => {
    const f = focus ?? { x: 0.5, y: 0.5 };
    const d: Record<string, [number, number]> = { ArrowLeft: [-0.05, 0], ArrowRight: [0.05, 0], ArrowUp: [0, -0.05], ArrowDown: [0, 0.05] };
    if (!d[ev.key]) return;
    ev.preventDefault();
    onChange({ x: round(f.x + d[ev.key][0]), y: round(f.y + d[ev.key][1]) });
  };

  return (
    <Stack spacing={1} alignItems="flex-start" className="denma-focus">
      <InputLabel shrink>Focus point</InputLabel>
      <Box
        ref={box}
        role="application"
        tabIndex={0}
        aria-label={`Focus point, ${focus ? `${Math.round(focus.x * 100)}% across, ${Math.round(focus.y * 100)}% down` : 'not set'}: click the part of the image to keep, or move it with the arrow keys`}
        onKeyDown={onKey}
        onPointerDown={(ev) => {
          ev.currentTarget.setPointerCapture(ev.pointerId);
          setDrag(at(ev));
        }}
        onPointerMove={(ev) => drag && setDrag(at(ev))}
        onPointerUp={(ev) => {
          if (!drag) return;
          setDrag(null);
          onChange(at(ev));
        }}
        onPointerCancel={() => setDrag(null)}
        sx={{ position: 'relative', width: '100%', overflow: 'hidden', cursor: 'crosshair', touchAction: 'none', lineHeight: 0, borderRadius: 1, '&:focus-visible': { outline: '2px solid #1976d2', outlineOffset: 2 } }}
      >
        <img
          src={url}
          alt=""
          draggable={false}
          onLoad={(ev) => setNatural({ w: ev.currentTarget.naturalWidth, h: ev.currentTarget.naturalHeight })}
          style={{ width: '100%', display: 'block' }}
        />
        {crop && (
          <Box
            sx={{
              position: 'absolute',
              left: `${crop.left * 100}%`,
              top: `${crop.top * 100}%`,
              width: `${crop.width * 100}%`,
              height: `${crop.height * 100}%`,
              outline: '2px solid #fff',
              boxShadow: '0 0 0 9999px rgba(0,0,0,0.45)',
              pointerEvents: 'none',
            }}
          />
        )}
        {shown && (
          <Box
            sx={{
              position: 'absolute',
              left: `${shown.x * 100}%`,
              top: `${shown.y * 100}%`,
              width: 14,
              height: 14,
              ml: '-7px',
              mt: '-7px',
              borderRadius: '50%',
              border: '2px solid #fff',
              bgcolor: '#1976d2',
              boxShadow: '0 0 0 1px rgba(0,0,0,0.4)',
              pointerEvents: 'none',
            }}
          />
        )}
      </Box>
      <Typography variant="caption" color="text.secondary" role="status">
        {status || (focus ? `Cropped to ${width} × ${height}, keeping the part around the point.` : `Click the part to keep, and the image is cropped to ${width} × ${height}.`)}
      </Typography>
      {focus && (
        <Button size="small" onClick={() => onChange(null)}>
          Don't crop
        </Button>
      )}
    </Stack>
  );
}
