package tlsfingerprint

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sort"
	"testing"
	"time"

	utls "github.com/refraction-networking/utls"
	"github.com/stretchr/testify/require"
)

func websocketProfileExtensionIDs(t *testing.T, spec *utls.ClientHelloSpec) []uint16 {
	t.Helper()
	ids := make([]uint16, 0, len(spec.Extensions))
	for _, ext := range spec.Extensions {
		switch e := ext.(type) {
		case *utls.SNIExtension:
			ids = append(ids, 0)
		case *utls.StatusRequestExtension:
			ids = append(ids, 5)
		case *utls.SupportedCurvesExtension:
			ids = append(ids, 10)
		case *utls.SupportedPointsExtension:
			ids = append(ids, 11)
		case *utls.SignatureAlgorithmsExtension:
			ids = append(ids, 13)
		case *utls.ALPNExtension:
			ids = append(ids, 16)
		case *utls.ExtendedMasterSecretExtension:
			ids = append(ids, 23)
		case *utls.SessionTicketExtension:
			ids = append(ids, 35)
		case *utls.SupportedVersionsExtension:
			ids = append(ids, 43)
		case *utls.PSKKeyExchangeModesExtension:
			ids = append(ids, 45)
		case *utls.KeyShareExtension:
			ids = append(ids, 51)
		case *utls.GenericExtension:
			ids = append(ids, e.Id)
		default:
			t.Fatalf("unexpected extension type %T", ext)
		}
	}
	return ids
}

func TestCodexWebSocketProfileMatchesCapturedHandshake(t *testing.T) {
	profile := CodexWebSocketProfile()
	require.Equal(t, "codex_cli_0.170.0_linux_websocket", profile.Name)
	require.Equal(t, []uint16{
		0x1302, 0x1301, 0x1303, 0xc02c, 0xc02b, 0xcca9, 0xc030, 0xc02f, 0xcca8, 0x00ff,
	}, profile.CipherSuites)
	require.Equal(t, []uint16{0x11ec, 0x001d, 0x0017, 0x0018}, profile.Curves)
	require.Equal(t, []uint16{0}, profile.PointFormats)
	require.Equal(t, []uint16{
		0x0503, 0x0403, 0x0603, 0x0807, 0x0806, 0x0805, 0x0804,
		0x0601, 0x0501, 0x0401, 0x0904, 0x0905, 0x0906,
	}, profile.SignatureAlgorithms)
	require.Equal(t, []uint16{0x0304, 0x0303}, profile.SupportedVersions)
	require.Equal(t, []uint16{0x11ec, 0x001d}, profile.KeyShareGroups)
	require.Equal(t, []uint16{1}, profile.PSKModes)
	require.True(t, profile.RandomizeExtensionOrder)
	require.NotContains(t, profile.Extensions, uint16(16), "官方 WebSocket 握手不带 ALPN")

	spec := buildClientHelloSpecFromProfile(profile)
	require.Equal(t, profile.CipherSuites, spec.CipherSuites)
	ids := websocketProfileExtensionIDs(t, spec)
	sortedIDs := append([]uint16(nil), ids...)
	sort.Slice(sortedIDs, func(i, j int) bool { return sortedIDs[i] < sortedIDs[j] })
	require.Equal(t, []uint16{0, 5, 10, 11, 13, 23, 35, 43, 45, 51}, sortedIDs)

	var (
		versions []uint16
		groups   []utls.CurveID
		shares   []utls.KeyShare
		sigAlgs  []utls.SignatureScheme
	)
	for _, ext := range spec.Extensions {
		switch e := ext.(type) {
		case *utls.SupportedVersionsExtension:
			versions = e.Versions
		case *utls.SupportedCurvesExtension:
			groups = e.Curves
		case *utls.KeyShareExtension:
			shares = e.KeyShares
		case *utls.SignatureAlgorithmsExtension:
			sigAlgs = e.SupportedSignatureAlgorithms
		case *utls.ALPNExtension:
			t.Fatal("spec 中不应出现 ALPN 扩展")
		}
	}
	require.Equal(t, []uint16{0x0304, 0x0303}, versions)
	require.Equal(t, []utls.CurveID{0x11ec, 0x001d, 0x0017, 0x0018}, groups)
	require.Len(t, shares, 2)
	require.Equal(t, utls.CurveID(0x11ec), shares[0].Group)
	require.Equal(t, utls.CurveID(0x001d), shares[1].Group)
	require.Len(t, sigAlgs, 13)
	require.Equal(t, utls.SignatureScheme(0x0503), sigAlgs[0])
	require.Equal(t, utls.SignatureScheme(0x0906), sigAlgs[len(sigAlgs)-1])
}

