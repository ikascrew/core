package multicast

import (
	"strings"
	"testing"
)

func TestServerTypeName(t *testing.T) {
	tests := []struct {
		name string
		t    ServerType
		want string
	}{
		{"ikascrew", TypeIkascrew, "ikascrew server"},
		{"ikasbox", TypeIkasbox, "ikasbox"},
		{"unknown", ServerType(99), "Type Not Found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.t.Name(); got != tt.want {
				t.Errorf("want %q, got %q", tt.want, got)
			}
		})
	}
}

func TestCreateAddress(t *testing.T) {
	tests := []struct {
		port int
		want string
	}{
		{15496, "224.0.0.224:15496"},
		{0, "224.0.0.224:0"},
		{55555, "224.0.0.224:55555"},
	}

	for _, tt := range tests {
		got := createAddress(tt.port)
		if got != tt.want {
			t.Errorf("createAddress(%d) = %q, want %q", tt.port, got, tt.want)
		}
	}
}

func TestAccessInfoString(t *testing.T) {
	m := AccessInfo{
		Name:    "srv1",
		Type:    TypeIkascrew,
		Address: "127.0.0.1",
		Port:    55555,
	}
	s := m.String()

	for _, want := range []string{"srv1", "ikascrew server", "127.0.0.1", "55555"} {
		if !strings.Contains(s, want) {
			t.Errorf("want String() to contain %q, got %q", want, s)
		}
	}
}

func TestMulticastInterfacesNoError(t *testing.T) {
	// 環境依存だが少なくともエラーにならず呼び出せることを確認する。
	// マルチキャスト可能なインターフェースが1つも無い CI 環境もありうるため
	// 件数までは断定しない。
	ifs, err := multicastInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ifs == nil {
		t.Error("want non-nil slice (even if empty)")
	}
}

func TestConstants(t *testing.T) {
	if MulticastAddress != "224.0.0.224" {
		t.Errorf("unexpected MulticastAddress: %s", MulticastAddress)
	}
	if DefaultUDPPort != 15496 {
		t.Errorf("unexpected DefaultUDPPort: %d", DefaultUDPPort)
	}
	if DefaultServerPort != 55555 {
		t.Errorf("unexpected DefaultServerPort: %d", DefaultServerPort)
	}
	if DefaultDatabasePort != 5555 {
		t.Errorf("unexpected DefaultDatabasePort: %d", DefaultDatabasePort)
	}
}
