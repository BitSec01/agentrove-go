package chat

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"agentrove/internal/db"
	"agentrove/internal/httpx"
	"agentrove/internal/models"
	"agentrove/internal/sandbox"
)

var (
	errMoveWorktree = httpx.Conflict("This thread works in its own worktree of the project, so it can't move to another one.")
	errMoveBusy     = httpx.Conflict("This thread is still working. Move it once it's done.")
)

// moveChat files the chat under another of the user's workspaces; its next
// turn runs in that project's folder. Checkpoints are dropped, since restoring
// one would rewrite the old project's files.
func (m *Module) moveChat(ctx context.Context, userID string, c *models.Chat, workspaceID string) error {
	ws, err := m.a.Store.GetWorkspace(ctx, userID, workspaceID)
	if err != nil {
		return err
	}
	if ws.ID == c.WorkspaceID {
		return nil
	}
	if db.Deref(c.WorktreeCwd) != "" {
		return errMoveWorktree
	}
	if !m.reserve(c.ID) {
		return errMoveBusy
	}
	defer func() {
		m.unreserve(c.ID)
		go func() { _ = m.runQueued(c.ID, userID, false) }()
	}()
	m.mu.Lock()
	background := len(m.bgTasks[c.ID]) > 0
	m.mu.Unlock()
	if background {
		return errMoveBusy
	}
	// The live CLI runs in the old folder and still writes its transcript.
	m.sessions.terminate(c.ID)
	if c.SessionID != nil && c.Provider == models.ProviderClaude {
		m.copyClaudeTranscript(ctx, userID, c, ws)
	}
	return m.a.DB.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE chats SET workspace_id = ?, updated_at = ? WHERE id = ?`, ws.ID, db.Now(), c.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM chat_checkpoints WHERE chat_id = ?`, c.ID)
		return err
	})
}

var claudeProjectDirChars = regexp.MustCompile(`[^a-zA-Z0-9]`)

// claudeProjectDir is the folder under $CLAUDE_CONFIG_DIR/projects where the
// Claude CLI keeps the transcripts of sessions started in cwd.
func claudeProjectDir(cwd string) string {
	return claudeProjectDirChars.ReplaceAllString(cwd, "-")
}

// copyClaudeTranscript puts the chat's Claude transcript where --resume looks
// for it from the new workspace's folder. Best effort: without it the next
// turn starts a fresh session (see "No conversation found" in turn.go).
func (m *Module) copyClaudeTranscript(ctx context.Context, userID string, c *models.Chat, ws *models.Workspace) {
	warn := func(err error) {
		slog.Warn("copy claude transcript to moved chat's project", "chat", c.ID, "err", err)
	}
	profile, err := m.chatProfile(ctx, userID, c)
	if err != nil {
		warn(err)
		return
	}
	sb, err := m.a.Sandboxes.For(ws)
	if err != nil {
		warn(err)
		return
	}
	// Found by session id, so the old folder's name needn't be rebuilt; a
	// subagent dir next to the transcript goes along.
	const script = `src=$(ls -d "$CFG"/projects/*/"$SID".jsonl 2>/dev/null | head -n1)
[ -n "$src" ] || exit 0
mkdir -p "$CFG/projects/$DST"
cp -p "$src" "$CFG/projects/$DST/"
if [ -d "${src%.jsonl}" ]; then cp -rp "${src%.jsonl}" "$CFG/projects/$DST/"; fi`
	res, err := sb.Exec(ctx, sandbox.ExecRequest{
		Cmd: []string{"bash", "-c", script},
		Env: map[string]string{
			"CFG": profile.ConfigDir(),
			"SID": *c.SessionID,
			"DST": claudeProjectDir(sb.Resolve("")),
		},
		Timeout: 30 * time.Second,
	})
	if err != nil {
		warn(err)
	} else if res.ExitCode != 0 {
		warn(fmt.Errorf("exit %d: %s", res.ExitCode, strings.TrimSpace(res.Output())))
	}
}
