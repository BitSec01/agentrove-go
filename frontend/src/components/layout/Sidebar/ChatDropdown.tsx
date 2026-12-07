import { memo, useState, type Ref } from 'react';
import {
  Archive,
  ChevronLeft,
  ChevronRight,
  Edit2,
  FolderInput,
  Trash2,
  Pin,
  PinOff,
  Sparkles,
  SplitSquareHorizontal,
} from 'lucide-react';
import { FloatingTooltip } from '@/components/ui/FloatingTooltip/FloatingTooltip';
import type { Chat } from '@/types/chat.types';
import { stripMarkdownTitle } from '@/utils/format';
import { formatRelativeTime } from '@/utils/date';
import { folderIcon } from './folderAppearance';
import { SidebarMenu, SidebarMenuDivider, SidebarMenuItem } from './SidebarMenu';
import styles from './ChatDropdown.module.scss';

export interface MoveTarget {
  id: string;
  name: string;
  icon?: string | null;
}

interface ChatDropdownProps {
  ref?: Ref<HTMLDivElement>;
  chat: Chat;
  position: { top: number; left: number };
  onRename: (chat: Chat) => void;
  onRegenerateTitle: (chat: Chat) => void;
  onDelete: (chatId: string) => void;
  onTogglePin: (chat: Chat) => void;
  onArchive: (chat: Chat) => void;
  onOpenInSplit?: (chatId: string) => void;
  splitDisabled?: boolean;
  // Projects the thread can move to; absent when it can't move.
  moveTargets?: MoveTarget[];
  onMove: (chat: Chat, target: MoveTarget) => void;
  onClose?: () => void;
}

// "Move to project" swaps the items for the project list in the same panel.
export const ChatDropdown = memo(function ChatDropdown({
  ref,
  chat,
  position,
  onRename,
  onRegenerateTitle,
  onDelete,
  onTogglePin,
  onArchive,
  onOpenInSplit,
  splitDisabled = false,
  moveTargets,
  onMove,
  onClose,
}: ChatDropdownProps) {
  const [moving, setMoving] = useState(false);
  const isPinned = !!chat.pinned_at;
  const title = stripMarkdownTitle(chat.title);

  // Keyed so each view mounts fresh and takes focus (Escape closes it).
  if (moving && moveTargets) {
    return (
      <SidebarMenu
        key="move"
        ref={ref}
        position={position}
        onClose={onClose}
        title={title}
        subtitle="Move to project"
      >
        <SidebarMenuItem icon={ChevronLeft} onClick={() => setMoving(false)}>
          Back
        </SidebarMenuItem>
        <SidebarMenuDivider />
        <div className={styles['move-list']}>
          {moveTargets.map((target) => (
            <SidebarMenuItem
              key={target.id}
              icon={folderIcon(target.icon)}
              onClick={() => onMove(chat, target)}
              disabled={target.id === chat.workspace_id}
            >
              {target.name}
            </SidebarMenuItem>
          ))}
        </div>
      </SidebarMenu>
    );
  }

  return (
    <SidebarMenu
      key="menu"
      ref={ref}
      position={position}
      onClose={onClose}
      title={title}
      subtitle={`Updated ${formatRelativeTime(chat.updated_at)}`}
    >
      <SidebarMenuItem icon={isPinned ? PinOff : Pin} onClick={() => onTogglePin(chat)}>
        {isPinned ? 'Unpin' : 'Pin'}
      </SidebarMenuItem>
      {onOpenInSplit && (
        <FloatingTooltip
          content={splitDisabled ? 'Split view is full (max 4 chats)' : ''}
          className={styles['split-tooltip']}
        >
          <SidebarMenuItem
            icon={SplitSquareHorizontal}
            onClick={() => onOpenInSplit(chat.id)}
            disabled={splitDisabled}
          >
            Open in split
          </SidebarMenuItem>
        </FloatingTooltip>
      )}
      <SidebarMenuItem icon={Edit2} onClick={() => onRename(chat)}>
        Rename
      </SidebarMenuItem>
      <SidebarMenuItem icon={Sparkles} onClick={() => onRegenerateTitle(chat)}>
        Regenerate title
      </SidebarMenuItem>
      {moveTargets && (
        <SidebarMenuItem
          icon={FolderInput}
          onClick={() => setMoving(true)}
          trailing={<ChevronRight aria-hidden />}
        >
          Move to project…
        </SidebarMenuItem>
      )}
      <SidebarMenuItem icon={Archive} onClick={() => onArchive(chat)}>
        Archive
      </SidebarMenuItem>
      <SidebarMenuItem icon={Trash2} onClick={() => onDelete(chat.id)} danger>
        Delete
      </SidebarMenuItem>
    </SidebarMenu>
  );
});
