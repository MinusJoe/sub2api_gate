//go:build unit

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MACOS-DO/sub4api/internal/config"
	"github.com/MACOS-DO/sub4api/internal/pkg/tlsfingerprint"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestForwardPreservesOfficialCodexShape(t *testing.T) {
	gin.SetMode(gin.TestMode)
	SetOpenAITLSProfileResolver(func(*Account) *tlsfingerprint.Profile { return tlsfingerprint.CodexRustlsProfile() })
	t.Cleanup(func() { SetOpenAITLSProfileResolver(nil) })

	const (
		installation = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		session      = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
		turn         = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	)
	embedded, err := json.Marshal(map[string]any{
		"installation_id": installation, "session_id": session, "thread_id": session,
		"turn_id": turn, "root_turn_id": turn, "window_id": session + ":0",
	})
	require.NoError(t, err)
	clientMetadata := map[string]any{
		"session_id": session, "thread_id": session, "turn_id": turn, "root_turn_id": turn,
		"x-codex-installation-id": installation, "x-codex-window-id": session + ":0",
		"x-codex-turn-metadata": string(embedded),
	}
	body := map[string]any{
		"model": "gpt-5.4", "stream": true, "store": false,
		"input": []any{
			map[string]any{"type": "message", "role": "developer", "content": []any{map[string]any{"type": "input_text", "text": "base instructions"}}},
			map[string]any{"type": "message", "role": "user", "content": []any{map[string]any{"type": "input_text", "text": "hello"}}},
		},
		"tools": []any{}, "tool_choice": "auto", "parallel_tool_calls": true,
		"reasoning": map[string]any{"summary": "auto"}, "include": []any{"reasoning.encrypted_content"},
		"prompt_cache_key": session, "client_metadata": clientMetadata,
	}
	bodyJSON, err := json.Marshal(body)
	require.NoError(t, err)

	resp := newJSONResponse(http.StatusOK, "data: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_fixture\",\"output\":[]}}\n\n")
	resp.Header.Set("Content-Type", "text/event-stream")
	upstream := &queuedHTTPUpstream{responses: []*http.Response{resp}}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"access_token": "tok_fixture", "chatgpt_account_id": "acct_fixture"},
		Extra:       map[string]any{"enable_tls_fingerprint": true}}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("originator", "codex_exec")
	req.Header.Set("user-agent", "codex_exec/0.170.0 (Ubuntu 26.4.0; x86_64) unknown (codex_exec; 0.170.0)")
	req.Header.Set("session-id", session)
	req.Header.Set("thread-id", session)
	req.Header.Set("x-client-request-id", session)
	req.Header.Set("x-codex-window-id", session+":0")
	req.Header.Set("x-codex-turn-metadata", string(embedded))
	req.Header.Set("x-codex-beta-features", "remote_compaction_v2")
	c.Set("api_key_id", int64(77))
	c.Request = req

	_, _ = svc.Forward(context.Background(), c, account, bodyJSON)
	require.Len(t, upstream.requests, 1)
	out := upstream.requests[0]
	scopedSession := out.Header.Get("session-id")
	require.NotEmpty(t, scopedSession)
	require.NotEqual(t, session, scopedSession)
	require.Equal(t, scopedSession, out.Header.Get("thread-id"))
	require.Equal(t, scopedSession, out.Header.Get("x-client-request-id"))
	require.Equal(t, scopedSession+":0", out.Header.Get("x-codex-window-id"))
	require.Empty(t, out.Header.Get("session_id"), "官方形态不应附旧版下划线 session_id")
	require.Empty(t, out.Header.Get("conversation_id"), "官方形态不应附旧版 conversation_id")

	var outBody map[string]any
	raw, _ := out.GetBody()
	require.NoError(t, json.NewDecoder(raw).Decode(&outBody))
	require.NotContains(t, outBody, "instructions", "developer 指令已在 input 中，不能重复注入顶层 instructions")
	require.Equal(t, scopedSession, outBody["prompt_cache_key"])
	cm, ok := outBody["client_metadata"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, scopedSession, cm["session_id"])
	require.Equal(t, scopedSession, cm["thread_id"])
	require.Equal(t, scopedSession+":0", cm["x-codex-window-id"])
	require.Equal(t, cm["turn_id"], cm["root_turn_id"])
	var tm map[string]any
	require.NoError(t, json.Unmarshal([]byte(out.Header.Get("x-codex-turn-metadata")), &tm))
	require.Equal(t, scopedSession, tm["session_id"])
	require.Equal(t, scopedSession, tm["thread_id"])
	require.Equal(t, out.Header.Get("x-codex-window-id"), tm["window_id"])
	require.Equal(t, tm["turn_id"], tm["root_turn_id"])
}

func TestBuildOpenAIWSHeadersPreservesOfficialCodexShape(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const (
		installation = "11111111-1111-4111-8111-111111111111"
		session      = "22222222-2222-4222-8222-222222222222"
		turn         = "33333333-3333-4333-8333-333333333333"
	)
	embedded, err := json.Marshal(map[string]any{
		"installation_id": installation, "session_id": session, "thread_id": session,
		"turn_id": turn, "root_turn_id": turn, "window_id": session + ":0", "request_kind": "turn",
	})
	require.NoError(t, err)
	account := &Account{ID: 2, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"access_token": "tok_fixture", "chatgpt_account_id": "acct_fixture"},
		Extra:       map[string]any{"enable_tls_fingerprint": true}}
	svc := &OpenAIGatewayService{cfg: &config.Config{}}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	req := httptest.NewRequest(http.MethodGet, "/v1/responses", nil)
	req.Header.Set("originator", "codex_exec")
	req.Header.Set("user-agent", "codex_exec/0.170.0 (Ubuntu 26.4.0; x86_64) unknown (codex_exec; 0.170.0)")
	req.Header.Set("openai-beta", "responses_websockets=2026-02-06")
	req.Header.Set("x-codex-beta-features", "remote_compaction_v2")
	req.Header.Set("x-codex-window-id", session+":0")
	req.Header.Set("x-codex-turn-metadata", string(embedded))
	req.Header.Set("x-client-request-id", session)
	req.Header.Set("session-id", session)
	req.Header.Set("thread-id", session)
	c.Set("api_key_id", int64(77))
	c.Request = req

	headers, _, err := svc.buildOpenAIWSHeaders(context.Background(), c, account, "tok_fixture", OpenAIWSProtocolDecision{}, true, "", string(embedded), session, "gpt-5.4", "")
	require.NoError(t, err)
	scopedSession := headers.Get("session-id")
	require.NotEmpty(t, scopedSession)
	require.NotEqual(t, session, scopedSession)
	require.Equal(t, scopedSession, headers.Get("thread-id"))
	require.Equal(t, scopedSession, headers.Get("x-client-request-id"))
	require.Equal(t, scopedSession+":0", headers.Get("x-codex-window-id"))
	require.Equal(t, openAIWSBetaV2Value, headers.Get("OpenAI-Beta"))
	require.Empty(t, headers.Get("session_id"), "官方形状 WS 握手不应带旧版下划线 session_id")
	require.Empty(t, headers.Get("conversation_id"), "官方形状 WS 握手不应带旧版 conversation_id")
	var tm map[string]any
	require.NoError(t, json.Unmarshal([]byte(headers.Get("x-codex-turn-metadata")), &tm))
	require.Equal(t, scopedSession, tm["session_id"])
	require.Equal(t, scopedSession, tm["thread_id"])
	require.Equal(t, headers.Get("x-codex-window-id"), tm["window_id"])
	require.Equal(t, tm["turn_id"], tm["root_turn_id"])
}
