// Package app holds the shared dependencies every feature module receives.
package app

import (
	"context"
	"encoding/json"

	"agentrove/internal/auth"
	"agentrove/internal/claudecli"
	"agentrove/internal/config"
	"agentrove/internal/db"
	"agentrove/internal/events"
	"agentrove/internal/models"
	"agentrove/internal/profiles"
	"agentrove/internal/sandbox"
	"agentrove/internal/store"
)

type App struct {
	Cfg       *config.Config
	DB        *db.DB
	Auth      *auth.Service
	Keys      *auth.Keys
	Hub       *events.Hub
	Sandboxes *sandbox.Manager
	Store     *store.Store
	// Profiles are the provider accounts chats run on.
	Profiles *profiles.Service
	// ClaudeCLI is the server-managed Claude CLI (nil: the image's).
	ClaudeCLI *claudecli.Updater

	// Late-bound hooks so modules can call each other without import cycles.
	// Set by main after all modules are constructed.
	Hooks Hooks
}

// Hooks are cross-module entry points. A nil hook means the feature is absent.
type Hooks struct {
	// StartChatTurn starts an agent turn in a chat as if the user sent prompt.
	// Used by automations and the MCP server.
	StartChatTurn func(req ChatTurnRequest) (ChatTurnResult, error)
	// CancelChatTurn interrupts a running turn.
	CancelChatTurn func(chatID string) error
	// ChatTurnActive reports whether a chat has a turn running.
	ChatTurnActive func(chatID string) bool
	// GenerateText runs a one-shot, tool-less Claude prompt with the user's
	// Claude login (commit messages, PR descriptions, titles).
	GenerateText func(ctx context.Context, userID, modelID, systemPrompt, prompt string) (string, error)
	// UpdateChat renames, pins, archives or moves one of the user's chats, as
	// PATCH /chat/chats/{id}.
	UpdateChat func(ctx context.Context, userID, chatID string, u ChatUpdate) (*models.Chat, error)
	// DeleteChats soft-deletes the user's chats, stopping their agents.
	DeleteChats func(ctx context.Context, userID string, chatIDs []string) error
	// CreateWorkspace provisions a project, as POST /workspaces.
	CreateWorkspace func(ctx context.Context, userID string, req WorkspaceCreate) (*models.Workspace, error)
	// UpdateWorkspace renames a project or sets its folder icon and color, as
	// PATCH /workspaces/{id}.
	UpdateWorkspace func(ctx context.Context, userID, workspaceID string, u WorkspaceUpdate) (*models.Workspace, error)
	// OnChatDeleted lets modules clean up per-chat state (processes, worktrees).
	OnChatDeleted []func(chatID string)
	// OnWorkspaceDeleted lets modules clean up per-workspace state.
	OnWorkspaceDeleted []func(workspaceID string)
}

// ChatUpdate is the body of PATCH /chat/chats/{id}; nil fields stay as they are.
type ChatUpdate struct {
	Title  *string `json:"title"`
	Pinned *bool   `json:"pinned"`
	// Archived hides the chat from the lists until restored (or deleted
	// after the archive TTL).
	Archived *bool `json:"archived"`
	// ProfileID switches an empty thread's profile; once it has messages
	// the profile is fixed (the client opens a new thread instead).
	ProfileID *string `json:"profile_id"`
	// WorkspaceID moves the chat to another project.
	WorkspaceID *string `json:"workspace_id"`
}

// WorkspaceCreate is the body of POST /workspaces.
type WorkspaceCreate struct {
	Name            *string `json:"name"`
	SourceType      *string `json:"source_type"`
	WorkspacePath   *string `json:"workspace_path"`
	GitURL          *string `json:"git_url"`
	SandboxProvider string  `json:"sandbox_provider"`
}

// WorkspaceUpdate is the body of PATCH /workspaces/{id}. Icon and Color stay
// raw so an explicit null (back to the default) differs from absent.
type WorkspaceUpdate struct {
	Name  *string         `json:"name"`
	Icon  json.RawMessage `json:"icon"`
	Color json.RawMessage `json:"color"`
}

// ChatTurnRequest mirrors the fields of POST /chat/chat.
type ChatTurnRequest struct {
	UserID              string
	ChatID              string
	Prompt              string
	ModelID             string
	PermissionMode      string
	ThinkingMode        *string
	Worktree            bool
	BaseBranch          *string
	SelectedPersonaName string
	Attachments         []AttachmentInput
	// OnDone runs once the turn reaches a terminal state.
	OnDone func(status string, content string)
	// Unattended turns (automations, MCP workers) auto-approve and never ask.
	Unattended bool
}

type AttachmentInput struct {
	FileURL  string  `json:"file_url"`
	FilePath *string `json:"file_path"`
	FileType string  `json:"file_type"`
	Filename *string `json:"filename"`
}

type ChatTurnResult struct {
	ChatID       string  `json:"chat_id"`
	MessageID    string  `json:"message_id"`
	LastSeq      int64   `json:"last_seq"`
	CheckpointID *string `json:"checkpoint_id"`
	WorktreeCwd  *string `json:"worktree_cwd"`
}
