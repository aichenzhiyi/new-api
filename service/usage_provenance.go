package service

import "github.com/QuantumNous/new-api/relaykit/dto"

// Preserve explicit adaptor provenance. A non-nil Usage can already contain
// gateway estimates, so it must not automatically be called upstream usage.
func usageProvenance(usage *dto.Usage) string {
	if usage == nil {
		return "local_estimate"
	}
	if usage.BillingUsage != nil {
		if usage.BillingUsage.Estimated {
			return "local_estimate"
		}
		if usage.BillingUsage.Source != "" {
			return "upstream"
		}
	}
	switch usage.UsageSource {
	case "upstream", "local", "estimated", "local_estimate", "fallback":
		return usage.UsageSource
	default:
		return "unknown"
	}
}
