package xray

import (
	"testing"

	"github.com/cedar2025/xboard-node/internal/config"
	"github.com/cedar2025/xboard-node/internal/kernel"
	"github.com/cedar2025/xboard-node/internal/model"
	"github.com/cedar2025/xboard-node/internal/panel"
	ss2022 "github.com/xtls/xray-core/proxy/shadowsocks_2022"
)

func TestApplyStreamSettings_PreservesReusePort(t *testing.T) {
	nc := panel.NodeConfig{
		Protocol:   "vless",
		ServerPort: 443,
		Network:    "tcp",
		TLS:        2,
		Flow:       "xtls-rprx-vision",
		TLSSettings: map[string]any{
			"private_key": "pk",
			"short_id":    "abcd",
			"server_name": "us.example.com",
		},
	}
	cfg := buildConfig(testKernelCfg, testNodeSpec(&nc), testUsers, kernel.TLSCert{})
	ib := cfg["inbounds"].([]M)[0]
	ss := ib["streamSettings"].(M)
	sockopt, ok := ss["sockopt"].(M)
	if !ok || sockopt["reusePort"] != true {
		t.Fatalf("expected streamSettings.sockopt.reusePort=true to be preserved, got %#v", ss["sockopt"])
	}
}

func TestBuildHysteria_PreservesReusePort(t *testing.T) {
	nc := panel.NodeConfig{
		Protocol:   "hysteria",
		Version:    2,
		ServerPort: 443,
	}
	cfg := buildConfig(testKernelCfg, testNodeSpec(&nc), testUsers, kernel.TLSCert{
		CertPEM: []byte("CERT"),
		KeyPEM:  []byte("KEY"),
	})
	ib := cfg["inbounds"].([]M)[0]
	ss := ib["streamSettings"].(M)
	sockopt, ok := ss["sockopt"].(M)
	if !ok || sockopt["reusePort"] != true {
		t.Fatalf("expected hysteria streamSettings.sockopt.reusePort=true, got %#v", ss["sockopt"])
	}
}

func TestApplyRealityRuntimeOverride_DerivesServerNamesWhenBlank(t *testing.T) {
	nc := panel.NodeConfig{
		Protocol:   "vless",
		ServerPort: 443,
		Network:    "tcp",
		TLS:        2,
		TLSSettings: map[string]any{
			"private_key": "pk",
			"short_id":    "abcd",
			"server_name": "   ",
			"dest":        "sg.example.com:443",
		},
	}
	kcfg := config.KernelConfig{
		Type:                    "xray",
		LogLevel:                "warn",
		XrayRealityDestOverride: "127.0.0.1:8001",
		XrayRealityXver:         1,
	}
	cfg := buildConfig(kcfg, testNodeSpec(&nc), testUsers, kernel.TLSCert{})
	ib := cfg["inbounds"].([]M)[0]
	reality := ib["streamSettings"].(M)["realitySettings"].(M)
	if reality["dest"] != "127.0.0.1:8001" || reality["xver"] != 1 {
		t.Fatalf("unexpected reality override: %#v", reality)
	}
	names, ok := reality["serverNames"].([]string)
	if !ok || len(names) != 1 || names[0] != "sg.example.com" {
		t.Fatalf("expected serverNames=[sg.example.com], got %#v", reality["serverNames"])
	}
}

func TestBuildConfig_DirectDomainStrategy(t *testing.T) {
	kcfg := config.KernelConfig{
		Type:                 "xray",
		LogLevel:             "warn",
		DirectDomainStrategy: "prefer_ipv4",
	}
	nc := panel.NodeConfig{
		Protocol:   "vless",
		ServerPort: 443,
	}
	cfg := buildConfig(kcfg, testNodeSpec(&nc), testUsers, kernel.TLSCert{})
	outbounds := cfg["outbounds"].([]M)
	direct := outbounds[0]
	if direct["tag"] != "direct" || direct["protocol"] != "freedom" {
		t.Fatalf("unexpected direct outbound: %#v", direct)
	}
	settings, ok := direct["settings"].(M)
	if !ok || settings["domainStrategy"] != "UseIPv4v6" {
		t.Fatalf("expected direct domainStrategy=UseIPv4v6, got %#v", direct["settings"])
	}
}

func TestToMemoryUser_SS2022EncodesFixedLengthBase64Key(t *testing.T) {
	cipher := "2022-blake3-aes-128-gcm"
	u := model.UserSpec{ID: 1, UUID: "279d4f89-3a2c-488d-a67c-2d39a72acdde"}
	wantKey, ok := encodeSS2022UserKey(cipher, u.UUID)
	if !ok {
		t.Fatal("expected valid ss2022 key")
	}

	mu, err := toMemoryUser("shadowsocks", &model.NodeSpec{
		Protocol: "shadowsocks",
		Cipher:   cipher,
	}, u)
	if err != nil {
		t.Fatalf("toMemoryUser() error = %v", err)
	}
	acct, ok := mu.Account.(*ss2022.MemoryAccount)
	if !ok {
		t.Fatalf("expected *ss2022.MemoryAccount, got %T", mu.Account)
	}
	if acct.Key != wantKey {
		t.Fatalf("ss2022 MemoryAccount.Key = %q, want %q", acct.Key, wantKey)
	}
}
