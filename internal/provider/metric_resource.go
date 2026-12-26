// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hprasad98/lightup-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &MetricResource{}
var _ resource.ResourceWithImportState = &MetricResource{}

func NewMetricResource() resource.Resource {
	return &MetricResource{}
}

// MetricResource defines the resource implementation.
type MetricResource struct {
	client *lightup.Client
}

// MetricResourceModel describes the resource data model.
type MetricResourceModel struct {
	ID                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Description            types.String `tfsdk:"description"`
	WorkspaceID            types.String `tfsdk:"workspace_id"`
	Type                   types.String `tfsdk:"type"`
	Active                 types.Bool   `tfsdk:"active"`
	CreatedAt              types.Int64  `tfsdk:"created_at"`
	SourceID               types.String `tfsdk:"source_id"`
	SchemaName             types.String `tfsdk:"schema_name"`
	SchemaUUID             types.String `tfsdk:"schema_uuid"`
	TableName              types.String `tfsdk:"table_name"`
	TableUUID              types.String `tfsdk:"table_uuid"`
	AutoDisableTable       types.Bool   `tfsdk:"auto_disable_table"`
	QuerySQL               types.String `tfsdk:"query_sql"`
	FailingRecordsSQL      types.String `tfsdk:"failing_records_sql"`
	ValueColumnNames       types.List   `tfsdk:"value_column_names"`
	Tags                   types.List   `tfsdk:"tags"`
	InheritTableSettings   types.Bool   `tfsdk:"inherit_table_settings"`
	IsLive                 types.Bool   `tfsdk:"is_live"`
	SynchronizationDelay   types.Int64  `tfsdk:"synchronization_delay"`
	PollingWindow          types.String `tfsdk:"polling_window"`
	PollingTimezone        types.String `tfsdk:"polling_timezone"`
	CollectionModeType     types.String `tfsdk:"collection_mode_type"`
	CrontabExpression      types.String `tfsdk:"crontab_expression"`
	CollectionModeTimezone types.String `tfsdk:"collection_mode_timezone"`
}

func (r *MetricResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_metric"
}

