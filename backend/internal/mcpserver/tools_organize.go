package mcpserver

import (
	"context"
	"encoding/json"
	"time"

	"agentrove/internal/app"
	"agentrove/internal/automation"
)

// maxDeleteChats caps one delete_chats call, so a runaway agent can't wipe
// the whole sidebar in a single step.
const maxDeleteChats = 100

// --- organising chats and projects (sidebar threads and folders) ---

func (m *Module) updateChat(ctx context.Context, c *caller, args json.RawMessage) (any, error) {
	var a struct {
		ChatID      string  `json:"chat_id"`
		Title       *string `json:"title"`
		WorkspaceID *string `json:"workspace_id"`
		Pinned      *bool   `json:"pinned"`
		Archived    *bool   `json:"archived"`
	}
	if err := decode(args, &a); err != nil {
		return nil, err
	}
	update := m.a.Hooks.UpdateChat
	if update == nil {
		return nil, errorf("Chat runtime unavailable")
	}
	if a.Title == nil && a.WorkspaceID == nil && a.Pinned == nil && a.Archived == nil {
		return nil, errorf("Pass at least one of title, workspace_id, pinned or archived.")
	}
	if c.chatID != "" && a.ChatID == c.chatID && a.WorkspaceID != nil {
		return nil, errorf("Cannot move the current chat from within its own turn.")
	}
	chat, err := update(ctx, c.userID, a.ChatID, app.ChatUpdate{
		Title: a.Title, WorkspaceID: a.WorkspaceID, Pinned: a.Pinned, Archived: a.Archived,
	})
	if err != nil {
		return nil, err
	}
	automation.PublishChatEvent(m.a, c.userID, map[string]any{"kind": "chats_updated"})
	return map[string]any{
		"id": chat.ID, "title": chat.Title, "workspace_id": chat.WorkspaceID,
		"pinned": chat.PinnedAt.Valid, "archived": chat.ArchivedAt.Valid,
	}, nil
}

func (m *Module) deleteChats(ctx context.Context, c *caller, args json.RawMessage) (any, error) {
	var a struct {
		ChatIDs []string `json:"chat_ids"`
	}
	if err := decode(args, &a); err != nil {
		return nil, err
	}
	del := m.a.Hooks.DeleteChats
	if del == nil {
		return nil, errorf("Chat runtime unavailable")
	}
	if len(a.ChatIDs) == 0 {
		return nil, errorf("chat_ids must not be empty")
	}
	if len(a.ChatIDs) > maxDeleteChats {
		return nil, errorf("Delete at most %d chats per call.", maxDeleteChats)
	}
	ids := []string{}
	notFound := []string{}
	seen := map[string]bool{}
	for _, id := range a.ChatIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		if c.chatID != "" && id == c.chatID {
			return nil, errorf("Cannot delete the current chat from within its own turn.")
		}
		if _, err := m.a.Store.GetChat(ctx, c.userID, id); err != nil {
			notFound = append(notFound, id)
			continue
		}
		ids = append(ids, id)
	}
	if err := del(ctx, c.userID, ids); err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		automation.PublishChatEvent(m.a, c.userID, map[string]any{"kind": "chats_updated"})
	}
	return map[string]any{"deleted": ids, "not_found": notFound}, nil
}

func (m *Module) createWorkspace(ctx context.Context, c *caller, args json.RawMessage) (any, error) {
	var a struct {
		Name   string  `json:"name"`
		GitURL *string `json:"git_url"`
	}
	if err := decode(args, &a); err != nil {
		return nil, err
	}
	create := m.a.Hooks.CreateWorkspace
	if create == nil {
		return nil, errorf("Projects unavailable")
	}
	req := app.WorkspaceCreate{Name: &a.Name}
	if a.GitURL != nil && *a.GitURL != "" {
		source := "git"
		req.SourceType, req.GitURL = &source, a.GitURL
	}
	// Same budget as the HTTP handler: a clone can take a while.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer cancel()
	ws, err := create(ctx, c.userID, req)
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": ws.ID, "name": ws.Name}, nil
}

func (m *Module) updateWorkspace(ctx context.Context, c *caller, args json.RawMessage) (any, error) {
	var a struct {
		WorkspaceID string          `json:"workspace_id"`
		Name        *string         `json:"name"`
		Icon        json.RawMessage `json:"icon"`
		Color       json.RawMessage `json:"color"`
	}
	if err := decode(args, &a); err != nil {
		return nil, err
	}
	update := m.a.Hooks.UpdateWorkspace
	if update == nil {
		return nil, errorf("Projects unavailable")
	}
	ws, err := update(ctx, c.userID, a.WorkspaceID, app.WorkspaceUpdate{Name: a.Name, Icon: a.Icon, Color: a.Color})
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": ws.ID, "name": ws.Name, "icon": ws.Icon, "color": ws.Color}, nil
}
