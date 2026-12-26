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

var _ resource.Resource = &TableResource{}
var _ resource.ResourceWithImportState = &TableResource{}
var _ resource.ResourceWithValidateConfig = &TableResource{}

func NewTableResource() resource.Resource {
	return &TableResource{}
}

type TableResource struct {
	client *lightup.Client
}

type TableResourceModel struct {
	ID              types.String `tfsdk:"id"`
	WorkspaceID     types.String `tfsdk:"workspace_id"`
	SourceID        types.String `tfsdk:"source_id"`
	SchemaName      types.String `tfsdk:"schema_name"`
	TableName       types.String `tfsdk:"table_name"`
	TableUUID       types.String `tfsdk:"table_uuid"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	QueryScope      types.String `tfsdk:"query_scope"`
	CollectionMode  types.String `tfsdk:"collection_mode"`
	TimestampColumn types.String `tfsdk:"timestamp_column"`
}

func (r *TableResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_table"
}

func (r *TableResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	resp.Schema = schema.Schema{
		Description: "Turns profiling on or off for a Lightup table and sets how it is profiled. Destroying the resource turns profiling off.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Table identifier.",
				PlanModifiers: keep,
			},
			"workspace_id": schema.StringAttribute{
				Required:      true,
				Description:   "Workspace ID. Changing it replaces the resource.",
				PlanModifiers: replace,
			},
			"source_id": schema.StringAttribute{
				Required:      true,
				Description:   "Source ID. Changing it replaces the resource.",
				PlanModifiers: replace,
			},
			"schema_name": schema.StringAttribute{
				Required:      true,
				Description:   "Schema name. Changing it replaces the resource.",
				PlanModifiers: replace,
			},
			"table_name": schema.StringAttribute{
				Required:      true,
				Description:   "Table name. Changing it replaces the resource.",
				PlanModifiers: replace,
			},
			"table_uuid": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Table UUID. Looked up by schema_name and table_name when not set.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
			"enabled": schema.BoolAttribute{
				Required:    true,
				Description: "Whether the table is enabled.",
			},
			"query_scope": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Query scope for profiling: fullTable or timeRange. When not set, the value in Lightup is kept, or fullTable if there is none.",
				PlanModifiers: keep,
			},
			"collection_mode": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Collection mode: scheduled or triggered. When not set, the value in Lightup is kept, or triggered if there is none.",
				PlanModifiers: keep,
			},
			"timestamp_column": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Timestamp column name. Required when query_scope is timeRange; cleared for fullTable when not set.",
			},
		},
	}
}

func (r *TableResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// ValidateConfig catches a timeRange scope without a timestamp column before
// Lightup rejects it.
func (r *TableResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data TableResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if knownString(data.QueryScope) == timeRangeQueryScope && data.TimestampColumn.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("timestamp_column"), "Missing Timestamp Column",
			"timestamp_column is required when query_scope is timeRange.")
	}
}

func (r *TableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data TableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The configured UUID, not the planned one: on replacement the plan can
	// still hold the UUID of the table being replaced.
	var configured types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("table_uuid"), &configured)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tableID := knownString(configured)
	if tableID == "" {
		tableID = r.lookupTableUUID(ctx, &data, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	config, err := r.activateTableWithConfig(ctx, &data, tableID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to enable/disable table, got error: %s", err))
		return
	}

	applyTableConfig(&data, config)
	data.ID = types.StringValue(tableResourceID(&data))
	data.TableUUID = types.StringValue(tableID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *TableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data TableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	table, err := r.client.Source.GetTable(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.TableUUID.ValueString())
	if isNotFound(err) {
		// Removed outside Terraform: drop it so the next plan creates it again.
		tflog.Warn(ctx, "table not found, removing it from state", map[string]interface{}{"table_uuid": data.TableUUID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read table, got error: %s", err))
		return
	}

	if config := mapValue(table, "profilerConfig"); config != nil {
		applyTableConfig(&data, config)
	}
	if name := firstString(table, "tableName", "name"); name != "" {
		data.TableName = types.StringValue(name)
	}
	if schemaName := firstString(table, "schemaName", "schema_name"); schemaName != "" {
		data.SchemaName = types.StringValue(schemaName)
	}
	if data.ID.IsNull() {
		data.ID = types.StringValue(tableResourceID(&data))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update changes the profiler settings: a change of table replaces the resource.
func (r *TableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data TableResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tableID := knownString(data.TableUUID)
	if tableID == "" {
		tableID = r.lookupTableUUID(ctx, &data, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	config, err := r.activateTableWithConfig(ctx, &data, tableID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to enable/disable table, got error: %s", err))
		return
	}

	applyTableConfig(&data, config)
	data.TableUUID = types.StringValue(tableID)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *TableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data TableResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Source.ActivateTable(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.TableUUID.ValueString(), false)
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to disable table on delete, got error: %s", err))
	}
}

// ImportState reads an ID of the form workspace_id/source_id/table_uuid.
func (r *TableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	workspaceID, sourceID, tableID, err := parseProfileImportID(req.ID, "table")
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), workspaceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_id"), sourceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("table_uuid"), tableID)...)
}

// lookupTableUUID finds the table by schema and table name. It adds an error
// when the table is not there.
func (r *TableResource) lookupTableUUID(ctx context.Context, data *TableResourceModel, diags *diag.Diagnostics) string {
	tables, err := r.client.Source.ListTables(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString())
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to list tables, got error: %s", err))
		return ""
	}
	tableID := findTableUUID(tables, data.SchemaName.ValueString(), data.TableName.ValueString())
	if tableID == "" {
		diags.AddError("Table Not Found", fmt.Sprintf("Table %s.%s not found in source %s (checked %d tables)",
			data.SchemaName.ValueString(), data.TableName.ValueString(), data.SourceID.ValueString(), len(tables)))
	}
	return tableID
}

// activateTableWithConfig sends the table's profiler config with the settings
// in data and returns the config it sent. Settings data leaves unset keep their
// value in Lightup, or get a default when Lightup has none.
func (r *TableResource) activateTableWithConfig(ctx context.Context, data *TableResourceModel, tableID string) (map[string]interface{}, error) {
	table, err := r.client.Source.GetTable(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString(), tableID)
	if err != nil {
		return nil, fmt.Errorf("failed to get table: %w", err)
	}

	config, ok := table["profilerConfig"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("profiler config not found in table")
	}

	config["enabled"] = data.Enabled.ValueBool()

	if scope := knownString(data.QueryScope); scope != "" {
		config["queryScope"] = scope
	} else if stringValue(config, "queryScope") == "" {
		config["queryScope"] = defaultTableQueryScope
	}

	if column := knownString(data.TimestampColumn); column != "" {
		config["timestampColumn"] = column
	} else if config["queryScope"] == defaultTableQueryScope {
		config["timestampColumn"] = nil
	}

	if mode := knownString(data.CollectionMode); mode != "" {
		config["collectionMode"] = map[string]interface{}{"type": mode}
	} else if collectionModeType(config) == "" {
		config["collectionMode"] = map[string]interface{}{"type": defaultTableCollectionMode}
	}

	// Lightup requires these; keep what is there.
	for _, key := range []string{"timezone", "partitionTimezone", "pollingTimezone"} {
		if _, ok := config[key]; !ok {
			config[key] = "UTC"
		}
	}

	if _, err := r.client.Source.UpdateTableProfilerConfig(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString(), tableID, config); err != nil {
		return nil, fmt.Errorf("failed to activate table: %w", err)
	}
	return config, nil
}

// applyTableConfig copies a table's profiler config into data.
func applyTableConfig(data *TableResourceModel, config map[string]interface{}) {
	if enabled, ok := config["enabled"].(bool); ok {
		data.Enabled = types.BoolValue(enabled)
	}
	data.QueryScope = nullableString(stringValue(config, "queryScope"))
	data.CollectionMode = nullableString(collectionModeType(config))
	data.TimestampColumn = nullableString(stringValue(config, "timestampColumn"))
}

func tableResourceID(data *TableResourceModel) string {
	return fmt.Sprintf("%s-%s-%s-%s", data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.SchemaName.ValueString(), data.TableName.ValueString())
}
