package mcpserver

import (
	"context"
	"slices"
	"testing"

	"agentrove/internal/app"
	"agentrove/internal/db"
	"agentrove/internal/models"
)

const (
	usedChat   = "44444444-4444-4444-4444-444444444444"
	unusedChat = "55555555-5555-5555-5555-555555555555"
	otherChat  = "66666666-6666-6666-6666-666666666666"
)

func seedChats(t *testing.T, m *Module) {
	t.Helper()
	now := db.Now()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := m.a.DB.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO workspaces (id, name, user_id, sandbox_id, sandbox_provider, workspace_path, created_at, updated_at)
		VALUES (?, 'ws', ?, 'sb', 'host', '/tmp', ?, ?)`, wsID, userID, now, now)
	exec(`INSERT INTO users (id, email, username, hashed_password, is_active, created_at, updated_at)
		VALUES ('77777777-7777-7777-7777-777777777777', 'o@b.c', 'o', 'x', 1, ?, ?)`, now, now)
	for _, c := range []struct{ id, user string }{{usedChat, userID}, {unusedChat, userID}, {otherChat, "77777777-7777-7777-7777-777777777777"}} {
		exec(`INSERT INTO chats (id, title, user_id, workspace_id, created_at, updated_at) VALUES (?, 't', ?, ?, ?, ?)`,
			c.id, c.user, wsID, now, now)
	}
	exec(`INSERT INTO messages (id, chat_id, role, content_text, created_at, updated_at) VALUES ('m1', ?, 'user', 'hi', ?, ?)`,
		usedChat, now, now)
}

func TestListChatsReportsUsage(t *testing.T) {
	m := newModule(t)
	seedChats(t, m)
	full := &caller{userID: userID, fullAccess: true}
	if _, err := m.a.DB.Exec(`UPDATE chats SET archived_at = ? WHERE id = ?`, db.Now(), unusedChat); err != nil {
		t.Fatal(err)
	}
	if got := callTool(t, m, full, "list_chats", map[string]any{})["chats"].([]any); len(got) != 1 {
		t.Fatalf("archived chat listed by default: %v", got)
	}
	counts := map[string]float64{}
	for _, c := range callTool(t, m, full, "list_chats", map[string]any{"include_archived": true})["chats"].([]any) {
		row := c.(map[string]any)
		counts[row["id"].(string)] = row["message_count"].(float64)
	}
	if counts[usedChat] != 1 || counts[unusedChat] != 0 || len(counts) != 2 {
		t.Fatalf("message counts: %v", counts)
	}
}

func TestDeleteChats(t *testing.T) {
	m := newModule(t)
	seedChats(t, m)
	var deleted []string
	m.a.Hooks.DeleteChats = func(_ context.Context, _ string, ids []string) error {
		deleted = append(deleted, ids...)
		return nil
	}
	self := &caller{userID: userID, chatID: usedChat, fullAccess: true}
	toolErr(t, m, self, "delete_chats", map[string]any{"chat_ids": []string{unusedChat, usedChat}})
	if len(deleted) != 0 {
		t.Fatalf("deleted alongside the current chat: %v", deleted)
	}

	out := callTool(t, m, self, "delete_chats", map[string]any{"chat_ids": []string{unusedChat, unusedChat, otherChat}})
	if !slices.Equal(deleted, []string{unusedChat}) {
		t.Fatalf("deleted %v, want only the caller's own chat once", deleted)
	}
	if nf := out["not_found"].([]any); len(nf) != 1 || nf[0] != otherChat {
		t.Fatalf("not_found: %v", nf)
	}
}

func TestUpdateChat(t *testing.T) {
	m := newModule(t)
	seedChats(t, m)
	var got app.ChatUpdate
	m.a.Hooks.UpdateChat = func(ctx context.Context, userID, chatID string, u app.ChatUpdate) (*models.Chat, error) {
		got = u
		return m.a.Store.GetChat(ctx, userID, chatID)
	}
	self := &caller{userID: userID, chatID: usedChat, fullAccess: true}
	toolErr(t, m, self, "update_chat", map[string]any{"chat_id": unusedChat})
	toolErr(t, m, self, "update_chat", map[string]any{"chat_id": usedChat, "workspace_id": wsID})

	callTool(t, m, self, "update_chat", map[string]any{"chat_id": usedChat, "title": "Renamed", "archived": true})
	if got.Title == nil || *got.Title != "Renamed" || got.Archived == nil || !*got.Archived || got.WorkspaceID != nil || got.Pinned != nil {
		t.Fatalf("update passed on: %+v", got)
	}
}
