package singbox

import (
	"testing"

	"github.com/cedar2025/xboard-node/internal/config"
	"github.com/cedar2025/xboard-node/internal/kernel"
	"github.com/cedar2025/xboard-node/internal/panel"
)

func TestBuildConfig_DirectDomainStrategy(t *testing.T) {
	kcfg := config.KernelConfig{
		Type:                 "singbox",
		LogLevel:             "warn",
		DirectDomainStrategy: "UseIPv4v6",
	}
	nc := panel.NodeConfig{
		Protocol:   "shadowsocks",
		ServerPort: 8388,
		Cipher:     "aes-128-gcm",
	}
	cfg := buildConfig(kcfg, testNodeSpec(&nc), testUsers, kernel.TLSCert{})
	outbounds := cfg["outbounds"].([]M)
	direct := outbounds[0]
	if direct["tag"] != "direct" || direct["type"] != "direct" {
		t.Fatalf("unexpected direct outbound: %#v", direct)
	}
	if direct["domain_strategy"] != "prefer_ipv4" {
		t.Fatalf("expected direct domain_strategy=prefer_ipv4, got %#v", direct["domain_strategy"])
	}
}
