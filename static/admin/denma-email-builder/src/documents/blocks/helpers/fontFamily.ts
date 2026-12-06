export const FONT_FAMILIES = [
  {
    key: 'MODERN_SANS',
    label: 'Modern sans',
    value: '"Helvetica Neue", "Arial Nova", "Nimbus Sans", Arial, sans-serif',
  },
  {
    key: 'BOOK_SANS',
    label: 'Book sans',
    value: 'Optima, Candara, "Noto Sans", source-sans-pro, sans-serif',
  },
  {
    key: 'ORGANIC_SANS',
    label: 'Organic sans',
    value: 'Seravek, "Gill Sans Nova", Ubuntu, Calibri, "DejaVu Sans", source-sans-pro, sans-serif',
  },
  {
    key: 'GEOMETRIC_SANS',
    label: 'Geometric sans',
    value: 'Avenir, "Avenir Next LT Pro", Montserrat, Corbel, "URW Gothic", source-sans-pro, sans-serif',
  },
  {
    key: 'HEAVY_SANS',
    label: 'Heavy sans',
    value:
      'Bahnschrift, "DIN Alternate", "Franklin Gothic Medium", "Nimbus Sans Narrow", sans-serif-condensed, sans-serif',
  },
  {
    key: 'ROUNDED_SANS',
    label: 'Rounded sans',
    value:
      'ui-rounded, "Hiragino Maru Gothic ProN", Quicksand, Comfortaa, Manjari, "Arial Rounded MT Bold", Calibri, source-sans-pro, sans-serif',
  },
  {
    key: 'MODERN_SERIF',
    label: 'Modern serif',
    value: 'Charter, "Bitstream Charter", "Sitka Text", Cambria, serif',
  },
  {
    key: 'BOOK_SERIF',
    label: 'Book serif',
    value: '"Iowan Old Style", "Palatino Linotype", "URW Palladio L", P052, serif',
  },
  {
    key: 'MONOSPACE',
    label: 'Monospace',
    value: '"Nimbus Mono PS", "Courier New", "Cutive Mono", monospace',
  },
  {
    key: 'SYSTEM_SANS',
    label: 'System sans',
    value: '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Arial, sans-serif',
  },
  {
    key: 'GEORGIA',
    label: 'Georgia',
    value: 'Georgia, "Times New Roman", serif',
  },
  {
    key: 'VERDANA',
    label: 'Verdana',
    value: 'Verdana, Geneva, sans-serif',
  },
  {
    key: 'TREBUCHET',
    label: 'Trebuchet MS',
    value: '"Trebuchet MS", "Lucida Grande", "Lucida Sans Unicode", Tahoma, sans-serif',
  },
  {
    key: 'TAHOMA',
    label: 'Tahoma',
    value: 'Tahoma, Geneva, Verdana, sans-serif',
  },
  {
    key: 'OPEN_SANS',
    label: 'Open Sans',
    value: '"Open Sans", "Segoe UI", Roboto, Arial, sans-serif',
  },
  {
    key: 'LATO',
    label: 'Lato',
    value: 'Lato, Calibri, "Helvetica Neue", Arial, sans-serif',
  },
  {
    key: 'MONTSERRAT',
    label: 'Montserrat',
    value: 'Montserrat, Avenir, "Century Gothic", Verdana, sans-serif',
  },
  {
    key: 'RALEWAY',
    label: 'Raleway',
    value: 'Raleway, "Century Gothic", Avenir, Arial, sans-serif',
  },
  {
    key: 'MERRIWEATHER',
    label: 'Merriweather',
    value: 'Merriweather, Georgia, serif',
  },
  {
    key: 'LORA',
    label: 'Lora',
    value: 'Lora, Georgia, "Times New Roman", serif',
  },
  {
    key: 'PLAYFAIR',
    label: 'Playfair Display',
    value: '"Playfair Display", Didot, "Bodoni MT", Georgia, serif',
  },
  {
    key: 'EB_GARAMOND',
    label: 'EB Garamond',
    value: '"EB Garamond", Garamond, "Times New Roman", serif',
  },
  {
    key: 'CORMORANT',
    label: 'Cormorant',
    value: 'Cormorant, "Cormorant Garamond", Garamond, "Times New Roman", serif',
  },
];

export const FONT_FAMILY_NAMES = [
  'MODERN_SANS',
  'BOOK_SANS',
  'ORGANIC_SANS',
  'GEOMETRIC_SANS',
  'HEAVY_SANS',
  'ROUNDED_SANS',
  'MODERN_SERIF',
  'BOOK_SERIF',
  'MONOSPACE',
  'SYSTEM_SANS',
  'GEORGIA',
  'VERDANA',
  'TREBUCHET',
  'TAHOMA',
  'OPEN_SANS',
  'LATO',
  'MONTSERRAT',
  'RALEWAY',
  'MERRIWEATHER',
  'LORA',
  'PLAYFAIR',
  'EB_GARAMOND',
  'CORMORANT',
] as const;

// Web fonts the hub hosts: the stylesheet's name under /public/static/fonts/.
export const WEB_FONT_SHEETS: Record<string, string> = {
  OPEN_SANS: 'open-sans',
  LATO: 'lato',
  MONTSERRAT: 'montserrat',
  RALEWAY: 'raleway',
  MERRIWEATHER: 'merriweather',
  LORA: 'lora',
  PLAYFAIR: 'playfair-display',
  EB_GARAMOND: 'eb-garamond',
  CORMORANT: 'cormorant',
};
