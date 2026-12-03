import React, { Fragment } from 'react';

import { TEditorBlock } from '../../../editor/core';
import EditorBlock from '../../../editor/EditorBlock';
import { useDocument } from '../../../editor/EditorContext';
import { BlockDragContext, useBlockDrag } from '../blockDrag';

import AddBlockButton from './AddBlockMenu';

export type EditorChildrenChange = {
  blockId: string;
  block: TEditorBlock;
  childrenIds: string[];
};

function generateId() {
  return `block-${Date.now()}`;
}

export type EditorChildrenIdsProps = {
  childrenIds: string[] | null | undefined;
  onChange: (val: EditorChildrenChange) => void;
};
const markStyle = (side: string): React.CSSProperties => ({
  position: 'absolute',
  left: 0,
  right: 0,
  [side === 'after' ? 'bottom' : 'top']: -2,
  height: 4,
  background: 'rgba(0,121,204,1)',
  zIndex: 1,
  pointerEvents: 'none',
});

export default function EditorChildrenIds({ childrenIds, onChange }: EditorChildrenIdsProps) {
  const document = useDocument();
  const { drag, mark, nodeRef } = useBlockDrag(childrenIds, (blockId, order) =>
    onChange({ blockId, block: document[blockId], childrenIds: order })
  );
  const [markId, markSide] = mark.split(':');

  const appendBlock = (block: TEditorBlock) => {
    const blockId = generateId();
    return onChange({
      blockId,
      block,
      childrenIds: [...(childrenIds || []), blockId],
    });
  };

  const insertBlock = (block: TEditorBlock, index: number) => {
    const blockId = generateId();
    const newChildrenIds = [...(childrenIds || [])];
    newChildrenIds.splice(index, 0, blockId);
    return onChange({
      blockId,
      block,
      childrenIds: newChildrenIds,
    });
  };

  if (!childrenIds || childrenIds.length === 0) {
    return <AddBlockButton placeholder onSelect={appendBlock} />;
  }

  return (
    <BlockDragContext.Provider value={drag}>
      {childrenIds.map((childId, i) => (
        <Fragment key={childId}>
          <AddBlockButton onSelect={(block) => insertBlock(block, i)} />
          <div style={{ position: 'relative' }} ref={nodeRef(childId)}>
            {markId === childId && <div style={markStyle(markSide)} />}
            <EditorBlock id={childId} />
          </div>
        </Fragment>
      ))}
      <AddBlockButton onSelect={appendBlock} />
    </BlockDragContext.Provider>
  );
}
