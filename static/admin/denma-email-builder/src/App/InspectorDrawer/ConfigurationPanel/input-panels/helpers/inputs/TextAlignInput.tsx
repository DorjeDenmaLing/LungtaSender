import React, { useState } from 'react';

import { FormatAlignCenterOutlined, FormatAlignJustifyOutlined, FormatAlignLeftOutlined, FormatAlignRightOutlined } from '@mui/icons-material';
import { ToggleButton } from '@mui/material';

import RadioGroupInput from './RadioGroupInput';

type Props = {
  label: string;
  defaultValue: string | null;
  onChange: (value: string | null) => void;
  justify?: boolean; // denma: Text blocks can be justified
};
export default function TextAlignInput({ label, defaultValue, onChange, justify }: Props) {
  const [value, setValue] = useState(defaultValue ?? 'left');

  return (
    <RadioGroupInput
      label={label}
      defaultValue={value}
      onChange={(value) => {
        setValue(value);
        onChange(value);
      }}
    >
      <ToggleButton value="left">
        <FormatAlignLeftOutlined fontSize="small" />
      </ToggleButton>
      <ToggleButton value="center">
        <FormatAlignCenterOutlined fontSize="small" />
      </ToggleButton>
      <ToggleButton value="right">
        <FormatAlignRightOutlined fontSize="small" />
      </ToggleButton>
      {justify ? (
        <ToggleButton value="justify" aria-label="Justify">
          <FormatAlignJustifyOutlined fontSize="small" />
        </ToggleButton>
      ) : null}
    </RadioGroupInput>
  );
}
