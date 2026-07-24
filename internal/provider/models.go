package provider

import "github.com/hashicorp/terraform-plugin-framework/types"

// Terraform facing schemas

type ConfigModel struct {
	System []SystemModel `tfsdk:"system"`
}

type SystemModel struct {
	Name        types.String       `tfsdk:"name"`
	Host        types.String       `tfsdk:"host"`
	Username    types.String       `tfsdk:"username"`
	Password    types.String       `tfsdk:"password"`
	Capability  []CapabilityModel  `tfsdk:"capability"`
	Requirement []RequirementModel `tfsdk:"requirement"`
}

type CapabilityModel struct {
	Name    types.String `tfsdk:"name"`
	Handler types.String `tfsdk:"handler"`
	Cmd     types.String `tfsdk:"cmd"`
	State   types.Bool   `tfsdk:"state"`
}

type RequirementModel struct {
	Name     types.String `tfsdk:"name"`
	Contract types.String `tfsdk:"contract"`
}
