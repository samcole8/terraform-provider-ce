package provider

// Flattens ConfigModel from Terraform into Flatconfig for API

import "terraform-provider-ice/internal/client"

func flatten(cfg ConfigModel) client.FlatConfig {
	var out client.FlatConfig

	for _, sys := range cfg.System {
		out.Systems = append(out.Systems, client.FlatSystem{
			Name:     sys.Name.ValueString(),
			Host:     sys.Host.ValueString(),
			Username: sys.Username.ValueString(),
			Password: sys.Password.ValueString(),
		})

		for _, cap := range sys.Capability {
			fc := client.FlatCapability{
				Name:    cap.Name.ValueString(),
				System:  sys.Name.ValueString(),
				Handler: cap.Handler.ValueString(),
				Cmd:     cap.Cmd.ValueString(),
			}
			if !cap.State.IsNull() && !cap.State.IsUnknown() {
				v := cap.State.ValueBool()
				fc.State = &v
			}
			out.Capabilities = append(out.Capabilities, fc)
		}

		for _, req := range sys.Requirement {
			out.Requirements = append(out.Requirements, client.FlatRequirement{
				Name:     req.Name.ValueString(),
				System:   sys.Name.ValueString(),
				Contract: req.Contract.ValueString(),
			})
		}
	}

	return out
}
