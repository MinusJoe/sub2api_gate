package tlsfingerprint

// codexWebSocketProfile 描述官方 Codex CLI 0.170.0（Linux）WebSocket 建连时
// 发出的 ClientHello。数据来自本仓库 2026-12-17 用本地 CONNECT 中继对
// wss://api.openai.com/v1/responses 的实测抓包（4 次运行、8 次握手）：
//
//   - cipher suites：4866,4865,4867,49196,49195,52393,49200,49199,52392,255
//   - extensions 集合：0,5,10,11,13,23,35,43,45,51；无 ALPN(16)
//   - supported_groups：4588(X25519MLKEM768),29,23,24
//   - key_share：4588(1216B),29(32B)
//   - signature_algorithms：见下方列表；supported_versions：0304,0303
//   - 扩展顺序每次握手随机变化（与 rustls 0.23 的随机化行为一致），所以
//     不能把某一次抓到的顺序写死成静态 JA3。
//
// 该模板只用于 WebSocket 建连；普通 HTTPS 推理请求仍使用
// CodexRustlsProfile（实测与官方的 HTTPS 握手一致）。
func codexWebSocketProfile() *Profile {
	return &Profile{
		Name: "codex_cli_0.170.0_linux_websocket",
		CipherSuites: []uint16{
			0x1302, // TLS_AES_256_GCM_SHA384
			0x1301, // TLS_AES_128_GCM_SHA256
			0x1303, // TLS_CHACHA20_POLY1305_SHA256
			0xc02c, // TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384
			0xc02b, // TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256
			0xcca9, // TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256
			0xc030, // TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384
			0xc02f, // TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256
			0xcca8, // TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256
			0x00ff, // TLS_EMPTY_RENEGOTIATION_INFO_SCSV
		},
		Curves: []uint16{
			0x11ec, // X25519MLKEM768
			0x001d, // X25519
			0x0017, // secp256r1
			0x0018, // secp384r1
		},
		PointFormats: []uint16{0},
		SignatureAlgorithms: []uint16{
			0x0503, 0x0403, 0x0603,
			0x0807, 0x0806, 0x0805, 0x0804,
			0x0601, 0x0501, 0x0401,
			0x0904, 0x0905, 0x0906,
		},
		// 扩展里不放 16(ALPN)，因此握手不协商 HTTP/2。
		ALPNProtocols:           nil,
		SupportedVersions:       []uint16{0x0304, 0x0303},
		KeyShareGroups:          []uint16{0x11ec, 0x001d},
		PSKModes:                []uint16{1}, // psk_dhe_ke
		Extensions:              []uint16{0, 5, 10, 11, 13, 23, 35, 43, 45, 51},
		EnableGREASE:            false,
		RandomizeExtensionOrder: true,
	}
}

// CodexWebSocketProfile 返回官方 Codex CLI WebSocket 指纹模板的副本，
// 避免调用方修改共享定义。
func CodexWebSocketProfile() *Profile {
	p := codexWebSocketProfile()
	clone := *p
	clone.CipherSuites = append([]uint16(nil), p.CipherSuites...)
	clone.Curves = append([]uint16(nil), p.Curves...)
	clone.PointFormats = append([]uint16(nil), p.PointFormats...)
	clone.SignatureAlgorithms = append([]uint16(nil), p.SignatureAlgorithms...)
	clone.SupportedVersions = append([]uint16(nil), p.SupportedVersions...)
	clone.KeyShareGroups = append([]uint16(nil), p.KeyShareGroups...)
	clone.PSKModes = append([]uint16(nil), p.PSKModes...)
	clone.Extensions = append([]uint16(nil), p.Extensions...)
	return &clone
}
