import { Stack, useTheme } from '@mui/material';
import React, { useRef } from 'react'; // denma: useRef

import { TEditorConfiguration } from '../documents/editor/core';
import { setDocument, subscribeDocument, useBlockListOpen, useInspectorDrawerOpen, useSelectedMainTab } from '../documents/editor/EditorContext'; // denma: the block list
import { renderHtmlWithMeta } from '../utils';
import BlockList, { BLOCK_LIST_WIDTH } from './BlockList'; // denma: the block list on the left
import { useDenmaPanels } from './denmaPanels'; // denma: one panel closes when both don't fit
import InspectorDrawer, { INSPECTOR_DRAWER_WIDTH } from './InspectorDrawer';
import TemplatePanel from './TemplatePanel';

export const DEFAULT_SOURCE: TEditorConfiguration = {
  "root": {
    "type": "EmailLayout",
    "data": {}
  }
}

function useDrawerTransition(cssProperty: 'margin-left' | 'margin-right', open: boolean) {
  const { transitions } = useTheme();
  return transitions.create(cssProperty, {
    easing: !open ? transitions.easing.sharp : transitions.easing.easeOut,
    duration: !open ? transitions.duration.leavingScreen : transitions.duration.enteringScreen,
  });
}

export interface AppProps {
  // Initial configuration to load. Optional.
  data?: TEditorConfiguration,
  // Callback for any change in document. Optional.
  onChange?: (json: TEditorConfiguration, html: String) => void,
  // Optional height for the Stack component.
  height?: string,
}

export default function App(props: AppProps) {
  const inspectorDrawerOpen = useInspectorDrawerOpen();
  const listOpen = useBlockListOpen(); // denma: the block list's margin, in the editor tab
  const mainTab = useSelectedMainTab(); // denma
  const blockListOpen = listOpen && mainTab === 'editor'; // denma
  useDenmaPanels(); // denma

  const marginLeftTransition = useDrawerTransition('margin-left', blockListOpen); // denma
  const marginRightTransition = useDrawerTransition('margin-right', inspectorDrawerOpen);

  const started = useRef(false); // denma: the document is set and watched once
  if (!started.current) { // denma
  started.current = true; // denma
  if (props.data) {
    setDocument(props.data)
  } else {
    setDocument(DEFAULT_SOURCE)
  }

  if (props.onChange) {
    subscribeDocument ((document) => {
      props.onChange?.(
        document,
        renderHtmlWithMeta(document, { rootBlockId: 'root' })
      )
    })
  }
  } // denma

  return (
    <>
      <InspectorDrawer />

      <Stack
        sx={{
          marginRight: inspectorDrawerOpen ? `${INSPECTOR_DRAWER_WIDTH}px` : 0,
          marginLeft: blockListOpen ? `${BLOCK_LIST_WIDTH}px` : 0, // denma
          transition: [marginLeftTransition, marginRightTransition].join(', '),
          height: props.height ? props.height : 'auto',
        }}
      >
        <TemplatePanel />
      </Stack>
      <BlockList /> {/* denma */}
    </>
  );
}
