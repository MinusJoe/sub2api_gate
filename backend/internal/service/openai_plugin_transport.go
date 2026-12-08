package service

import (
	"errors"
	"net/http"

	"github.com/MACOS-DO/sub4api/internal/pkg/tlsfingerprint"
)

func (s *OpenAIGatewayService) SetPluginManager(manager *PluginManager) {
	s.pluginManager = manager
}

// doOpenAIUpstream 只在 OpenAI OAuth 能力绑定已启用时把真实请求交给插件。
// 插件返回标准 http.Response，响应解析、错误映射、SSE 和计费仍由现有核心链处理。
func (s *OpenAIGatewayService) doOpenAIUpstream(request *http.Request, proxyURL string, account *Account) (*http.Response, error) {
	if err := applyKimiOAuthRequestHeaders(request, account); err != nil {
		return nil, err
	}
	snapshot := snapshotCodexTicketHTTPRequest(request, account)
	consumeOpenAIAccountRPM(account.ID)
	if s.pluginManager != nil {
		response, handled, err := s.pluginManager.RoundTripOpenAIOAuth(request.Context(), request, proxyURL, account)
		if handled {
			tlsfingerprint.SetResponseStatus(response, request, tlsfingerprint.StatusPlugin)
			warnOpenAITLSFingerprintBypassedByPlugin(account)
			s.observeCodexTicketHTTPResponse(snapshot, response)
			return response, err
		}
	}
	// Compress only what goes over the wire, after every step that reads or
	// rewrites the body (including plugins) has run.
	if err := applyCodexRequestCompression(request, account); err != nil {
		return nil, err
	}
	// 插件未接管时才按账号解析 TLS Profile：解析器对未启用 enable_tls_fingerprint 的
	// 账号（含 API Key）返回 nil，此时仍然走 s.httpUpstream.Do，与引入开关前一致。
	if profile := openAITLSProfileFor(account); profile != nil {
		response, err := s.httpUpstream.DoWithTLS(request, proxyURL, account.ID, account.Concurrency, profile)
		s.observeCodexTicketHTTPResponse(snapshot, response)
		return response, err
	}
	response, err := s.httpUpstream.Do(request, proxyURL, account.ID, account.Concurrency)
	s.observeCodexTicketHTTPResponse(snapshot, response)
	return response, err
}

// doOpenAIAccountTestUpstream 让 OpenAI OAuth 账号测试与真实转发使用同一插件路径。
// API Key 和未命中插件的账号保持各自原有的 HTTPUpstream 行为。
func (s *AccountTestService) doOpenAIAccountTestUpstream(
	request *http.Request,
	proxyURL string,
	account *Account,
	useTLSFallback bool,
) (*http.Response, error) {
	if account.IsKimiOAuth() {
		if s.openaiGatewayService == nil {
			return nil, errors.New("kimi OAuth is unavailable")
		}
		fresh, err := s.openaiGatewayService.kimiOAuthService.GetAccount(request.Context(), account, false)
		if err != nil {
			return nil, err
		}
		account = fresh
		proxyURL = ""
		if account.ProxyID != nil {
			proxyURL = account.Proxy.URL()
		}
	}
	if err := applyKimiOAuthRequestHeaders(request, account); err != nil {
		return nil, err
	}
	if s.pluginManager != nil {
		response, handled, err := s.pluginManager.RoundTripOpenAIOAuth(request.Context(), request, proxyURL, account)
		if handled {
			tlsfingerprint.SetResponseStatus(response, request, tlsfingerprint.StatusPlugin)
			return response, err
		}
	}
	if useTLSFallback {
		return s.httpUpstream.DoWithTLS(
			request,
			proxyURL,
			account.ID,
			account.Concurrency,
			s.tlsFPProfileService.ResolveTLSProfile(account),
		)
	}
	return s.httpUpstream.Do(request, proxyURL, account.ID, account.Concurrency)
}

// doOpenAIUpstreamWithTLS ???????????(ticket ???)??:
// ???? TLS ???? utls,?????? Do ???
// ??:harvest ? req.Close=true ???????,??????,?????
func (s *OpenAIGatewayService) doOpenAIUpstreamWithTLS(req *http.Request, proxyURL string, account *Account) (*http.Response, error) {
	if profile := openAITLSProfileFor(account); profile != nil {
		return s.httpUpstream.DoWithTLS(req, proxyURL, account.ID, account.Concurrency, profile)
	}
	return s.httpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
}
