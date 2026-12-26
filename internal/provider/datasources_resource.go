// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hprasad98/lightup-go"
	"github.com/hprasad98/lightup-go/client"
)

// DatasourcesResourceModel maps datasource resource schema data.
type DatasourcesResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	Type        types.String `tfsdk:"type"`
	Connection  types.Object `tfsdk:"connection_config"`
	UUID        types.String `tfsdk:"uuid"`
	Tags        types.List   `tfsdk:"tags"`
}

// ConnectionModel represents connection configuration.
type ConnectionModel struct {
	Type types.String `tfsdk:"type"`
	// Databricks
	HttpPath     types.String `tfsdk:"http_path"`
	Token        types.String `tfsdk:"token"`
	WorkspaceUrl types.String `tfsdk:"workspace_url"`
	Catalog      types.String `tfsdk:"catalog"`
	// BigQuery
	ProjectId types.String `tfsdk:"project_id"`
	Dataset   types.String `tfsdk:"dataset"`
	// Snowflake
	Account   types.String `tfsdk:"account"`
	Username  types.String `tfsdk:"username"`
	Password  types.String `tfsdk:"password"`
	Warehouse types.String `tfsdk:"warehouse"`
	Database  types.String `tfsdk:"database"`
	Schema    types.String `tfsdk:"schema"`
	// Redshift
	Host types.String `tfsdk:"host"`
	Port types.Int64  `tfsdk:"port"`
	// S3
	Bucket    types.String `tfsdk:"bucket"`
	Region    types.String `tfsdk:"region"`
	AccessKey types.String `tfsdk:"access_key"`
	SecretKey types.String `tfsdk:"secret_key"`
}

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &DatasourcesResource{}

// DatasourcesResource defines the resource implementation.
type DatasourcesResource struct {
	client *lightup.Client
}

func NewDatasourcesResource() resource.Resource {
	return &DatasourcesResource{}
}

func (r *DatasourcesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_datasource"
}

func (r *DatasourcesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"name": schema.StringAttribute{
				Required: true,
			},
			"workspace_id": schema.StringAttribute{
				Required: true,
			},
			"type": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"uuid": schema.StringAttribute{
				Computed: true,
			},
			"tags": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
			},
			"connection_config": schema.SingleNestedAttribute{
				Required: true,
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Required: true,
					},
					// Databricks
					"http_path":     schema.StringAttribute{Optional: true},
					"token":         schema.StringAttribute{Optional: true, Sensitive: true},
					"workspace_url": schema.StringAttribute{Optional: true},
					"catalog":       schema.StringAttribute{Optional: true},
					// BigQuery
					"project_id": schema.StringAttribute{Optional: true},
					"dataset":    schema.StringAttribute{Optional: true},
					// Snowflake
					"account":   schema.StringAttribute{Optional: true},
					"username":  schema.StringAttribute{Optional: true},
					"password":  schema.StringAttribute{Optional: true, Sensitive: true},
					"warehouse": schema.StringAttribute{Optional: true},
					"database":  schema.StringAttribute{Optional: true},
					"schema":    schema.StringAttribute{Optional: true},
					// Redshift/PostgreSQL
					"host": schema.StringAttribute{Optional: true},
					"port": schema.Int64Attribute{Optional: true},
					// S3
					"bucket":     schema.StringAttribute{Optional: true},
					"region":     schema.StringAttribute{Optional: true},
					"access_key": schema.StringAttribute{Optional: true, Sensitive: true},
					"secret_key": schema.StringAttribute{Optional: true, Sensitive: true},
				},
			},
		},
	}
}

