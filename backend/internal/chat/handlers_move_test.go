package chat

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"agentrove/internal/auth"
	"agentrove/internal/db"
	"agentrove/internal/httpx"
	"agentrove/internal/models"
)

const otherWS = "55555555-5555-5555-5555-555555555555"

func newMoveTestModule(t *testing.T) (*Module, *db.DB) {
	t.Helper()
	m, d := newTestModule(t)
	withApp(m, d)
	now := db.Now()
	if _, err := d.Exec(`INSERT INTO workspaces (id, name, user_id, sandbox_id, workspace_path, created_at, updated_at)
		VALUES (?, 'other', ?, 'sb2', '/tmp/other', ?, ?)`, otherWS, testUser, now, now); err != nil {
		t.Fatal(err)
	}
	return m, d
}

func moveRequest(t *testing.T, m *Module, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPatch, "/api/v1/chat/chats/"+testChat, strings.NewReader(body))
	r.SetPathValue("chat_id", testChat)
	r = r.WithContext(auth.WithUser(r.Context(), &models.User{ID: testUser}))
	w := httptest.NewRecorder()
	httpx.Wrap(m.updateChat)(w, r)
	return w
}

func chatWorkspace(t *testing.T, d *db.DB) string {
	t.Helper()
	var ws string
	if err := d.QueryRow(`SELECT workspace_id FROM chats WHERE id = ?`, testChat).Scan(&ws); err != nil {
		t.Fatal(err)
	}
	return ws
}

func TestMoveChatToAnotherWorkspaceDropsCheckpoints(t *testing.T) {
	m, d := newMoveTestModule(t)
	now := db.Now()
	if _, err := d.Exec(`INSERT INTO chat_checkpoints (id, chat_id, assistant_message_id, base_head, created_at, updated_at)
		VALUES ('cp', ?, ?, 'abc', ?, ?)`, testChat, testMsg, now, now); err != nil {
		t.Fatal(err)
	}

	if w := moveRequest(t, m, `{"workspace_id":"`+otherWS+`"}`); w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if ws := chatWorkspace(t, d); ws != otherWS {
		t.Fatalf("workspace = %q, want %q", ws, otherWS)
	}
	var checkpoints int
	if err := d.QueryRow(`SELECT COUNT(1) FROM chat_checkpoints WHERE chat_id = ?`, testChat).Scan(&checkpoints); err != nil {
		t.Fatal(err)
	}
	if checkpoints != 0 {
		t.Fatalf("%d checkpoints left; they belong to the old project", checkpoints)
	}
}

func TestMoveChatRefusesWorktreeThread(t *testing.T) {
	m, d := newMoveTestModule(t)
	if _, err := d.Exec(`UPDATE chats SET worktree_cwd = '.worktrees/33333333' WHERE id = ?`, testChat); err != nil {
		t.Fatal(err)
	}

	if w := moveRequest(t, m, `{"workspace_id":"`+otherWS+`"}`); w.Code != http.StatusConflict {
		t.Fatalf("status %d, want 409: %s", w.Code, w.Body)
	}
	if ws := chatWorkspace(t, d); ws != testWS {
		t.Fatalf("worktree thread moved to %q", ws)
	}
}

func TestMoveChatRefusesWhileTurnRuns(t *testing.T) {
	m, d := newMoveTestModule(t)
	m.starting[testChat] = true

	if w := moveRequest(t, m, `{"workspace_id":"`+otherWS+`"}`); w.Code != http.StatusConflict {
		t.Fatalf("status %d, want 409: %s", w.Code, w.Body)
	}
	if ws := chatWorkspace(t, d); ws != testWS {
		t.Fatalf("running thread moved to %q", ws)
	}
}

func TestMoveChatToUnknownWorkspaceIsNotFound(t *testing.T) {
	m, _ := newMoveTestModule(t)

	if w := moveRequest(t, m, `{"workspace_id":"66666666-6666-6666-6666-666666666666"}`); w.Code != http.StatusNotFound {
		t.Fatalf("status %d, want 404: %s", w.Code, w.Body)
	}
}

func TestClaudeProjectDirMatchesTheCLI(t *testing.T) {
	if got := claudeProjectDir("/home/user/projects/my_app.v2"); got != "-home-user-projects-my-app-v2" {
		t.Fatalf("got %q", got)
	}
}
