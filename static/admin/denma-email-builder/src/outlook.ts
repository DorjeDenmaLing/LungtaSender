// Outlook for Windows' own layer of the e-mail: tables and VML in conditional comments, which other mail apps skip.
import React from 'react';
import { getButtonSizePadding, getFontFamily, getRoundedCorners } from '@usewaypoint/block-button';

type TPadding = { top?: number; right?: number; bottom?: number; left?: number } | null | undefined;
type TStyle = {
  padding?: TPadding;
  backgroundColor?: string | null;
  textAlign?: string | null;
  borderColor?: string | null;
  fontFamily?: string | null;
  fontSize?: number | null;
  fontWeight?: string | null;
} | null | undefined;
type TBlock = { type?: string; data?: any } | undefined;

const MSO_START = '<!--[if mso]>';
const MSO_END = '<![endif]-->';
const NOT_MSO_START = '<!--[if !mso]><!-->';
const NOT_MSO_END = '<!--<![endif]-->';
const TABLE = 'role="presentation" cellpadding="0" cellspacing="0" border="0"';
const TABLE_STYLE = 'border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;';
const CELL_CLOSE = '</td></tr></table>';
const MARKER = /<denma-mso data-k="(\d+)"><\/denma-mso>/g;

// The layer's parts while an e-mail is rendered; null otherwise.
let parts: string[] | null = null;
let rootFont = '';

