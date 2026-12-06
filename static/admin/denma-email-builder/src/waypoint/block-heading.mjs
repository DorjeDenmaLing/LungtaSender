// @usewaypoint/block-heading 0.0.3 (MIT, Waypoint), as published on npm.
// src/index.tsx
import React from "react";
import { z } from "zod";
import { sanitizer } from "@usewaypoint/block-text"; // denma: rich text headings
var COLOR_SCHEMA = z.string().regex(/^#[0-9a-fA-F]{6}$/).nullable().optional();
var PADDING_SCHEMA = z.object({
  top: z.number(),
  bottom: z.number(),
  right: z.number(),
  left: z.number()
}).optional().nullable();
var getPadding = (padding) => padding ? `${padding.top}px ${padding.right}px ${padding.bottom}px ${padding.left}px` : void 0;
var FONT_FAMILY_SCHEMA = z.enum([
  "MODERN_SANS",
  "BOOK_SANS",
  "ORGANIC_SANS",
  "GEOMETRIC_SANS",
  "HEAVY_SANS",
  "ROUNDED_SANS",
  "MODERN_SERIF",
  "BOOK_SERIF",
  "MONOSPACE",
  "SYSTEM_SANS",
  "GEORGIA", // denma: more fonts
  "VERDANA",
  "TREBUCHET",
  "TAHOMA",
  "OPEN_SANS",
  "LATO",
  "MONTSERRAT",
  "RALEWAY",
  "MERRIWEATHER",
  "LORA",
  "PLAYFAIR",
  "EB_GARAMOND",
  "CORMORANT"
]).nullable().optional();
function getFontFamily(fontFamily) {
  switch (fontFamily) {
    case "MODERN_SANS":
      return '"Helvetica Neue", "Arial Nova", "Nimbus Sans", Arial, sans-serif';
    case "BOOK_SANS":
      return 'Optima, Candara, "Noto Sans", source-sans-pro, sans-serif';
    case "ORGANIC_SANS":
      return 'Seravek, "Gill Sans Nova", Ubuntu, Calibri, "DejaVu Sans", source-sans-pro, sans-serif';
    case "GEOMETRIC_SANS":
      return 'Avenir, "Avenir Next LT Pro", Montserrat, Corbel, "URW Gothic", source-sans-pro, sans-serif';
    case "HEAVY_SANS":
      return 'Bahnschrift, "DIN Alternate", "Franklin Gothic Medium", "Nimbus Sans Narrow", sans-serif-condensed, sans-serif';
    case "ROUNDED_SANS":
      return 'ui-rounded, "Hiragino Maru Gothic ProN", Quicksand, Comfortaa, Manjari, "Arial Rounded MT Bold", Calibri, source-sans-pro, sans-serif';
    case "MODERN_SERIF":
      return 'Charter, "Bitstream Charter", "Sitka Text", Cambria, serif';
    case "BOOK_SERIF":
      return '"Iowan Old Style", "Palatino Linotype", "URW Palladio L", P052, serif';
    case "MONOSPACE":
      return '"Nimbus Mono PS", "Courier New", "Cutive Mono", monospace';
    case "SYSTEM_SANS":
      return '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Arial, sans-serif';
    case "GEORGIA": // denma: more fonts
      return 'Georgia, "Times New Roman", serif';
    case "VERDANA":
      return 'Verdana, Geneva, sans-serif';
    case "TREBUCHET":
      return '"Trebuchet MS", "Lucida Grande", "Lucida Sans Unicode", Tahoma, sans-serif';
    case "TAHOMA":
      return 'Tahoma, Geneva, Verdana, sans-serif';
    case "OPEN_SANS":
      return '"Open Sans", "Segoe UI", Roboto, Arial, sans-serif';
    case "LATO":
      return 'Lato, Calibri, "Helvetica Neue", Arial, sans-serif';
    case "MONTSERRAT":
      return 'Montserrat, Avenir, "Century Gothic", Verdana, sans-serif';
    case "RALEWAY":
      return 'Raleway, "Century Gothic", Avenir, Arial, sans-serif';
    case "MERRIWEATHER":
      return 'Merriweather, Georgia, serif';
    case "LORA":
      return 'Lora, Georgia, "Times New Roman", serif';
    case "PLAYFAIR":
      return '"Playfair Display", Didot, "Bodoni MT", Georgia, serif';
    case "EB_GARAMOND":
      return '"EB Garamond", Garamond, "Times New Roman", serif';
    case "CORMORANT":
      return 'Cormorant, "Cormorant Garamond", Garamond, "Times New Roman", serif';
  }
  return void 0;
}
var HeadingPropsSchema = z.object({
  props: z.object({
    text: z.string().optional().nullable(),
    level: z.enum(["h1", "h2", "h3"]).optional().nullable(),
    format: z.enum(["html"]).optional().nullable() // denma: rich text, saved as HTML
  }).optional().nullable(),
  style: z.object({
    color: COLOR_SCHEMA,
    backgroundColor: COLOR_SCHEMA,
    fontFamily: FONT_FAMILY_SCHEMA,
    fontWeight: z.enum(["bold", "normal"]).optional().nullable(),
    textAlign: z.enum(["left", "center", "right"]).optional().nullable(),
    padding: PADDING_SCHEMA
  }).optional().nullable()
});
var HeadingPropsDefaults = {
  level: "h2",
  text: ""
};
function Heading({ props, style }) {
  var _a, _b, _c, _d, _e, _f;
  const level = (_a = props == null ? void 0 : props.level) != null ? _a : HeadingPropsDefaults.level;
  const text = (_b = props == null ? void 0 : props.text) != null ? _b : HeadingPropsDefaults.text;
  const hStyle = {
    color: (_c = style == null ? void 0 : style.color) != null ? _c : void 0,
    backgroundColor: (_d = style == null ? void 0 : style.backgroundColor) != null ? _d : void 0,
    fontWeight: (_e = style == null ? void 0 : style.fontWeight) != null ? _e : "bold",
    textAlign: (_f = style == null ? void 0 : style.textAlign) != null ? _f : void 0,
    margin: 0,
    fontFamily: getFontFamily(style == null ? void 0 : style.fontFamily),
    fontSize: getFontSize(level),
    padding: getPadding(style == null ? void 0 : style.padding)
  };
  if ((props == null ? void 0 : props.format) === "html") return React.createElement(level, { style: hStyle, dangerouslySetInnerHTML: { __html: sanitizer(text) } }); // denma: rich text
  switch (level) {
    case "h1":
      return /* @__PURE__ */ React.createElement("h1", { style: hStyle }, text);
    case "h2":
      return /* @__PURE__ */ React.createElement("h2", { style: hStyle }, text);
    case "h3":
      return /* @__PURE__ */ React.createElement("h3", { style: hStyle }, text);
  }
}
function getFontSize(level) {
  switch (level) {
    case "h1":
      return 32;
    case "h2":
      return 24;
    case "h3":
      return 20;
  }
}
export {
  getFontFamily, // denma: for the rich text heading editor
  getFontSize, // denma
  getPadding, // denma
  Heading,
  HeadingPropsDefaults,
  HeadingPropsSchema
};
