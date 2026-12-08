import { create } from 'zustand';
import { subscribeWithSelector } from 'zustand/middleware';

import getConfiguration from '../../getConfiguration';

import { TEditorConfiguration } from './core';

type TValue = {
  document: TEditorConfiguration;

  selectedBlockId: string | null;
  selectedSidebarTab: 'block-configuration' | 'styles';
  selectedMainTab: 'editor' | 'preview' | 'json' | 'html';
  selectedScreenSize: 'desktop' | 'mobile';

  inspectorDrawerOpen: boolean;
  samplesDrawerOpen: boolean;
  blockListOpen: boolean; // denma: the block list on the left
  hoveredBlockId: string | null; // denma: the block whose row the pointer is on
};

// denma: the block list stays open or closed between visits; on phones it starts closed.
const BLOCK_LIST_KEY = 'denma-block-list';
const storedBlockList = () => {
  try {
    return window.innerWidth > 600 && window.localStorage.getItem(BLOCK_LIST_KEY) === 'open';
  } catch {
    return false;
  }
};

const editorStateStore = create(subscribeWithSelector<TValue>(() => ({
  document: getConfiguration(window.location.hash),
  selectedBlockId: null,
  selectedSidebarTab: 'styles',
  selectedMainTab: 'editor',
  selectedScreenSize: 'desktop',

  inspectorDrawerOpen: true,
  samplesDrawerOpen: true,
  blockListOpen: storedBlockList(),
  hoveredBlockId: null,
})));

// denma: the block list's state.
export function useBlockListOpen() {
  return editorStateStore((s) => s.blockListOpen);
}

export function setBlockListOpen(blockListOpen: boolean, remember = true) {
  if (remember) {
    try {
      window.localStorage.setItem(BLOCK_LIST_KEY, blockListOpen ? 'open' : 'closed');
    } catch {
    }
  }
  return editorStateStore.setState({ blockListOpen });
}

export function useBlockHovered(id: string) {
  return editorStateStore((s) => s.hoveredBlockId === id);
}

export function setHoveredBlockId(hoveredBlockId: string | null) {
  return editorStateStore.setState({ hoveredBlockId });
}

export function useDocument() {
  return editorStateStore((s) => s.document);
}

export function subscribeDocument (listener: (selectedState: TEditorConfiguration, previousSelectedState: TEditorConfiguration) => void) {
  editorStateStore.subscribe((state) => state.document, listener)
}

export function useSelectedBlockId() {
  return editorStateStore((s) => s.selectedBlockId);
}

export function useSelectedScreenSize() {
  return editorStateStore((s) => s.selectedScreenSize);
}

export function useSelectedMainTab() {
  return editorStateStore((s) => s.selectedMainTab);
}

export function setSelectedMainTab(selectedMainTab: TValue['selectedMainTab']) {
  return editorStateStore.setState({ selectedMainTab });
}

export function useSelectedSidebarTab() {
  return editorStateStore((s) => s.selectedSidebarTab);
}

export function useInspectorDrawerOpen() {
  return editorStateStore((s) => s.inspectorDrawerOpen);
}

export function useSamplesDrawerOpen() {
  return editorStateStore((s) => s.samplesDrawerOpen);
}

export function setSelectedBlockId(selectedBlockId: TValue['selectedBlockId']) {
  const selectedSidebarTab = selectedBlockId === null ? 'styles' : 'block-configuration';
  const options: Partial<TValue> = {};
  if (selectedBlockId !== null) {
    options.inspectorDrawerOpen = true;
  }
  return editorStateStore.setState({
    selectedBlockId,
    selectedSidebarTab,
    ...options,
  });
}

export function setSidebarTab(selectedSidebarTab: TValue['selectedSidebarTab']) {
  return editorStateStore.setState({ selectedSidebarTab });
}

export function resetDocument(document: TValue['document']) {
  return editorStateStore.setState({
    document,
    selectedSidebarTab: 'styles',
    selectedBlockId: null,
  });
}

// denma: chooses a block and leaves the settings panel as it is.
export function setSelectedBlockIdOnly(selectedBlockId: string) {
  return editorStateStore.setState({ selectedBlockId, selectedSidebarTab: 'block-configuration' });
}

// denma: whether the document still has a block, for a panel's late writes.
export function hasBlock(id: string) {
  return Boolean(editorStateStore.getState().document[id]);
}

export function setDocument(document: TValue['document']) {
  const originalDocument = editorStateStore.getState().document;
  return editorStateStore.setState({
    document: {
      ...originalDocument,
      ...document,
    },
  });
}

export function toggleInspectorDrawerOpen() {
  const inspectorDrawerOpen = !editorStateStore.getState().inspectorDrawerOpen;
  return editorStateStore.setState({ inspectorDrawerOpen });
}

export function toggleSamplesDrawerOpen() {
  const samplesDrawerOpen = !editorStateStore.getState().samplesDrawerOpen;
  return editorStateStore.setState({ samplesDrawerOpen });
}

export function setSelectedScreenSize(selectedScreenSize: TValue['selectedScreenSize']) {
  return editorStateStore.setState({ selectedScreenSize });
}
