package config

import "testing"

func TestValidate_RealityXverRequiresDestOverride(t *testing.T) {
	base := func(k KernelConfig) *Config {
		return &Config{
			Panel:  PanelConfig{URL: "https://panel.example.com", Token: "token", NodeID: 1},
			Kernel: k,
		}
	}

	if err := base(KernelConfig{Type: "xray", XrayRealityXver: 1}).validate(); err == nil {
		t.Fatal("expected error when xray_reality_xver is set without xray_reality_dest_override")
	}
	if err := base(KernelConfig{Type: "xray", XrayRealityDestOverride: "127.0.0.1:8001", XrayRealityXver: 3}).validate(); err == nil {
		t.Fatal("expected error for xray_reality_xver > 2")
	}
	if err := base(KernelConfig{Type: "xray", XrayRealityDestOverride: "127.0.0.1:8001", XrayRealityXver: -1}).validate(); err == nil {
		t.Fatal("expected error for negative xray_reality_xver")
	}
	if err := base(KernelConfig{Type: "xray", XrayRealityDestOverride: "127.0.0.1:8001", XrayRealityXver: 1}).validate(); err != nil {
		t.Fatalf("valid reality override rejected: %v", err)
	}
	if err := base(KernelConfig{Type: "xray", XrayRealityDestOverride: "127.0.0.1:8001", XrayRealityXver: 0}).validate(); err != nil {
		t.Fatalf("valid reality override with xver=0 rejected: %v", err)
	}
}

func TestValidate_DirectDomainStrategyAndNormalization(t *testing.T) {
	cfg := &Config{
		Panel:  PanelConfig{URL: "https://panel.example.com", Token: "token", NodeID: 1},
		Kernel: KernelConfig{Type: "xray", DirectDomainStrategy: "UseIPv4v6"},
	}
	if err := cfg.validate(); err != nil {
		t.Fatalf("valid direct_domain_strategy rejected: %v", err)
	}

	cfg.Kernel.DirectDomainStrategy = "prefer_ipv4"
	if err := cfg.validate(); err != nil {
		t.Fatalf("prefer_ipv4 alias rejected: %v", err)
	}

	cfg.Kernel.DirectDomainStrategy = "bogus"
	if err := cfg.validate(); err == nil {
		t.Fatal("invalid direct_domain_strategy accepted")
	}

	cases := []struct {
		kernel string
		input  string
		want   string
	}{
		{"xray", "prefer_ipv4", "UseIPv4v6"},
		{"xray", "ipv4_only", "UseIPv4"},
		{"xray", "UseIPv4v6", "UseIPv4v6"},
		{"xray", "ForceIPv4v6", "ForceIPv4v6"},
		{"singbox", "UseIPv4v6", "prefer_ipv4"},
		{"singbox", "UseIPv4", "ipv4_only"},
		{"singbox", "prefer_ipv6", "prefer_ipv6"},
		{"singbox", "AsIs", ""},
	}
	for _, tc := range cases {
		if got := NormalizeDirectDomainStrategy(tc.kernel, tc.input); got != tc.want {
			t.Errorf("NormalizeDirectDomainStrategy(%q, %q) = %q, want %q", tc.kernel, tc.input, got, tc.want)
		}
	}
}