func (r *MetricResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Lightup metric and optionally enables the associated table for profiling.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier for the metric.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the metric.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "Description of the metric.",
			},
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the workspace containing the metric. Changing it creates a new metric.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Type of the metric.",
			},
			"active": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the metric is active.",
			},
			"created_at": schema.Int64Attribute{
				Computed:    true,
				Description: "Timestamp when the metric was created. 0 when Lightup does not report it.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"source_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the datasource (source) containing the table.",
			},
			"schema_name": schema.StringAttribute{
				Required:    true,
				Description: "Schema name of the table. Example: 'your_schema'.",
			},
			"schema_uuid": schema.StringAttribute{
				Optional:    true,
				Description: "UUID of the schema. Can be provided explicitly.",
			},
			"table_name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the table the metric reads. The table is looked up in schema_name and enabled for profiling.",
			},
			"table_uuid": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "UUID of the table the metric reads. Set it to skip the lookup by name. Otherwise it holds the UUID found for table_name, or an empty string when the table was not found.",
			},
			"auto_disable_table": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether to automatically disable the table when this metric is deleted. Only applies if no other metric uses the table. Defaults to false to prevent accidental table disabling when users manage tables outside of Terraform.",
			},
			"query_sql": schema.StringAttribute{
				Optional:    true,
				Description: "Custom SQL query for metric calculation. This SQL defines what data the metric will collect. Example: 'SELECT COUNT(DISTINCT brand) FROM table WHERE condition = true'",
			},
			"failing_records_sql": schema.StringAttribute{
				Optional:    true,
				Description: "Custom SQL query for identifying failing records in data quality checks. Used to count or identify records that fail quality criteria. Example: 'SELECT COUNT(*) FROM table WHERE quality_flag = false'",
			},
			"value_column_names": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "List of column names from the query_sql result to use as value columns for the metric. If not provided, defaults to [\"value\"]. Example: [\"count(DISTINCT brand)\"] when your SQL returns that column name.",
			},
			"tags": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "List of tags to organize and categorize the metric. Example: [\"data_quality\", \"loyalty_checks\"]",
			},
			"inherit_table_settings": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether to inherit table-level settings. Defaults to false for custom metrics.",
			},
			"is_live": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the metric is live and actively collecting data. Defaults to true.",
			},
			"synchronization_delay": schema.Int64Attribute{
				Optional:    true,
				Description: "Synchronization delay in seconds. Controls how often the metric is recalculated. Default: 3600 (1 hour). Example: 86400 for 1 day.",
			},
			"polling_window": schema.StringAttribute{
				Optional:    true,
				Description: "Polling window for metric collection. Values: 'day', 'hour', 'minute', 'complete'. Default: 'day'.",
			},
			"polling_timezone": schema.StringAttribute{
				Optional:    true,
				Description: "Timezone for polling operations. Example: 'Asia/Kolkata', 'UTC'. Default: 'UTC'.",
			},
			"collection_mode_type": schema.StringAttribute{
				Optional:    true,
				Description: "Type of collection mode. Values: 'scheduled' for regular intervals, 'customScheduled' for cron-based scheduling. Default: 'scheduled'.",
			},
			"crontab_expression": schema.StringAttribute{
				Optional:    true,
				Description: "Cron expression for scheduled metric collection. Only used when collection_mode_type is 'customScheduled'. Example: '15 13 * * *' (1:15 PM daily).",
			},
			"collection_mode_timezone": schema.StringAttribute{
				Optional:    true,
				Description: "Timezone for cron expression evaluation. Used with crontab_expression. Example: 'Asia/Kolkata', 'UTC'.",
			},
		},
	}
}

func (r *MetricResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*lightup.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *lightup.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *MetricResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data MetricResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.prepareTable(ctx, &data, &resp.Diagnostics)

	payload, diags := metricPayload(ctx, &data, nil)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.Metric.CreateMetric(ctx, data.WorkspaceID.ValueString(), payload)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create metric, got error: %s", err))
		return
	}

	metricID := stringValue(mapValue(created, "metadata"), "uuid")
	if metricID == "" {
		resp.Diagnostics.AddError(
			"Missing Metric ID",
			"Lightup accepted the metric but returned no metadata.uuid, so Terraform cannot track it. "+
				"Check the workspace for a metric named "+data.Name.ValueString()+" and import or delete it before you apply again.",
		)
		return
	}

	data.ID = types.StringValue(metricID)
	refreshComputed(&data, created)
	tflog.Debug(ctx, "created metric", map[string]interface{}{"metric_id": metricID})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MetricResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MetricResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	metric, err := r.client.Metric.GetMetric(ctx, data.WorkspaceID.ValueString(), data.ID.ValueString())
	if isNotFound(err) {
		// Deleted outside Terraform: drop it so the next plan creates it again.
		tflog.Warn(ctx, "metric not found, removing it from state", map[string]interface{}{"metric_id": data.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read metric, got error: %s", err))
		return
	}

	resp.Diagnostics.Append(refreshMetricModel(ctx, &data, metric)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MetricResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state MetricResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID, metricID := state.WorkspaceID.ValueString(), state.ID.ValueString()

	// An update replaces the whole metric, so start from what the server has.
	existing, err := r.client.Metric.GetMetric(ctx, workspaceID, metricID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read metric before updating it, got error: %s", err))
		return
	}

	sameTable := data.SourceID.Equal(state.SourceID) && data.SchemaName.Equal(state.SchemaName) && data.TableName.Equal(state.TableName)
	if sameTable && data.TableUUID.IsUnknown() && state.TableUUID.ValueString() != "" {
		data.TableUUID = state.TableUUID
	} else if !sameTable || !data.TableUUID.Equal(state.TableUUID) {
		r.prepareTable(ctx, &data, &resp.Diagnostics)
	}

	payload, diags := metricPayload(ctx, &data, existing)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.Metric.UpdateMetric(ctx, workspaceID, metricID, payload, false)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update metric, got error: %s", err))
		return
	}

	data.ID = state.ID
	refreshComputed(&data, updated)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MetricResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data MetricResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Without force, so monitors that depend on the metric are never removed silently.
	err := r.client.Metric.DeleteMetric(ctx, data.WorkspaceID.ValueString(), data.ID.ValueString(), false)
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete metric, got error: %s", err))
		return
	}

	if data.AutoDisableTable.ValueBool() {
		r.disableUnusedTable(ctx, &data, &resp.Diagnostics)
	}
}

