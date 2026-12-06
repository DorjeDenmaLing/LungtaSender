import {
  CloudUpload as CloudUploadIcon,
  VerticalAlignBottomOutlined,
  VerticalAlignCenterOutlined,
  VerticalAlignTopOutlined,
} from '@mui/icons-material';
import { Checkbox, FormControlLabel, Stack, ToggleButton } from '@mui/material';
import { ImageProps } from '@usewaypoint/block-image';
import React, { useEffect, useRef, useState } from 'react';

import { ImgPropsSchema, ListmonkImageProps } from '../../../../documents/editor/core';
import BaseSidebarPanel from './helpers/BaseSidebarPanel';
import FocusInput, { Focus, requestCrop } from './helpers/inputs/FocusInput';
import RadioGroupInput from './helpers/inputs/RadioGroupInput';
import TextDimensionInput from './helpers/inputs/TextDimensionInput';
import TextInput from './helpers/inputs/TextInput';
import MultiStylePropertyPanel from './helpers/style-inputs/MultiStylePropertyPanel';

type ImageSidebarPanelProps = {
  data: ImageProps;
  setData: (v: ImageProps) => void;
};
export default function ImageSidebarPanel({ data, setData }: ImageSidebarPanelProps) {
  const [, setErrors] = useState<Zod.ZodError | null>(null);

  const updateData = (d: unknown) => {
    const res = ImgPropsSchema.safeParse(d);
    if (res.success) {
      setData(res.data as ImageProps);
      setErrors(null);
    } else {
      setErrors(res.error);
    }
  };

  const props = (data && (data as ListmonkImageProps).props) || {};

  // denma: the copy cropped at the focus point, asked for again when the image, its size or its focus changes here.
  const [cropStatus, setCropStatus] = useState('');
  const latest = useRef(data);
  latest.current = data;
  const asked = useRef(0);
  const first = useRef(true);
  const pending = useRef<(() => void) | null>(null);
  const lastCrop = useRef<string | null>(null);
  if ((props as any).cropUrl) lastCrop.current = (props as any).cropUrl;
  const focus = (props.focus as Focus | null | undefined) ?? null;
  const cropKey = focus && props.url && props.width && props.height ? [props.url, props.width, props.height, focus.x, focus.y].join('|') : '';
  useEffect(() => () => pending.current?.(), []); // a copy asked for as the panel closes is still made
  useEffect(() => {
    const opening = first.current;
    first.current = false;
    if (!cropKey) {
      asked.current++;
      pending.current = null;
      setCropStatus('');
      return undefined;
    }
    if (opening && (props as any).cropUrl) return undefined;
    const n = ++asked.current;
    setCropStatus('Cropping…');
    const run = async () => {
      pending.current = null;
      const p = (latest.current as ListmonkImageProps).props ?? {};
      try {
        const cropUrl = await requestCrop({ url: p.url!, width: p.width!, height: p.height!, x: focus!.x, y: focus!.y, replaces: p.cropUrl ?? lastCrop.current });
        if (n !== asked.current) return;
        setCropStatus('');
        const d = latest.current as ListmonkImageProps;
        setData({ ...d, props: { ...d.props, cropUrl } } as ImageProps);
      } catch (e) {
        if (n !== asked.current) return;
        setCropStatus((e as Error).message);
        const d = latest.current as ListmonkImageProps;
        setData({ ...d, props: { ...d.props, cropUrl: null } } as ImageProps);
      }
    };
    pending.current = run;
    const t = setTimeout(run, 400);
    return () => clearTimeout(t);
  }, [cropKey]);
  const uncropped = (p: Record<string, unknown>) => ({ ...data.props, ...p, cropUrl: focus && Object.entries(p).some(([k, v]) => (props as any)[k] !== v) ? null : (props as any).cropUrl }); // denma: a changed image or size is cropped again

  return (
    <BaseSidebarPanel title="Image block">
      <TextInput
        label="Source URL"
        className="image-url"
        defaultValue={data.props?.url ?? ''}
        onChange={(v) => {
          const url = v.trim().length === 0 ? null : v.trim();
          updateData({ ...data, props: uncropped({ url }) });
        }}
      />
      <a href="#" class="select-media"
        style={{ display: 'inline-flex', alignItems: 'center', gap: '0.5rem', marginTop: '5px' }}
        onClick={(e) => {
        // @ts-ignore
        window.parent.postMessage('visualeditor.select-media', '*');
        e.preventDefault();
      }}><CloudUploadIcon style={{fontSize: '1rem'}} /> Select media</a>

      <TextInput
        label="Alt text"
        defaultValue={data.props?.alt ?? ''}
        onChange={(alt) => updateData({ ...data, props: { ...data.props, alt } })}
      />
      <TextInput
        label="Click through URL"
        defaultValue={data.props?.linkHref ?? ''}
        onChange={(v) => {
          const linkHref = v.trim().length === 0 ? null : v.trim();
          updateData({ ...data, props: { ...data.props, linkHref } });
        }}
      />
      <Stack direction="row" spacing={2}>
        <TextDimensionInput
          label="Width"
          defaultValue={data.props?.width}
          onChange={(width) => updateData({ ...data, props: uncropped({ width }) })}
        />
        <TextDimensionInput
          label="Height"
          defaultValue={data.props?.height}
          onChange={(height) => updateData({ ...data, props: uncropped({ height }) })}
        />
      </Stack>

      {props.url && props.width && props.height ? (
        <FocusInput
          url={props.url}
          width={props.width}
          height={props.height}
          focus={focus}
          status={cropStatus}
          onChange={(f) => updateData({ ...data, props: { ...data.props, focus: f, cropUrl: f ? (props as any).cropUrl : null, embed: f ? false : (props as any).embed } })}
        />
      ) : (
        <></>
      )}

      <RadioGroupInput
        label="Alignment"
        defaultValue={data.props?.contentAlignment ?? 'middle'}
        onChange={(contentAlignment) => updateData({ ...data, props: { ...data.props, contentAlignment } })}
      >
        <ToggleButton value="top">
          <VerticalAlignTopOutlined fontSize="small" />
        </ToggleButton>
        <ToggleButton value="middle">
          <VerticalAlignCenterOutlined fontSize="small" />
        </ToggleButton>
        <ToggleButton value="bottom">
          <VerticalAlignBottomOutlined fontSize="small" />
        </ToggleButton>
      </RadioGroupInput>

      <FormControlLabel
        control={
          <Checkbox
            size="small"
            checked={Boolean(props.embed)}
            disabled={!!focus}
            onChange={(e) => updateData({ ...data, props: { ...data.props, embed: e.target.checked } })}
          />
        }
        label="Embed inline (CID)"
      />

      <MultiStylePropertyPanel
        names={['backgroundColor', 'borderColor', 'borderRadius', 'textAlign', 'padding']}
        value={data.style}
        onChange={(style) => updateData({ ...data, style })}
      />
    </BaseSidebarPanel>
  );
}
