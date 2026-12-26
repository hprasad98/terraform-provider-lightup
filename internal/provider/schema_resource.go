// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hprasad98/lightup-go"
)

var _ resource.Resource = &SchemaResource{}
var _ resource.ResourceWithImportState = &SchemaResource{}

func NewSchemaResource() resource.Resource {
	return &SchemaResource{}
}

type SchemaResource struct {
	client *lightup.Client
}

type SchemaResourceModel struct {
	ID          types.String `tfsdk:"id"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	SourceID    types.String `tfsdk:"source_id"`
	SchemaName  types.String `tfsdk:"schema_name"`
	SchemaUUID  types.String `tfsdk:"schema_uuid"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func (r *SchemaResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_schema"
}

func (r *SchemaResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Turns profiling on or off for a Lightup schema. Destroying the resource turns profiling off.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Schema identifier.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.StringAttribute{
				Required:      true,
				Description:   "Workspace ID. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"source_id": schema.StringAttribute{
				Required:      true,
				Description:   "Source ID. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"schema_name": schema.StringAttribute{
				Required:      true,
				Description:   "Schema name. Changing it replaces the resource.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"schema_uuid": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Schema UUID. Looked up by schema_name when not set.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"enabled": schema.BoolAttribute{
				Required:    true,
				Description: "Whether the schema is enabled.",
			},
		},
	}
}

func (r *SchemaResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *SchemaResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SchemaResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The configured UUID, not the planned one: on replacement the plan can
	// still hold the UUID of the schema being replaced.
	var configured types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("schema_uuid"), &configured)...)
	if resp.Diagnostics.HasError() {
		return
	}

	schemaID := knownString(configured)
	if schemaID == "" {
		schemaID = r.lookupSchemaUUID(ctx, &data, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !r.activate(ctx, &data, schemaID, &resp.Diagnostics) {
		return
	}

	data.ID = types.StringValue(schemaResourceID(&data))
	data.SchemaUUID = types.StringValue(schemaID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SchemaResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SchemaResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.client.Source.GetSchema(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.SchemaUUID.ValueString())
	if isNotFound(err) {
		// Removed outside Terraform: drop it so the next plan creates it again.
		tflog.Warn(ctx, "schema not found, removing it from state", map[string]interface{}{"schema_uuid": data.SchemaUUID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read schema, got error: %s", err))
		return
	}

	if enabled, ok := profilerEnabled(found); ok {
		data.Enabled = types.BoolValue(enabled)
	}
	if name := firstString(found, "name", "schemaName"); name != "" {
		data.SchemaName = types.StringValue(name)
	}
	if data.ID.IsNull() {
		data.ID = types.StringValue(schemaResourceID(&data))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update only changes enabled: every other change replaces the resource.
func (r *SchemaResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data SchemaResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	schemaID := knownString(data.SchemaUUID)
	if schemaID == "" {
		schemaID = r.lookupSchemaUUID(ctx, &data, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if !r.activate(ctx, &data, schemaID, &resp.Diagnostics) {
		return
	}

	data.SchemaUUID = types.StringValue(schemaID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SchemaResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data SchemaResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Source.ActivateSchema(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.SchemaUUID.ValueString(), false)
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to disable schema on delete, got error: %s", err))
	}
}

// ImportState reads an ID of the form workspace_id/source_id/schema_uuid.
func (r *SchemaResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	workspaceID, sourceID, schemaID, err := parseProfileImportID(req.ID, "schema")
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), workspaceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_id"), sourceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("schema_uuid"), schemaID)...)
}

// lookupSchemaUUID finds the schema by name. It adds an error when the schema is
// not there.
func (r *SchemaResource) lookupSchemaUUID(ctx context.Context, data *SchemaResourceModel, diags *diag.Diagnostics) string {
	schemas, err := r.client.Source.ListSchemas(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString())
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to list schemas, got error: %s", err))
		return ""
	}
	schemaID := findSchemaUUID(schemas, data.SchemaName.ValueString())
	if schemaID == "" {
		diags.AddError("Schema Not Found", fmt.Sprintf("Schema %q not found in source %s", data.SchemaName.ValueString(), data.SourceID.ValueString()))
	}
	return schemaID
}

func (r *SchemaResource) activate(ctx context.Context, data *SchemaResourceModel, schemaID string, diags *diag.Diagnostics) bool {
	_, err := r.client.Source.ActivateSchema(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString(), schemaID, data.Enabled.ValueBool())
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to enable/disable schema, got error: %s", err))
		return false
	}
	return true
}

func schemaResourceID(data *SchemaResourceModel) string {
	return fmt.Sprintf("%s-%s-%s", data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.SchemaName.ValueString())
}