func (r *DatasourcesResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*lightup.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *lightup.Client, got: %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *DatasourcesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatasourcesResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Extract connection config
	var connConfig ConnectionModel
	resp.Diagnostics.Append(data.Connection.As(ctx, &connConfig, basetypes.ObjectAsOptions{})...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create source
	source := &client.Source{
		Type: "source",
	}
	source.Metadata.Name = data.Name.ValueString()

	// Handle tags -> convert to metadata.labels map
	if !data.Tags.IsNull() {
		var tags []string
		resp.Diagnostics.Append(data.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		labels := make(map[string]string)
		for _, t := range tags {
			labels[t] = ""
		}
		source.Metadata.Labels = labels
	}

	// Build spec with connection and other runtime settings
	spec := make(map[string]interface{})
	switch connConfig.Type.ValueString() {
	case "databricks":
		spec["connection"] = map[string]interface{}{
			"type":         "databricks",
			"workspaceUrl": connConfig.WorkspaceUrl.ValueString(),
			"httpPath":     connConfig.HttpPath.ValueString(),
			"token":        connConfig.Token.ValueString(),
			"catalog":      connConfig.Catalog.ValueString(),
		}
	// TODO: Implement other connection types
	default:
		resp.Diagnostics.AddError("Unsupported Connection Type", fmt.Sprintf("Connection type %s is not supported. Currently only 'databricks' is implemented", connConfig.Type.ValueString()))
		return
	}

	// Set required runtime flags in spec
	spec["isLive"] = true
	pollingInterval := 300
	spec["pollingInterval"] = pollingInterval

	source.Spec = spec

	created, err := r.client.Source.CreateSource(ctx, data.WorkspaceID.ValueString(), source)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Datasource", fmt.Sprintf("Could not create datasource: %s", err))
		return
	}

	// Update model with created values
	data.ID = types.StringValue(created.Metadata.UUID)
	data.UUID = types.StringValue(created.Metadata.UUID)
	data.Name = types.StringValue(created.Metadata.Name)
	data.Type = types.StringValue(created.Type)

	// Keep the planned tags in state (don't use API response tags to avoid order issues)
	// The tags were already set from the plan, so we keep them as-is

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DatasourcesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatasourcesResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	source, err := r.client.Source.GetSource(ctx, data.WorkspaceID.ValueString(), data.UUID.ValueString())
	if isNotFound(err) {
		// Deleted outside Terraform: drop it so the next plan creates it again.
		tflog.Warn(ctx, "datasource not found, removing it from state", map[string]interface{}{"datasource_id": data.UUID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Datasource", fmt.Sprintf("Could not read datasource %s: %s", data.UUID.ValueString(), err))
		return
	}

	// Update model with current values from API
	data.Name = types.StringValue(source.Metadata.Name)
	data.Type = types.StringValue(source.Type)
	// Keep existing workspace_id and connection_config from state
	// as they represent the configuration used to fetch this resource

	// Keep existing tags from state (don't overwrite with API response to avoid order issues)
	// Tags are managed by Terraform configuration, not API response

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DatasourcesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DatasourcesResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state DatasourcesResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Extract connection config from plan
	var connConfig ConnectionModel
	resp.Diagnostics.Append(plan.Connection.As(ctx, &connConfig, basetypes.ObjectAsOptions{})...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create updated source
	source := &client.Source{
		Type: "source",
	}
	source.Metadata.Name = plan.Name.ValueString()
	source.Metadata.UUID = state.UUID.ValueString()

	// Handle tags -> convert to labels map
	if !plan.Tags.IsNull() {
		var tags []string
		resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		labels := make(map[string]string)
		for _, t := range tags {
			labels[t] = ""
		}
		source.Metadata.Labels = labels
	}

	// Build spec for updated connection and runtime fields
	spec := make(map[string]interface{})
	switch connConfig.Type.ValueString() {
	case "databricks":
		spec["connection"] = map[string]interface{}{
			"type":         "databricks",
			"workspaceUrl": connConfig.WorkspaceUrl.ValueString(),
			"httpPath":     connConfig.HttpPath.ValueString(),
			"token":        connConfig.Token.ValueString(),
			"catalog":      connConfig.Catalog.ValueString(),
		}
	default:
		resp.Diagnostics.AddError("Unsupported Connection Type", fmt.Sprintf("Connection type %s is not supported. Currently only 'databricks' is implemented", connConfig.Type.ValueString()))
		return
	}
	spec["isLive"] = true
	pollingInterval := 300
	spec["pollingInterval"] = pollingInterval
	source.Spec = spec

	// Update the datasource
	updated, err := r.client.Source.UpdateSource(ctx, plan.WorkspaceID.ValueString(), source)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Datasource", fmt.Sprintf("Could not update datasource: %s", err))
		return
	}

	// Update model with all updated values from API response
	plan.ID = types.StringValue(updated.Metadata.UUID)
	plan.UUID = types.StringValue(updated.Metadata.UUID)
	plan.Name = types.StringValue(updated.Metadata.Name)
	plan.Type = types.StringValue(updated.Type)
	// Keep the workspace_id from the plan
	plan.WorkspaceID = types.StringValue(plan.WorkspaceID.ValueString())

	// Keep the planned tags in state (don't use API response tags to avoid order issues)
	// The tags were already set from the plan, so we keep them as-is

	// Update connection_config in state to match what was sent
	// Keep the plan's connection_config as it represents the desired state

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DatasourcesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DatasourcesResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Source.DeleteSource(ctx, data.WorkspaceID.ValueString(), data.UUID.ValueString())
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error Deleting Datasource", fmt.Sprintf("Could not delete datasource %s: %s", data.UUID.ValueString(), err))
		return
	}
}
