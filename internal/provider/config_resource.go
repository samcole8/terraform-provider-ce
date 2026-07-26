package provider

import (
	"context"

	"terraform-provider-ice/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var _ resource.Resource = &ConfigResource{}

type ConfigResource struct {
	client *client.Client
}

func NewConfigResource() resource.Resource {
	return &ConfigResource{}
}

func (r *ConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config"
}

func (r *ConfigResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, _ := req.ProviderData.(*client.Client)
	r.client = c
}

func (r *ConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"system": schema.ListNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name":     schema.StringAttribute{Required: true},
						"host":     schema.StringAttribute{Optional: true},
						"username": schema.StringAttribute{Optional: true},
						"password": schema.StringAttribute{Optional: true, Sensitive: true},
					},
					Blocks: map[string]schema.Block{
						"capability": schema.ListNestedBlock{
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"name":    schema.StringAttribute{Required: true},
									"handler": schema.StringAttribute{Optional: true},
									"cmd":     schema.StringAttribute{Optional: true},
									"state":   schema.BoolAttribute{Optional: true},
								},
							},
						},
						"requirement": schema.ListNestedBlock{
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"name":     schema.StringAttribute{Required: true},
									"contract": schema.StringAttribute{Optional: true},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *ConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	flat := flatten(plan)

	engineResp, err := r.client.SubmitConfig(ctx, flat)
	if err != nil {
		resp.Diagnostics.AddError("Engine rejected config", err.Error())
		return
	}
	for _, w := range engineResp.Warnings {
		resp.Diagnostics.AddWarning("Engine warning", w)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Doesn't matter for PoC
}

func (r *ConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	flat := flatten(plan)

	engineResp, err := r.client.SubmitConfig(ctx, flat)
	if err != nil {
		resp.Diagnostics.AddError("Engine rejected config", err.Error())
		return
	}
	for _, w := range engineResp.Warnings {
		resp.Diagnostics.AddWarning("Engine warning", w)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Doesn't matter for the PoC
}