// ImportState reads an ID of the form workspace_id/metric_id.
func (r *MetricResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	workspaceID, metricID, ok := strings.Cut(req.ID, "/")
	if !ok || workspaceID == "" || metricID == "" || strings.Contains(metricID, "/") {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("Expected workspace_id/metric_id, got: %q", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), workspaceID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), metricID)...)
}

// prepareTable sets data.TableUUID, looking it up by name when it is not
// configured, and enables the table. Problems are warnings: Lightup accepts a
// metric on a table that the profiler does not know yet.
func (r *MetricResource) prepareTable(ctx context.Context, data *MetricResourceModel, diags *diag.Diagnostics) {
	workspaceID, sourceID := data.WorkspaceID.ValueString(), data.SourceID.ValueString()

	tableUUID := data.TableUUID.ValueString()
	if tableUUID == "" {
		tables, err := r.client.Source.ListTables(ctx, workspaceID, sourceID)
		if err != nil {
			diags.AddWarning("Table Lookup Failed", fmt.Sprintf("Unable to list the tables of source %s: %s", sourceID, err))
		}
		tableUUID = findTableUUID(tables, data.SchemaName.ValueString(), data.TableName.ValueString())
		data.TableUUID = types.StringValue(tableUUID)
		if tableUUID == "" {
			if err == nil {
				diags.AddWarning("Table Not Found", fmt.Sprintf("Table %s.%s is not in source %s, so it was not enabled.",
					data.SchemaName.ValueString(), data.TableName.ValueString(), sourceID))
			}
			return
		}
	}

	if _, err := r.client.Profiler.ActivateTable(ctx, workspaceID, sourceID, tableUUID, true); err != nil {
		diags.AddWarning("Table Not Enabled", fmt.Sprintf("Unable to enable table %s: %s", tableUUID, err))
	}
}

// disableUnusedTable turns profiling off for the table of a deleted metric,
// unless another metric still reads it or that cannot be checked.
func (r *MetricResource) disableUnusedTable(ctx context.Context, data *MetricResourceModel, diags *diag.Diagnostics) {
	tableUUID := data.TableUUID.ValueString()
	if tableUUID == "" {
		return
	}

	workspaceID := data.WorkspaceID.ValueString()
	metrics, err := r.client.Metric.ListMetrics(ctx, workspaceID)
	if err != nil {
		diags.AddWarning("Table Not Disabled", fmt.Sprintf("Unable to check which metrics use table %s: %s", tableUUID, err))
		return
	}
	if count := countMetricsOnTable(metrics, data.ID.ValueString(), data, tableUUID); count > 0 {
		tflog.Info(ctx, "table is still in use, not disabling it", map[string]interface{}{"table_uuid": tableUUID, "metrics": count})
		return
	}
	if _, err := r.client.Profiler.ActivateTable(ctx, workspaceID, data.SourceID.ValueString(), tableUUID, false); err != nil {
		diags.AddWarning("Table Not Disabled", fmt.Sprintf("Unable to disable table %s: %s", tableUUID, err))
	}
}
