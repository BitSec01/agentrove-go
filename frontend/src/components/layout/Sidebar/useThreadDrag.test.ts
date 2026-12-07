// @vitest-environment happy-dom

import type { DragEvent } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import type { Chat } from '@/types/chat.types';
import { useThreadDrag } from './useThreadDrag';

const chat = (over: Partial<Chat> = {}) =>
  ({ id: 'c1', workspace_id: 'ws-a', worktree_cwd: null, ...over }) as Chat;

function dragEvent() {
  const data = new Map<string, string>();
  const target = document.createElement('div');
  return {
    currentTarget: target,
    relatedTarget: null,
    preventDefault: vi.fn(),
    dataTransfer: {
      get types() {
        return [...data.keys()];
      },
      setData: (type: string, value: string) => data.set(type, value),
      getData: (type: string) => data.get(type) ?? '',
      effectAllowed: 'none',
      dropEffect: 'none',
    },
  } as unknown as DragEvent<HTMLElement>;
}

function dragOnto(workspaceId: string, dragged = chat()) {
  const onMove = vi.fn();
  const { result } = renderHook(() => useThreadDrag(onMove));
  const e = dragEvent();
  act(() => result.current.row(dragged)!.onDragStart(e));
  act(() => result.current.folder(workspaceId).onDragOver(e));
  const accepted = (e.preventDefault as ReturnType<typeof vi.fn>).mock.calls.length > 0;
  act(() => result.current.folder(workspaceId).onDrop(e));
  return { onMove, accepted };
}

describe('useThreadDrag', () => {
  it('moves a thread dropped on another folder', () => {
    const dragged = chat();
    const { onMove, accepted } = dragOnto('ws-b', dragged);
    expect(accepted).toBe(true);
    expect(onMove).toHaveBeenCalledWith(dragged, 'ws-b');
  });

  it('ignores a drop on the folder the thread is already in', () => {
    const { onMove, accepted } = dragOnto('ws-a');
    expect(accepted).toBe(false);
    expect(onMove).not.toHaveBeenCalled();
  });

  it('does not let a worktree thread be dragged', () => {
    const { result } = renderHook(() => useThreadDrag(vi.fn()));
    expect(result.current.row(chat({ worktree_cwd: '.worktrees/c1' }))).toBeUndefined();
  });
});
