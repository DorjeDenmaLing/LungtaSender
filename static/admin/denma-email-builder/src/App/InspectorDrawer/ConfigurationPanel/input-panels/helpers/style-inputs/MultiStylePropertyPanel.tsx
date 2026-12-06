import React from 'react';

import { TStyle } from '../../../../../../documents/blocks/helpers/TStyle';

import SingleStylePropertyPanel from './SingleStylePropertyPanel';

type MultiStylePropertyPanelProps = {
  names: (keyof TStyle)[];
  value: TStyle | undefined | null;
  onChange: (style: TStyle) => void;
  justify?: boolean; // denma: offer Justify in Alignment
};
export default function MultiStylePropertyPanel({ names, value, onChange, justify }: MultiStylePropertyPanelProps) { // denma: justify
  return (
    <>
      {names.map((name) => (
        <SingleStylePropertyPanel key={name} name={name} value={value || {}} onChange={onChange} justify={justify} /> // denma: justify
      ))}
    </>
  );
}
