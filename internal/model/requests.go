package model

type CreateModuleRequest struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

type CreatePolicyRequest struct {
	Allow         []string `json:"allow"`
	Deny          []string `json:"deny"`
	RejectUnknown bool     `json:"reject_unknown"`
}

type StatusRequest struct {
	Status string `json:"status"`
}
