package service

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCodexAccountIdentityPreservesOfficialSessionRelationships(t *testing.T) {
	const (
		installation = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		session      = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
		turn         = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
		contextWin   = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	)
	account := &Account{ID: 11, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{
		"chatgpt_account_id": "chatgpt-account-relations",
		"chatgpt_user_id":    "chatgpt-user-relations",
	}}
	embedded := map[string]any{
		"installation_id":   installation,
		"session_id":        session,
		"thread_id":         session,
		"turn_id":           turn,
		"root_turn_id":      turn,
		"window_id":         session + ":0",
		"context_window_id": contextWin,
		"model":             "gpt-5.4",
	}
	embeddedRaw, err := json.Marshal(embedded)
	require.NoError(t, err)
	values := map[string]any{
		"session_id":              session,
		"thread_id":               session,
		"turn_id":                 turn,
		"root_turn_id":            turn,
		"x-codex-installation-id": installation,
		"x-codex-window-id":       session + ":0",
		"x-client-request-id":     session,
		"x-codex-turn-metadata":   string(embeddedRaw),
	}

	require.True(t, applyCodexAccountIdentityFields(values, account, 77))
	require.True(t, applyCodexAccountIdentityEmbeddedMetadata(values, account, 77))
	scopedSession, _ := values["session_id"].(string)
	scopedThread, _ := values["thread_id"].(string)
	scopedTurn, _ := values["turn_id"].(string)
	scopedRootTurn, _ := values["root_turn_id"].(string)
	scopedRequest, _ := values["x-client-request-id"].(string)
	scopedWindow, _ := values["x-codex-window-id"].(string)
	require.NotEqual(t, session, scopedSession)
	require.NotEqual(t, turn, scopedTurn)
	require.Equal(t, scopedSession, scopedThread, "新线程下 session 与 thread 必须共享同一 UUID")
	require.Equal(t, scopedSession, scopedRequest, "x-client-request-id 必须与 thread 一致")
	require.Equal(t, scopedSession+":0", scopedWindow, "window_id 必须保留 <thread>:0 形态")
	require.Equal(t, scopedTurn, scopedRootTurn, "root turn 的 root_turn_id 必须与 turn_id 一致")

	var scopedEmbedded map[string]any
	turnMetadata, ok := values["x-codex-turn-metadata"].(string)
	require.True(t, ok)
	require.NoError(t, json.Unmarshal([]byte(turnMetadata), &scopedEmbedded))
	require.Equal(t, scopedSession, scopedEmbedded["session_id"])
	require.Equal(t, scopedSession, scopedEmbedded["thread_id"])
	require.Equal(t, scopedTurn, scopedEmbedded["turn_id"])
	require.Equal(t, scopedTurn, scopedEmbedded["root_turn_id"])
	require.Equal(t, scopedSession+":0", scopedEmbedded["window_id"])
	require.Equal(t, contextWin, scopedEmbedded["context_window_id"], "独立 context_window_id 不属于会话命名空间，保持原值")
}

func TestCodexAccountIdentityHeadersMatchBodyRelationships(t *testing.T) {
	const (
		session = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
		turn    = "ffffffff-ffff-4fff-8fff-ffffffffffff"
	)
	account := &Account{ID: 12, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{
		"chatgpt_account_id": "chatgpt-account-headers",
	}}
	embeddedRaw, _ := json.Marshal(map[string]any{
		"session_id":   session,
		"thread_id":    session,
		"turn_id":      turn,
		"root_turn_id": turn,
		"window_id":    session + ":0",
	})
	h := make(http.Header)
	h.Set("session-id", session)
	h.Set("thread-id", session)
	h.Set("x-client-request-id", session)
	h.Set("x-codex-window-id", session+":0")
	h.Set("x-codex-turn-metadata", string(embeddedRaw))
	applyCodexAccountIdentityHeaders(h, account, 77)

	require.Equal(t, h.Get("session-id"), h.Get("thread-id"))
	require.Equal(t, h.Get("session-id"), h.Get("x-client-request-id"))
	require.Equal(t, h.Get("session-id")+":0", h.Get("x-codex-window-id"))
	require.NotEqual(t, session, h.Get("session-id"))

	var metadata map[string]any
	require.NoError(t, json.Unmarshal([]byte(h.Get("x-codex-turn-metadata")), &metadata))
	require.Equal(t, h.Get("session-id"), metadata["session_id"])
	require.Equal(t, h.Get("session-id"), metadata["thread_id"])
	require.Equal(t, metadata["turn_id"], metadata["root_turn_id"])
	require.Equal(t, h.Get("x-codex-window-id"), metadata["window_id"])
}
