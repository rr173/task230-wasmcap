package policy

func Classify(capability string, allow, deny []string, rejectUnknown bool) (string, string) {
	if contains(deny, capability) {
		return "denied_capability", "deny rule takes precedence over allow"
	}
	if contains(allow, capability) {
		return "", ""
	}
	if rejectUnknown {
		return "unknown_capability", "capability is absent from the policy"
	}
	return "", ""
}
