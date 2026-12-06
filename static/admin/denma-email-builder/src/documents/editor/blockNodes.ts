// denma: each block's element on the canvas, by id, for the block list to scroll to.
export const blockNodes = new Map<string, HTMLElement>();

// blockNodeRef registers a block's element while it's on the canvas.
export const blockNodeRef = (id: string) => (el: HTMLElement | null) => {
  if (el) blockNodes.set(id, el);
  else blockNodes.delete(id);
};