func TestCodexWebSocketProfileRandomizesExtensionOrderPerHandshake(t *testing.T) {
	profile := CodexWebSocketProfile()
	seen := map[string]int{}
	for i := 0; i < 64; i++ {
		spec := buildClientHelloSpecFromProfile(profile)
		ids := websocketProfileExtensionIDs(t, spec)
		seen[fmt.Sprint(ids)]++
	}
	require.Greater(t, len(seen), 1, "扩展顺序必须随每次握手变化，不能固定为单一 JA3")
}

// captureWireClientHello 用真实的 uTLS 握手抓取新模板在网线上发出的
// ClientHello，确认 utls 接受 profile 的 SCSV/随机扩展顺序并原样编码。
func captureWireClientHello(t *testing.T, profile *Profile) (ciphers, extensions []uint16) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = listener.Close() }()
	helloCh := make(chan []byte, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			helloCh <- nil
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		header := make([]byte, 5)
		if _, readErr := io.ReadFull(conn, header); readErr != nil {
			helloCh <- nil
			return
		}
		recordLen := int(binary.BigEndian.Uint16(header[3:5]))
		payload := make([]byte, recordLen)
		if _, readErr := io.ReadFull(conn, payload); readErr != nil {
			helloCh <- nil
			return
		}
		helloCh <- append(header, payload...)
	}()
	base := func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, listener.Addr().String())
	}
	conn, _ := NewDialer(profile, base).DialTLSContext(context.Background(), "tcp", "example.test:443")
	if conn != nil {
		_ = conn.Close()
	}
	hello := <-helloCh
	require.NotNil(t, hello, "未能抓取 ClientHello")
	// TLS record(5) + handshake header(4) + legacy_version(2) + random(32) + session_id
	require.Greater(t, len(hello), 43)
	require.Equal(t, byte(22), hello[0])
	require.Equal(t, byte(1), hello[5])
	p := 9 + 2 + 32
	p += 1 + int(hello[p])
	cipherEnd := p + 2 + int(binary.BigEndian.Uint16(hello[p:p+2]))
	require.LessOrEqual(t, cipherEnd, len(hello))
	for i := p + 2; i < cipherEnd; i += 2 {
		ciphers = append(ciphers, binary.BigEndian.Uint16(hello[i:i+2]))
	}
	p = cipherEnd + 1 + int(hello[cipherEnd])
	extEnd := p + 2 + int(binary.BigEndian.Uint16(hello[p:p+2]))
	require.LessOrEqual(t, extEnd, len(hello))
	p += 2
	for p+4 <= extEnd {
		typ := binary.BigEndian.Uint16(hello[p : p+2])
		size := int(binary.BigEndian.Uint16(hello[p+2 : p+4]))
		p += 4 + size
		extensions = append(extensions, typ)
	}
	require.Equal(t, extEnd, p)
	return ciphers, extensions
}

func TestCodexWebSocketProfileWireHandshake(t *testing.T) {
	ciphers, extensions := captureWireClientHello(t, CodexWebSocketProfile())
	require.Equal(t, CodexWebSocketProfile().CipherSuites, ciphers)
	sort.Slice(extensions, func(i, j int) bool { return extensions[i] < extensions[j] })
	require.Equal(t, []uint16{0, 5, 10, 11, 13, 23, 35, 43, 45, 51}, extensions)
}

func TestShuffledExtensionOrderDoesNotMutateInput(t *testing.T) {
	original := []uint16{0, 5, 10, 11, 13, 23, 35, 43, 45, 51}
	before := append([]uint16(nil), original...)
	for i := 0; i < 16; i++ {
		shuffled := shuffledExtensionOrder(original)
		require.ElementsMatch(t, before, shuffled)
	}
	require.Equal(t, before, original)
}
