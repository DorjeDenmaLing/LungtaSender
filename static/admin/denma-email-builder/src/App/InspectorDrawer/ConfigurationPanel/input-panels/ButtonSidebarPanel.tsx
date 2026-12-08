import React, { useState } from 'react';

import { RoundedCornerOutlined } from '@mui/icons-material';
import { InputLabel, Stack, ToggleButton, ToggleButtonGroup } from '@mui/material';
import { ButtonProps, ButtonPropsDefaults, ButtonPropsSchema, getRoundedCorners } from '@usewaypoint/block-button';

import BaseSidebarPanel from './helpers/BaseSidebarPanel';
import ColorInput from './helpers/inputs/ColorInput';
import RadioGroupInput from './helpers/inputs/RadioGroupInput';
import RawSliderInput from './helpers/inputs/raw/RawSliderInput';
import TextInput from './helpers/inputs/TextInput';
import MultiStylePropertyPanel from './helpers/style-inputs/MultiStylePropertyPanel';

type ButtonSidebarPanelProps = {
  data: ButtonProps;
  setData: (v: ButtonProps) => void;
};
export default function ButtonSidebarPanel({ data, setData }: ButtonSidebarPanelProps) {
  const [, setErrors] = useState<Zod.ZodError | null>(null);

  const updateData = (d: unknown) => {
    const res = ButtonPropsSchema.safeParse(d);
    if (res.success) {
      setData(res.data);
      setErrors(null);
    } else {
      setErrors(res.error);
    }
  };

  const text = data.props?.text ?? ButtonPropsDefaults.text;
  const url = data.props?.url ?? ButtonPropsDefaults.url;
  const fullWidth = data.props?.fullWidth ?? ButtonPropsDefaults.fullWidth;
  const size = data.props?.size ?? ButtonPropsDefaults.size;
  const buttonStyle = data.props?.buttonStyle ?? ButtonPropsDefaults.buttonStyle;
  const buttonTextColor = data.props?.buttonTextColor ?? ButtonPropsDefaults.buttonTextColor;
  const buttonBackgroundColor = data.props?.buttonBackgroundColor ?? ButtonPropsDefaults.buttonBackgroundColor;

  return (
    <BaseSidebarPanel title="Button block">
      <TextInput
        label="Text"
        defaultValue={text}
        onChange={(text) => updateData({ ...data, props: { ...data.props, text } })}
      />
      <TextInput
        label="Url"
        defaultValue={url}
        onChange={(url) => updateData({ ...data, props: { ...data.props, url } })}
      />
      <RadioGroupInput
        label="Width"
        defaultValue={fullWidth ? 'FULL_WIDTH' : 'AUTO'}
        onChange={(v) => updateData({ ...data, props: { ...data.props, fullWidth: v === 'FULL_WIDTH' } })}
      >
        <ToggleButton value="FULL_WIDTH">Full</ToggleButton>
        <ToggleButton value="AUTO">Auto</ToggleButton>
      </RadioGroupInput>
      <RadioGroupInput
        label="Size"
        defaultValue={size}
        onChange={(size) => updateData({ ...data, props: { ...data.props, size } })}
      >
        <ToggleButton value="x-small">Xs</ToggleButton>
        <ToggleButton value="small">Sm</ToggleButton>
        <ToggleButton value="medium">Md</ToggleButton>
        <ToggleButton value="large">Lg</ToggleButton>
      </RadioGroupInput>
      {/* denma: a preset, or corners set by hand with the slider */}
      <Stack alignItems="flex-start">
        <InputLabel shrink>Style</InputLabel>
        <ToggleButtonGroup
          exclusive
          fullWidth
          size="small"
          value={data.props?.borderRadius != null ? null : buttonStyle}
          onChange={(_, v: string | null) => v && updateData({ ...data, props: { ...data.props, buttonStyle: v, borderRadius: undefined } })}
        >
          <ToggleButton value="rectangle">Rectangle</ToggleButton>
          <ToggleButton value="rounded">Rounded</ToggleButton>
          <ToggleButton value="pill">Pill</ToggleButton>
        </ToggleButtonGroup>
      </Stack>
      <Stack spacing={1} alignItems="flex-start">
        <InputLabel shrink>Corner radius</InputLabel>
        <RawSliderInput
          label="Corner radius"
          iconLabel={<RoundedCornerOutlined />}
          units="px"
          step={1}
          min={0}
          max={64}
          value={getRoundedCorners(data.props) ?? 0}
          setValue={(borderRadius) => updateData({ ...data, props: { ...data.props, borderRadius } })}
        />
      </Stack>
      <ColorInput
        label="Text color"
        defaultValue={buttonTextColor}
        onChange={(buttonTextColor) => updateData({ ...data, props: { ...data.props, buttonTextColor } })}
      />
      <ColorInput
        label="Button color"
        defaultValue={buttonBackgroundColor}
        onChange={(buttonBackgroundColor) => updateData({ ...data, props: { ...data.props, buttonBackgroundColor } })}
      />
      <MultiStylePropertyPanel
        names={['backgroundColor', 'fontFamily', 'fontSize', 'fontWeight', 'textAlign', 'padding']}
        value={data.style}
        onChange={(style) => updateData({ ...data, style })}
      />
    </BaseSidebarPanel>
  );
}
