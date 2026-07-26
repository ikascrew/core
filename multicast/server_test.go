package multicast

import "testing"

func TestNewServerDefaults(t *testing.T) {
	s, err := NewServer()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Name != "ikascrew" {
		t.Errorf("want default Name 'ikascrew', got %q", s.Name)
	}
	if s.UDPPort != DefaultUDPPort {
		t.Errorf("want default UDPPort %d, got %d", DefaultUDPPort, s.UDPPort)
	}
	if s.Type != TypeIkascrew {
		t.Errorf("want default Type TypeIkascrew, got %v", s.Type)
	}
	if s.UsingPort != DefaultServerPort {
		t.Errorf("want default UsingPort %d, got %d", DefaultServerPort, s.UsingPort)
	}
	if s.Duration != 5 {
		t.Errorf("want default Duration 5, got %d", s.Duration)
	}
}

func TestNewServerWithOptions(t *testing.T) {
	s, err := NewServer(
		ServerName("myserver"),
		Port(12345),
		Use(9999),
		Duration(2),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.Name != "myserver" {
		t.Errorf("want Name 'myserver', got %q", s.Name)
	}
	if s.UDPPort != 12345 {
		t.Errorf("want UDPPort 12345, got %d", s.UDPPort)
	}
	if s.UsingPort != 9999 {
		t.Errorf("want UsingPort 9999, got %d", s.UsingPort)
	}
	if s.Duration != 2 {
		t.Errorf("want Duration 2, got %d", s.Duration)
	}
}

// Type(TypeIkasbox) は UsingPort がまだデフォルト(DefaultServerPort)の
// ときだけ DefaultDatabasePort に切り替える
func TestTypeOptionSwitchesUsingPortForIkasbox(t *testing.T) {
	s, err := NewServer(Type(TypeIkasbox))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Type != TypeIkasbox {
		t.Errorf("want Type TypeIkasbox, got %v", s.Type)
	}
	if s.UsingPort != DefaultDatabasePort {
		t.Errorf("want UsingPort switched to %d, got %d", DefaultDatabasePort, s.UsingPort)
	}
}

// Use() で明示的にポートを指定した後に Type(TypeIkasbox) を適用すると
// UsingPort が DefaultServerPort のときのみ切り替わるロジックのため、
// 明示指定が優先されて上書きされないことを確認する
func TestTypeOptionDoesNotOverrideExplicitUsingPort(t *testing.T) {
	s, err := NewServer(Use(7777), Type(TypeIkasbox))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.UsingPort != 7777 {
		t.Errorf("want UsingPort to remain 7777, got %d", s.UsingPort)
	}
}

func TestTypeOptionIkascrewDoesNotChangeUsingPort(t *testing.T) {
	s, err := NewServer(Type(TypeIkascrew))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.UsingPort != DefaultServerPort {
		t.Errorf("want UsingPort unchanged at %d, got %d", DefaultServerPort, s.UsingPort)
	}
}
