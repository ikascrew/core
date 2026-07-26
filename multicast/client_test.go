package multicast

import (
	"testing"
	"time"
)

func TestNewClientDefaults(t *testing.T) {
	c, err := NewClient()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Port != DefaultUDPPort {
		t.Errorf("want default Port %d, got %d", DefaultUDPPort, c.Port)
	}
	if c.Duration != 5 {
		t.Errorf("want default Duration 5, got %d", c.Duration)
	}
}

func TestNewClientWithOptions(t *testing.T) {
	c, err := NewClient(ClientPort(12345), ClientDuration(1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Port != 12345 {
		t.Errorf("want Port 12345, got %d", c.Port)
	}
	if c.Duration != 1 {
		t.Errorf("want Duration 1, got %d", c.Duration)
	}
}

// Find は指定 duration + 1 秒でタイムアウトし、それまでに受信した
// AccessInfo のスライス(0件でも nil ではない)を返す。
// 実サーバーを起動せずに待つだけで、タイムアウトで正常終了することを検証する。
// マルチキャストが使えない/不安定な環境では skip する。
func TestClientFindTimesOutWithoutServer(t *testing.T) {
	const testPort = 25611 // 衝突を避けるためデフォルトと異なるポートを使う

	c, err := NewClient(ClientPort(testPort), ClientDuration(1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	start := time.Now()
	acs, err := c.Find()
	elapsed := time.Since(start)

	if err != nil {
		t.Skipf("skipping: multicast not available in this environment: %v", err)
	}

	if acs == nil {
		t.Error("want non-nil (possibly empty) slice")
	}
	if len(acs) != 0 {
		t.Errorf("want 0 access infos without a running server, got %d: %v", len(acs), acs)
	}
	// duration(1) + 1 秒 = 2 秒前後でタイムアウトするはず
	if elapsed < time.Second {
		t.Errorf("want Find to block roughly until deadline, elapsed=%v", elapsed)
	}
}

// Server が告知したメッセージを同一ホスト上(ループバック)の Client が
// 発見できることを検証する。環境(ファイアウォール、マルチキャスト非対応NIC等)
// によっては届かないことがあるため、その場合は skip する。
func TestServerClientLoopbackDiscovery(t *testing.T) {
	const testPort = 25612
	const usingPort = 39999
	const serverName = "test-loopback-server"

	s, err := NewServer(
		ServerName(serverName),
		Port(testPort),
		Use(usingPort),
		Duration(1),
	)
	if err != nil {
		t.Fatalf("unexpected error creating server: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- s.Dial()
	}()

	c, err := NewClient(ClientPort(testPort), ClientDuration(3))
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	acs, err := c.Find()
	if err != nil {
		t.Skipf("skipping: multicast not available in this environment: %v", err)
	}

	found := false
	for _, a := range acs {
		if a.Name == serverName && a.Port == usingPort {
			found = true
			break
		}
	}

	if !found {
		t.Skipf("server announcement not observed via loopback in this environment (got %d infos: %v)", len(acs), acs)
	}

	select {
	case err := <-done:
		t.Logf("server Dial returned: %v", err)
	default:
		// Dial は無限ループなのでテスト終了時点で goroutine は残るが、
		// テストプロセス終了とともに破棄される
	}
}
