import type { Chat } from '@/types/chat.types';
import type { WorkspaceBadge } from '@/hooks/queries/useSidebarChatLists';
import { isCoarsePointer } from '@/utils/device';
import { SidebarChatItem } from './SidebarChatItem';
import type { ThreadRowDragProps } from './useThreadDrag';

// Bundle row handlers/state so pinned and recent sections forward one object.
export interface ChatRowProps {
  selectedChatId: string | null;
  splitChatIds: string[];
  dropdownChatId: string | null;
  streamingChatIdSet: Set<string>;
  blockedChatIdSet: Set<string>;
  completedChatIdSet: Set<string>;
  workspaceBadgeById: Map<string, WorkspaceBadge>;
  onChatSelect: (chatId: string) => void;
  onOpenInSplit?: (chatId: string) => void;
  canOpenChatInSplit: (chatId: string) => boolean;
  onDropdownClick: (e: React.MouseEvent<HTMLButtonElement>, chat: Chat) => void;
  // Right-click / long-press on a row.
  onChatMenuAt: (point: { x: number; y: number }, chat: Chat) => void;
  onArchive: (chat: Chat) => void;
  // Project group headers' options menu (grouped view).
  onOpenWorkspaceMenu: (e: React.MouseEvent<HTMLButtonElement>, workspaceId: string) => void;
  onWorkspaceMenuAt: (point: { x: number; y: number }, workspaceId: string) => void;
  // Dragging rows onto project folders; absent when no folders are shown.
  threadDrag?: (chat: Chat) => ThreadRowDragProps | undefined;
}

interface SidebarChatRowProps {
  chat: Chat;
  rowProps: ChatRowProps;
  // Inside a workspace folder the subtitle would repeat the folder name
  hideWorkspace?: boolean;
}

export function SidebarChatRow({ chat, rowProps, hideWorkspace = false }: SidebarChatRowProps) {
  const {
    selectedChatId,
    splitChatIds,
    dropdownChatId,
    streamingChatIdSet,
    blockedChatIdSet,
    completedChatIdSet,
    workspaceBadgeById,
    onChatSelect,
    onOpenInSplit,
    canOpenChatInSplit,
    onDropdownClick,
    onChatMenuAt,
    onArchive,
    threadDrag,
  } = rowProps;

  return (
    <SidebarChatItem
      chat={chat}
      isSelected={chat.id === selectedChatId}
      isActive={chat.id === selectedChatId || splitChatIds.includes(chat.id)}
      isDropdownOpen={dropdownChatId === chat.id}
      isChatStreaming={streamingChatIdSet.has(chat.id)}
      isChatBlocked={blockedChatIdSet.has(chat.id)}
      isChatCompleted={completedChatIdSet.has(chat.id)}
      workspaceBadge={hideWorkspace ? undefined : workspaceBadgeById.get(chat.workspace_id)}
      onSelect={onChatSelect}
      onOpenInSplit={onOpenInSplit}
      canOpenInSplit={canOpenChatInSplit(chat.id)}
      onDropdownClick={onDropdownClick}
      onMenuAt={onChatMenuAt}
      onArchive={onArchive}
      // A finger's drag scrolls the list; touch moves threads from the menu.
      drag={isCoarsePointer() ? undefined : threadDrag?.(chat)}
    />
  );
}
