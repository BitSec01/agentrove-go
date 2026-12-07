import { useCallback, useRef, useState, type DragEvent } from 'react';
import type { Chat } from '@/types/chat.types';

// Own drag type, so folder drags, files or text never move threads.
const THREAD_DRAG_TYPE = 'application/x-agentrove-thread';

export interface ThreadRowDragProps {
  dragging: boolean;
  onDragStart: (e: DragEvent<HTMLElement>) => void;
  onDragEnd: () => void;
}

export interface ThreadDropProps {
  // A thread from another folder is over this one.
  dropping: boolean;
  onDragOver: (e: DragEvent<HTMLElement>) => void;
  onDragLeave: (e: DragEvent<HTMLElement>) => void;
  onDrop: (e: DragEvent<HTMLElement>) => void;
}

// A thread worktree is a checkout of its project, so it can't move.
export const canMoveThread = (chat: Chat) => !chat.worktree_cwd;

// Native drag and drop of threads onto workspace folders; returns the props
// for each row and each folder.
export function useThreadDrag(onMove: (chat: Chat, workspaceId: string) => void) {
  const [draggingId, setDraggingId] = useState<string | null>(null);
  const [dropTarget, setDropTarget] = useState<string | null>(null);
  // dataTransfer can't be read during dragover, and draggingId lags a frame.
  const activeRef = useRef<Chat | null>(null);

  const reset = useCallback(() => {
    activeRef.current = null;
    setDraggingId(null);
    setDropTarget(null);
  }, []);

  const row = (chat: Chat): ThreadRowDragProps | undefined => {
    if (!canMoveThread(chat)) return undefined;
    return {
      dragging: draggingId === chat.id,
      onDragStart: (e) => {
        e.dataTransfer.effectAllowed = 'move';
        e.dataTransfer.setData(THREAD_DRAG_TYPE, chat.id);
        // Restyling the source during dragstart can cancel the drag in Chrome.
        activeRef.current = chat;
        requestAnimationFrame(() => {
          if (activeRef.current?.id === chat.id) setDraggingId(chat.id);
        });
      },
      onDragEnd: reset,
    };
  };

  const folder = (workspaceId: string): ThreadDropProps => ({
    dropping: dropTarget === workspaceId,
    onDragOver: (e) => {
      const chat = activeRef.current;
      if (!chat || !e.dataTransfer.types.includes(THREAD_DRAG_TYPE)) return;
      if (chat.workspace_id === workspaceId) {
        setDropTarget((prev) => (prev === workspaceId ? null : prev));
        return;
      }
      e.preventDefault();
      e.dataTransfer.dropEffect = 'move';
      setDropTarget(workspaceId);
    },
    onDragLeave: (e) => {
      // Leaving into a child still counts as over this folder.
      if (e.currentTarget.contains(e.relatedTarget as Node | null)) return;
      setDropTarget((prev) => (prev === workspaceId ? null : prev));
    },
    onDrop: (e) => {
      const chat = activeRef.current;
      if (!chat || !e.dataTransfer.getData(THREAD_DRAG_TYPE)) return;
      e.preventDefault();
      reset();
      if (chat.workspace_id !== workspaceId) onMove(chat, workspaceId);
    },
  });

  return { row, folder };
}
