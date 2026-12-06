// @usewaypoint/block-button 0.0.3 (MIT, Waypoint), as published on npm.
// src/index.tsx
import React from "react";
import { z } from "zod";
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
var COLOR_SCHEMA = z.string().regex(/^#[0-9a-fA-F]{6}$/).nullable().optional();
var PADDING_SCHEMA = z.object({
  top: z.number(),
  bottom: z.number(),
  right: z.number(),
  left: z.number()
}).optional().nullable();
var getPadding = (padding) => padding ? `${padding.top}px ${padding.right}px ${padding.bottom}px ${padding.left}px` : void 0;
var ButtonPropsSchema = z.object({
  style: z.object({
    backgroundColor: COLOR_SCHEMA,
    fontSize: z.number().min(0).optional().nullable(),
    fontFamily: FONT_FAMILY_SCHEMA,
    fontWeight: z.enum(["bold", "normal"]).optional().nullable(),
    textAlign: z.enum(["left", "center", "right"]).optional().nullable(),
    padding: PADDING_SCHEMA
  }).optional().nullable(),
  props: z.object({
    buttonBackgroundColor: COLOR_SCHEMA,
    buttonStyle: z.enum(["rectangle", "pill", "rounded"]).optional().nullable(),
    borderRadius: z.number().int().min(0).max(64).optional().nullable(), // denma: corners set by hand, over buttonStyle
    buttonTextColor: COLOR_SCHEMA,
    fullWidth: z.boolean().optional().nullable(),
    size: z.enum(["x-small", "small", "large", "medium"]).optional().nullable(),
    text: z.string().optional().nullable(),
    url: z.string().optional().nullable()
  }).optional().nullable()
});
function getRoundedCorners(props) {
  var _a;
  if ((props == null ? void 0 : props.borderRadius) != null) return props.borderRadius; // denma
  const buttonStyle = (_a = props == null ? void 0 : props.buttonStyle) != null ? _a : ButtonPropsDefaults.buttonStyle;
  switch (buttonStyle) {
    case "rectangle":
      return void 0;
    case "pill":
      return 64;
    case "rounded":
    default:
      return 4;
  }
}
function getButtonSizePadding(props) {
  var _a;
  const size = (_a = props == null ? void 0 : props.size) != null ? _a : ButtonPropsDefaults.size;
  switch (size) {
    case "x-small":
      return [4, 8];
    case "small":
      return [8, 12];
    case "large":
      return [16, 32];
    case "medium":
    default:
      return [12, 20];
  }
}
var ButtonPropsDefaults = {
  text: "",
  url: "",
  fullWidth: false,
  size: "medium",
  buttonStyle: "rounded",
  buttonTextColor: "#FFFFFF",
  buttonBackgroundColor: "#999999"
};
function Button({ style, props }) {
  var _a, _b, _c, _d, _e, _f, _g, _h, _i;
  const text = (_a = props == null ? void 0 : props.text) != null ? _a : ButtonPropsDefaults.text;
  const url = (_b = props == null ? void 0 : props.url) != null ? _b : ButtonPropsDefaults.url;
  const fullWidth = (_c = props == null ? void 0 : props.fullWidth) != null ? _c : ButtonPropsDefaults.fullWidth;
  const buttonTextColor = (_d = props == null ? void 0 : props.buttonTextColor) != null ? _d : ButtonPropsDefaults.buttonTextColor;
  const buttonBackgroundColor = (_e = props == null ? void 0 : props.buttonBackgroundColor) != null ? _e : ButtonPropsDefaults.buttonBackgroundColor;
  const padding = getButtonSizePadding(props);
  const textRaise = padding[1] * 2 * 3 / 4;
  const wrapperStyle = {
    backgroundColor: (_f = style == null ? void 0 : style.backgroundColor) != null ? _f : void 0,
    textAlign: (_g = style == null ? void 0 : style.textAlign) != null ? _g : void 0,
    padding: getPadding(style == null ? void 0 : style.padding)
  };
  const linkStyle = {
    color: buttonTextColor,
    fontSize: (_h = style == null ? void 0 : style.fontSize) != null ? _h : 16,
    fontFamily: getFontFamily(style == null ? void 0 : style.fontFamily),
    fontWeight: (_i = style == null ? void 0 : style.fontWeight) != null ? _i : "bold",
    backgroundColor: buttonBackgroundColor,
    borderRadius: getRoundedCorners(props),
    display: fullWidth ? "block" : "inline-block",
    padding: `${padding[0]}px ${padding[1]}px`,
    textDecoration: "none"
  };
  return /* @__PURE__ */ React.createElement("div", { style: wrapperStyle }, /* @__PURE__ */ React.createElement("a", { href: url, style: linkStyle, target: "_blank" }, /* @__PURE__ */ React.createElement(
    "span",
    {
      dangerouslySetInnerHTML: {
        __html: `<!--[if mso]><i style="letter-spacing: ${padding[1]}px;mso-font-width:-100%;mso-text-raise:${textRaise}" hidden>&nbsp;</i><![endif]-->`
      }
    }
  ), /* @__PURE__ */ React.createElement("span", null, text), /* @__PURE__ */ React.createElement(
    "span",
    {
      dangerouslySetInnerHTML: {
        __html: `<!--[if mso]><i style="letter-spacing: ${padding[1]}px;mso-font-width:-100%" hidden>&nbsp;</i><![endif]-->`
      }
    }
  )));
}
export {
  getRoundedCorners, // denma: the panel's corner slider
  Button,
  ButtonPropsDefaults,
  ButtonPropsSchema
};
