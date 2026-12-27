package kernel

import "testing"

func TestNeedsGeoRaw(t *testing.T) {
	rawIP := []map[string]any{
		{"type": "field", "ip": []any{"geoip:cn", "geoip:private"}, "outboundTag": "block"},
	}
	if !NeedsGeoIPRaw(rawIP) {
		t.Fatal("expected NeedsGeoIPRaw to detect geoip: in raw ip list")
	}
	if NeedsGeoSiteRaw(rawIP) {
		t.Fatal("did not expect NeedsGeoSiteRaw to match ip-only rule")
	}

	rawSite := []map[string]any{
		{"type": "field", "domain": []string{"geosite:category-ads-all"}, "outboundTag": "block"},
	}
	if !NeedsGeoSiteRaw(rawSite) {
		t.Fatal("expected NeedsGeoSiteRaw to detect geosite: in raw domain list")
	}
	if NeedsGeoIPRaw(rawSite) {
		t.Fatal("did not expect NeedsGeoIPRaw to match domain-only rule")
	}

	singboxRaw := []map[string]any{
		{"geoip": []string{"cn"}, "outbound": "block"},
	}
	if !NeedsGeoIPRaw(singboxRaw) {
		t.Fatal("expected NeedsGeoIPRaw to detect geoip key")
	}
}
