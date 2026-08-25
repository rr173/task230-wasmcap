package model

func CanAnalyze(status string) bool {
	return status == ModuleParsed || status == ModuleAnalyzed || status == ModuleViolating || status == ModuleVerified
}
func CanSeal(status string) bool    { return status == ModuleVerified || status == ModuleViolating }
func IsTerminal(status string) bool { return status == ModuleSealed }
