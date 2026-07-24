package client

// API facing schemas

type FlatConfig struct {
	Systems      []FlatSystem      `json:"systems"`
	Capabilities []FlatCapability  `json:"capabilities"`
	Requirements []FlatRequirement `json:"requirements"`
}

type FlatSystem struct {
	Name     string `json:"name"`
	Host     string `json:"host,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type FlatCapability struct {
	Name    string `json:"name"`
	System  string `json:"system"`
	Handler string `json:"handler,omitempty"`
	Cmd     string `json:"cmd,omitempty"`
	State   *bool  `json:"state,omitempty"`
}

type FlatRequirement struct {
	Name     string `json:"name"`
	System   string `json:"system"`
	Contract string `json:"contract"`
}
