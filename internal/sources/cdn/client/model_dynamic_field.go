package client

// DynamicField - DynamicField struct
type DynamicField struct {
	Id           string              `json:"id,omitempty"`
	Name         string              `json:"name"`
	Description  string              `json:"description,omitempty"`
	Namespace    string              `json:"namespace,omitempty"`
	Type         string              `json:"type"`
	Scope        string              `json:"scope,omitempty"`
	Values       []DynamicFieldValue `json:"values"`
	AllowedPlans []int32             `json:"allowed_plans,omitempty"`
	CreatedAt    string              `json:"created_at,omitempty"`
	UpdatedAt    string              `json:"updated_at,omitempty"`
}
