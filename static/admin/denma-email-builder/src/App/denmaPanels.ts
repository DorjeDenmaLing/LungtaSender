// denma: the block list and the settings panel side by side only when the e-mail fits between them; on phones the open list keeps what's behind it out of reach.
import { useEffect, useRef } from 'react';

import { useMediaQuery } from '@mui/material';

import {
  setBlockListOpen,
  toggleInspectorDrawerOpen,
  useBlockListOpen,
  useInspectorDrawerOpen,
  useSelectedMainTab,
} from '../documents/editor/EditorContext';

// The e-mail (370 px), the list (280) and the settings (320) fit side by side from this width.
const BOTH = 970;
const MIDDLE = `(min-width: 601px) and (max-width: ${BOTH - 1}px)`;
const PHONE = '(max-width: 600px)';

// bothFit tells whether the list and the settings fit beside the e-mail.
export const bothFit = () => !window.matchMedia(MIDDLE).matches;

// useDenmaPanels closes one panel when both are open and the e-mail wouldn't fit: the one opened earlier.
export function useDenmaPanels() {
  const listOpen = useBlockListOpen();
  const tab = useSelectedMainTab();
  const settingsOpen = useInspectorDrawerOpen();
  const middle = useMediaQuery(MIDDLE);
  const list = listOpen && tab === 'editor';
  const was = useRef(list);
  useEffect(() => {
    const listJustOpened = list && !was.current;
    was.current = list;
    if (!middle || !list || !settingsOpen) return;
    if (listJustOpened) toggleInspectorDrawerOpen();
    else setBlockListOpen(false, false);
  }, [middle, list, settingsOpen]);
}

// useDenmaCovered is the props that keep a part behind the open block list on a phone out of reach.
export function useDenmaCovered(): Record<string, string> {
  const listOpen = useBlockListOpen();
  const tab = useSelectedMainTab();
  const phone = useMediaQuery(PHONE);
  return phone && listOpen && tab === 'editor' ? { inert: '' } : {};
}
