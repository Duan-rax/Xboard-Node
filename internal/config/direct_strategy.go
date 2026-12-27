package config

import (
	"fmt"
	"strings"
)

func validateKernelRealityOverride(destOverride string, xver int) error {
	if xver < 0 || xver > 2 {
		return fmt.Errorf("kernel.xray_reality_xver must be 0, 1, or 2, got %d", xver)
	}
	if xver != 0 && strings.TrimSpace(destOverride) == "" {
		return fmt.Errorf("kernel.xray_reality_xver requires kernel.xray_reality_dest_override to be set")
	}
	return nil
}

func validateDirectDomainStrategy(strategy string) error {
	trimmed := strings.TrimSpace(strategy)
	if trimmed == "" {
		return nil
	}
	if _, ok := canonicalDirectDomainStrategy(trimmed); !ok {
		return fmt.Errorf(
			"kernel.direct_domain_strategy %q is unsupported (use prefer_ipv4, ipv4_only, prefer_ipv6, ipv6_only, AsIs, UseIP, UseIPv4, UseIPv6, UseIPv4v6, UseIPv6v4, ForceIP, ForceIPv4, ForceIPv6, ForceIPv4v6, or ForceIPv6v4)",
			strategy,
		)
	}
	return nil
}

func canonicalDirectDomainStrategy(strategy string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(strategy)) {
	case "asis":
		return "AsIs", true
	case "useip":
		return "UseIP", true
	case "useipv4", "ipv4_only":
		return "UseIPv4", true
	case "useipv6", "ipv6_only":
		return "UseIPv6", true
	case "useipv4v6", "prefer_ipv4":
		return "UseIPv4v6", true
	case "useipv6v4", "prefer_ipv6":
		return "UseIPv6v4", true
	case "forceip":
		return "ForceIP", true
	case "forceipv4":
		return "ForceIPv4", true
	case "forceipv6":
		return "ForceIPv6", true
	case "forceipv4v6":
		return "ForceIPv4v6", true
	case "forceipv6v4":
		return "ForceIPv6v4", true
	default:
		return "", false
	}
}

// NormalizeDirectDomainStrategy translates kernel.direct_domain_strategy into
// the native domain strategy value for the target kernel ("xray" or "singbox").
func NormalizeDirectDomainStrategy(kernelType, strategy string) string {
	canonical, ok := canonicalDirectDomainStrategy(strategy)
	if !ok {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(kernelType)) {
	case "xray":
		return canonical
	case "singbox", "sing-box":
		switch canonical {
		case "UseIPv4", "ForceIPv4":
			return "ipv4_only"
		case "UseIPv6", "ForceIPv6":
			return "ipv6_only"
		case "UseIPv4v6", "ForceIPv4v6":
			return "prefer_ipv4"
		case "UseIPv6v4", "ForceIPv6v4":
			return "prefer_ipv6"
		default:
			return ""
		}
	default:
		return ""
	}
}
