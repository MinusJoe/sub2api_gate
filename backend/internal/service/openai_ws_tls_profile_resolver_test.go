package service

import (
	"testing"

	"github.com/MACOS-DO/sub4api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
)

func TestResolveWSTLSProfileUsesWebSocketTemplateByDefault(t *testing.T) {
	svc := &TLSFingerprintProfileService{}
	account := &Account{
		ID:       9001,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Extra:    map[string]any{"enable_tls_fingerprint": true},
	}
	require.Equal(t, tlsfingerprint.CodexWebSocketProfile(), svc.ResolveWSTLSProfile(account))
	require.Equal(t, tlsfingerprint.CodexRustlsProfile(), svc.ResolveTLSProfile(account),
		"HTTPS 推理请求保持原有官方模板")

	require.Nil(t, svc.ResolveWSTLSProfile(&Account{Platform: PlatformOpenAI, Type: AccountTypeOAuth}))
	require.Nil(t, svc.ResolveWSTLSProfile(nil))
}

func TestOpenAIWSTLSProfileResolverIsSeparateFromHTTPResolver(t *testing.T) {
	t.Cleanup(func() {
		SetOpenAITLSProfileResolver(nil)
		SetOpenAIWSTLSProfileResolver(nil)
	})
	want := tlsfingerprint.CodexWebSocketProfile()
	SetOpenAITLSProfileResolver(nil)
	SetOpenAIWSTLSProfileResolver(func(*Account) *tlsfingerprint.Profile { return want })

	account := &Account{ID: 9002}
	require.Same(t, want, openAIWSTLSProfileFor(account))
	require.Nil(t, openAITLSProfileFor(account), "WS 模板不得泄漏到 HTTP 路径")
}