function escapeHtml(value: string) {
  return value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

function escapeAttribute(value: string) {
  return escapeHtml(value).replace(/"/g, '&quot;');
}

function mso(html: string) {
  return `${MSO_START}${html}${MSO_END}`;
}

function px(n: number | undefined) {
  return `${Math.round(Number(n) || 0)}px`;
}

function paddingCss(p: TPadding) {
  return p ? `padding:${px(p.top)} ${px(p.right)} ${px(p.bottom)} ${px(p.left)};` : '';
}

function alignAttr(align: string | null | undefined) {
  return align === 'left' || align === 'center' || align === 'right' ? ` align="${align}"` : '';
}

// cellOpen: a full-width table whose cell has the block's alignment, background, padding and border.
function cellOpen(style: TStyle, border = '') {
  const bg = style?.backgroundColor;
  const css = `${paddingCss(style?.padding)}${bg ? `background-color:${bg};` : ''}${border ? `border:${border};` : ''}`;
  const bgAttr = bg ? ` bgcolor="${escapeAttribute(bg)}"` : '';
  return `<table ${TABLE} width="100%" style="${TABLE_STYLE}"><tr><td${alignAttr(style?.textAlign)}${bgAttr} style="${escapeAttribute(css)}">`;
}

function hasCell(style: TStyle) {
  return Boolean(style?.padding || style?.backgroundColor || alignAttr(style?.textAlign) || style?.borderColor);
}

function spacer(height: number) {
  const h = px(height);
  return `<table ${TABLE} width="100%" style="${TABLE_STYLE}"><tr><td height="${Math.round(height)}" style="height:${h};line-height:${h};font-size:1px;mso-line-height-rule:exactly;">&nbsp;</td></tr></table>`;
}

function divider(data: any) {
  const width = data?.props?.lineHeight ?? 1;
  const color = data?.props?.lineColor ?? '#333333';
  const line = `<table ${TABLE} width="100%" style="${TABLE_STYLE}"><tr><td height="${Math.round(width)}" style="${escapeAttribute(`border-top:${px(width)} solid ${color};height:0;font-size:1px;line-height:1px;mso-line-height-rule:exactly;`)}">&nbsp;</td></tr></table>`;
  return `${cellOpen(data?.style)}${line}${CELL_CLOSE}`;
}

// button: rounded corners as VML when the button fits its text, otherwise a cell with the button's colour.
function button(data: any) {
  const style: TStyle = data?.style;
  const props = data?.props ?? {};
  const text = String(props.text ?? '');
  const href = escapeAttribute(String(props.url ?? ''));
  const bg = props.buttonBackgroundColor ?? '#999999';
  const color = props.buttonTextColor ?? '#FFFFFF';
  const font = getFontFamily(style?.fontFamily) ?? rootFont;
  const fontSize = style?.fontSize ?? 16;
  const fontWeight = style?.fontWeight ?? 'bold';
  const [padY, padX] = getButtonSizePadding(props);
  const radius = Number(getRoundedCorners(props) ?? 0);
  const textCss = escapeAttribute(`color:${color};font-family:${font};font-size:${fontSize}px;font-weight:${fontWeight};`);

  let inner: string;
  if (radius > 0 && !props.fullWidth) {
    const textWidth = Math.round(text.length * fontSize * (fontWeight === 'bold' ? 0.68 : 0.62));
    const width = Math.max(40, textWidth + 2 * padX);
    const height = Math.max(32, Math.round(fontSize * 1.5) + 2 * padY);
    const arcsize = Math.max(0, Math.min(50, Math.round((radius / height) * 100)));
    inner = `<v:roundrect xmlns:v="urn:schemas-microsoft-com:vml" xmlns:w="urn:schemas-microsoft-com:office:word" href="${href}" style="height:${height}px;v-text-anchor:middle;width:${width}px;" arcsize="${arcsize}%" strokecolor="${escapeAttribute(bg)}" fillcolor="${escapeAttribute(bg)}"><w:anchorlock/><center style="${textCss}">${escapeHtml(text)}</center></v:roundrect>`;
  } else {
    const width = props.fullWidth ? ' width="100%"' : '';
    inner = `<table ${TABLE}${width}${alignAttr(style?.textAlign)} style="${TABLE_STYLE}"><tr><td align="center" bgcolor="${escapeAttribute(bg)}" style="${escapeAttribute(`background-color:${bg};padding:${padY}px ${padX}px;`)}"><a href="${href}" target="_blank" style="${textCss}line-height:1.5;text-decoration:none;display:inline-block;">${escapeHtml(text)}</a>${CELL_CLOSE}`;
  }
  return `${cellOpen(style)}${inner}${CELL_CLOSE}`;
}

// layout: the e-mail 600px wide on its backdrop, as the root's table is everywhere else.
function layout(data: any): [string, string] {
  const backdrop = data?.backdropColor ?? '#F5F5F5';
  const canvas = data?.canvasColor ?? '#FFFFFF';
  const border = data?.borderColor ? `border:1px solid ${data.borderColor};` : '';
  const open = `<table ${TABLE} width="100%" bgcolor="${escapeAttribute(backdrop)}" style="${escapeAttribute(`${TABLE_STYLE}background-color:${backdrop};`)}"><tr><td align="center" style="padding:32px 0;">`
    + `<table ${TABLE} width="600" align="center" style="${TABLE_STYLE}width:600px;"><tr><td bgcolor="${escapeAttribute(canvas)}" style="${escapeAttribute(`background-color:${canvas};${border}`)}">`;
  return [mso(open), mso(`${CELL_CLOSE}${CELL_CLOSE}`)];
}

// around: what goes before and after a block's own HTML.
function around(block: TBlock): [string, string] {
  const data = block?.data ?? {};
  switch (block?.type) {
    case 'EmailLayout':
      return layout(data);
    case 'Spacer':
      return [mso(spacer(data?.props?.height ?? 16)) + NOT_MSO_START, NOT_MSO_END];
    case 'Divider':
      return [mso(divider(data)) + NOT_MSO_START, NOT_MSO_END];
    case 'Button':
      return [mso(button(data)) + NOT_MSO_START, NOT_MSO_END];
    default: {
      const style: TStyle = data?.style;
      if (!hasCell(style)) return ['', ''];
      const border = block?.type === 'Container' && style?.borderColor ? `1px solid ${style.borderColor}` : '';
      return [mso(cellOpen(style, border)), mso(CELL_CLOSE)];
    }
  }
}

function marker(html: string) {
  if (!parts || html === '') return null;
  parts.push(html);
  return React.createElement('denma-mso', { 'data-k': String(parts.length - 1) });
}

// denmaOutlook: a block's element with its Outlook layer around it, while an e-mail is rendered.
export function denmaOutlook(block: TBlock, element: React.ReactElement) {
  if (!parts) return element;
  const [before, after] = around(block);
  return React.createElement(React.Fragment, null, marker(before), element, marker(after));
}

// withOutlookLayer: render's HTML with each block's Outlook layer; withOutlookLayer(..., false) gives it without.
export function withOutlookLayer(root: TBlock, render: () => string, layer = true): string {
  parts = [];
  rootFont = getFontFamily(root?.data?.fontFamily ?? 'MODERN_SANS') ?? '';
  try {
    const html = render();
    return html.replace(MARKER, (_, k) => (layer ? parts![Number(k)] : ''));
  } finally {
    parts = null;
  }
}

// outlookHead: the head's settings for Outlook: images as PNG at 96 DPI, tables without gaps, the e-mail's font in tables.
export function outlookHead(root: TBlock) {
  const font = getFontFamily(root?.data?.fontFamily ?? 'MODERN_SANS') ?? '';
  return mso('<noscript><xml xmlns:o="urn:schemas-microsoft-com:office:office"><o:OfficeDocumentSettings><o:AllowPNG/><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml></noscript>')
    + mso(`<style>table,td{border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;}body,table,td{font-family:${escapeHtml(font)};}</style>`);
}
