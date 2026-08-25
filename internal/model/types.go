package model

import "time"

type ID string

type Module struct {
	ID           ID        `json:"id"`
	Name         string    `json:"name"`
	Digest       string    `json:"digest"`
	Source       string    `json:"source"`
	Status       string    `json:"status"`
	ParseVersion int       `json:"parse_version"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Import struct {
	ID         ID     `json:"id"`
	ModuleID   ID     `json:"module_id"`
	Namespace  string `json:"namespace"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Capability string `json:"capability"`
}

type Function struct {
	ID       ID     `json:"id"`
	ModuleID ID     `json:"module_id"`
	Name     string `json:"name"`
	Exported bool   `json:"exported"`
	Entry    bool   `json:"entry"`
	Digest   string `json:"digest"`
}

type Edge struct {
	ID       ID     `json:"id"`
	ModuleID ID     `json:"module_id"`
	From     string `json:"from"`
	To       string `json:"to"`
	Kind     string `json:"kind"`
	Site     string `json:"site"`
}

type Policy struct {
	ID            ID       `json:"id"`
	ModuleID      ID       `json:"module_id"`
	Version       int      `json:"version"`
	Allow         []string `json:"allow"`
	Deny          []string `json:"deny"`
	RejectUnknown bool     `json:"reject_unknown"`
	Status        string   `json:"status"`
}

type Analysis struct {
	ID             ID     `json:"id"`
	ModuleID       ID     `json:"module_id"`
	PolicyVersion  int    `json:"policy_version"`
	Status         string `json:"status"`
	ReachableJSON  string `json:"reachable_json"`
	CapabilityJSON string `json:"capability_json"`
	Summary        string `json:"summary"`
}

type Finding struct {
	ID          ID     `json:"id"`
	ModuleID    ID     `json:"module_id"`
	AnalysisID  ID     `json:"analysis_id"`
	Capability  string `json:"capability"`
	Kind        string `json:"kind"`
	PathJSON    string `json:"path_json"`
	Status      string `json:"status"`
	Explanation string `json:"explanation"`
}

type Proof struct {
	ID            ID        `json:"id"`
	ModuleID      ID        `json:"module_id"`
	PolicyVersion int       `json:"policy_version"`
	Version       int       `json:"version"`
	Status        string    `json:"status"`
	RootHash      string    `json:"root_hash"`
	Document      string    `json:"document"`
	CreatedAt     time.Time `json:"created_at"`
}

const (
	ModuleReceived      = "received"
	ModuleParsed        = "parsed"
	ModuleAnalyzed      = "analyzed"
	ModuleViolating     = "violating"
	ModuleVerified      = "verified"
	ModuleSealed        = "sealed"
	PolicyDraft         = "draft"
	PolicyActive        = "active"
	PolicySuperseded    = "superseded"
	AnalysisPending     = "pending"
	AnalysisRunning     = "running"
	AnalysisComplete    = "complete"
	AnalysisFailed      = "failed"
	FindingOpen         = "open"
	FindingAcknowledged = "acknowledged"
	FindingSuppressed   = "suppressed"
	ProofDraft          = "draft"
	ProofPublished      = "published"
	ProofSuperseded     = "superseded"
)
