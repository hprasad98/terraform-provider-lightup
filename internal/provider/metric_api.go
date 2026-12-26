// Copyright (c) 2026 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Values used when an optional metric attribute is not set.
const (
	defaultMetricQuerySQL             = "SELECT 1 as value, NOW() as ts"
	defaultMetricSynchronizationDelay = int64(3600)
	defaultMetricPollingWindow        = "day"
	defaultMetricTimezone             = "UTC"
	defaultMetricCollectionMode       = "scheduled"
	defaultMetricValueColumn          = "value"
	customScheduledCollectionMode     = "customScheduled"
)

// isNotFound reports whether err is a 404 from the Lightup API. lightup-go
// returns HTTP errors as text, without a typed error to match on.
func isNotFound(err error) bool {
	return err != nil && strings.Contains(err.Error(), "request failed with status 404:")
}

// metricPayload builds the request body for data. When existing is not nil, it
// is the metric as the server returned it: fields the provider does not manage
// are kept, because an update replaces the whole metric.
func metricPayload(ctx context.Context, data *MetricResourceModel, existing map[string]interface{}) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics

	payload := map[string]interface{}{
		"type": "metric",
		"mode": "published",
	}
	metadata := map[string]interface{}{
		"hasDraft":     false,
		"workspaceId":  data.WorkspaceID.ValueString(),
		"creationType": "custom",
	}
	config := map[string]interface{}{
		"configType":          "fullTableMetricConfig",
		"dimension":           "custom",
		"isStreaming":         false,
		"onKafka":             false,
		"alignPollingTs":      true,
		"pollingDelay":        0,
		"missingValueFilling": "null",
		"relatedMetrics":      []interface{}{},
		"sliceByColumns":      []interface{}{},
	}
	table := map[string]interface{}{"type": "customSql"}

	if existing != nil {
		payload = copyMap(existing)
		metadata = copyMap(mapValue(existing, "metadata"))
		config = copyMap(mapValue(existing, "config"))
		table = copyMap(mapValue(config, "table"))
	}

	metadata["name"] = data.Name.ValueString()
	setOrDelete(metadata, "description", data.Description.ValueString(), existing != nil)

	tags := stringList(ctx, data.Tags, &diags)
	if len(tags) > 0 || existing != nil {
		metadata["tags"] = tags
	}

	table["sql"] = stringOr(data.QuerySQL, defaultMetricQuerySQL)
	table["schemaName"] = data.SchemaName.ValueString()
	table["tableName"] = data.TableName.ValueString()
	setOrDelete(table, "tableUuid", data.TableUUID.ValueString(), false)
	if schemaUUID := data.SchemaUUID.ValueString(); schemaUUID != "" {
		table["schemaUuid"] = schemaUUID
	} else if existing != nil && stringValue(mapValue(mapValue(existing, "config"), "table"), "schemaName") != data.SchemaName.ValueString() {
		// The stored UUID belongs to the previous schema.
		delete(table, "schemaUuid")
	}

	mode := stringOr(data.CollectionModeType, defaultMetricCollectionMode)
	collectionMode := map[string]interface{}{}
	if current := mapValue(config, "collectionMode"); stringValue(current, "type") == mode {
		collectionMode = copyMap(current)
	}
	collectionMode["type"] = mode
	if mode == customScheduledCollectionMode {
		setOrDelete(collectionMode, "crontabExpression", data.CrontabExpression.ValueString(), false)
		collectionMode["timezone"] = stringOr(data.CollectionModeTimezone, defaultMetricTimezone)
	}

	columnNames := stringList(ctx, data.ValueColumnNames, &diags)
	if len(columnNames) == 0 {
		columnNames = []string{defaultMetricValueColumn}
	}
	// Keep the stored columns when the names match, with any extra settings.
	if !slices.Equal(columnNames, valueColumnNames(config)) {
		valueColumns := make([]interface{}, 0, len(columnNames))
		for _, name := range columnNames {
			valueColumns = append(valueColumns, map[string]interface{}{"columnName": name, "type": "column"})
		}
		config["valueColumns"] = valueColumns
	}

	synchronizationDelay := defaultMetricSynchronizationDelay
	if !data.SynchronizationDelay.IsNull() && !data.SynchronizationDelay.IsUnknown() {
		synchronizationDelay = data.SynchronizationDelay.ValueInt64()
	}

	config["isLive"] = data.IsLive.ValueBool()
	config["inheritTableSettings"] = data.InheritTableSettings.ValueBool()
	config["synchronizationDelay"] = synchronizationDelay
	config["pollingWindow"] = stringOr(data.PollingWindow, defaultMetricPollingWindow)
	config["pollingTimezone"] = stringOr(data.PollingTimezone, defaultMetricTimezone)
	config["sources"] = []string{data.SourceID.ValueString()}
	config["collectionMode"] = collectionMode
	config["table"] = table
	setOrDelete(config, "failingRecordsSql", data.FailingRecordsSQL.ValueString(), false)

	payload["metadata"] = metadata
	payload["config"] = config
	return payload, diags
}

// refreshMetricModel copies the server's view of a metric into data. A key the
// server leaves out keeps its current value. An optional attribute that is not
// set stays unset while the server holds the default for it.
func refreshMetricModel(ctx context.Context, data *MetricResourceModel, metric map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	metadata := mapValue(metric, "metadata")
	config := mapValue(metric, "config")
	table := mapValue(config, "table")
	collectionMode := mapValue(config, "collectionMode")

	if name := stringValue(metadata, "name"); name != "" {
		data.Name = types.StringValue(name)
	}
	if _, ok := metadata["description"]; ok || data.Description.IsNull() {
		data.Description = types.StringValue(stringValue(metadata, "description"))
	}
	if data.Type.IsNull() {
		data.Type = types.StringValue(stringValue(metric, "type"))
	}
	if data.AutoDisableTable.IsNull() {
		data.AutoDisableTable = types.BoolValue(false)
	}

	if sources, ok := config["sources"].([]interface{}); ok && len(sources) == 1 {
		if source, ok := sources[0].(string); ok {
			data.SourceID = types.StringValue(source)
		}
	}
	refreshString(&data.SchemaName, table, "schemaName", "")
	refreshString(&data.TableName, table, "tableName", "")
	refreshString(&data.QuerySQL, table, "sql", defaultMetricQuerySQL)
	if uuid := stringValue(table, "tableUuid"); uuid != "" {
		data.TableUUID = types.StringValue(uuid)
	} else if data.TableUUID.IsNull() {
		data.TableUUID = types.StringValue("")
	}
	// The server can fill in the schema UUID, so only track it when it is set.
	if !data.SchemaUUID.IsNull() {
		refreshString(&data.SchemaUUID, table, "schemaUuid", "")
	}

	refreshBool(&data.IsLive, config, "isLive", true)
	refreshBool(&data.InheritTableSettings, config, "inheritTableSettings", false)
	if delay, ok := config["synchronizationDelay"].(float64); ok {
		if !data.SynchronizationDelay.IsNull() || int64(delay) != defaultMetricSynchronizationDelay {
			data.SynchronizationDelay = types.Int64Value(int64(delay))
		}
	}
	refreshString(&data.PollingWindow, config, "pollingWindow", defaultMetricPollingWindow)
	refreshString(&data.PollingTimezone, config, "pollingTimezone", defaultMetricTimezone)
	refreshString(&data.FailingRecordsSQL, config, "failingRecordsSql", "")
	refreshString(&data.CollectionModeType, collectionMode, "type", defaultMetricCollectionMode)
	if stringValue(collectionMode, "type") == customScheduledCollectionMode {
		refreshString(&data.CrontabExpression, collectionMode, "crontabExpression", "")
		refreshString(&data.CollectionModeTimezone, collectionMode, "timezone", defaultMetricTimezone)
	}

	if names := valueColumnNames(config); len(names) > 0 {
		isDefault := slices.Equal(names, []string{defaultMetricValueColumn})
		if !isDefault || len(data.ValueColumnNames.Elements()) > 0 {
			refreshList(ctx, &data.ValueColumnNames, names, &diags)
		}
	}
	if raw, ok := metadata["tags"].([]interface{}); ok {
		tags := toStrings(raw)
		// Tags have no order, so keep the configured one when the sets match.
		if !sameElements(tags, stringList(ctx, data.Tags, &diags)) {
			refreshList(ctx, &data.Tags, tags, &diags)
		}
	}

	refreshComputed(data, metric)
	return diags
}

// refreshComputed sets the read-only attributes from the server's metric.
func refreshComputed(data *MetricResourceModel, metric map[string]interface{}) {
	active := data.IsLive.ValueBool()
	if value, ok := metric["active"].(bool); ok {
		active = value
	}
	data.Active = types.BoolValue(active)

	createdAt := data.CreatedAt.ValueInt64()
	metadata := mapValue(metric, "metadata")
	for _, value := range []interface{}{metadata["createdAt"], metadata["created_at"], metric["created_at"]} {
		if number, ok := value.(float64); ok {
			createdAt = int64(number)
			break
		}
	}
	data.CreatedAt = types.Int64Value(createdAt)
}

// countMetricsOnTable returns how many metrics, apart from excludeID, read the
// given table. lightup-go's CountMetricsUsingTable does not look at tableUuid or
// tableName, which is how this provider stores the table.
func countMetricsOnTable(metrics []map[string]interface{}, excludeID string, data *MetricResourceModel, tableUUID string) int {
	count := 0
	for _, metric := range metrics {
		if stringValue(mapValue(metric, "metadata"), "uuid") == excludeID {
			continue
		}
		config := mapValue(metric, "config")
		sources, _ := config["sources"].([]interface{})
		if !slices.Contains(toStrings(sources), data.SourceID.ValueString()) {
			continue
		}
		table := mapValue(config, "table")
		sameUUID := tableUUID != "" && slices.Contains([]string{
			stringValue(table, "tableUuid"), stringValue(table, "id"), stringValue(table, "table"),
		}, tableUUID)
		sameName := stringValue(table, "tableName") == data.TableName.ValueString() &&
			stringValue(table, "schemaName") == data.SchemaName.ValueString()
		if sameUUID || sameName {
			count++
		}
	}
	return count
}

// findTableUUID returns the UUID of schemaName.tableName, or "" when it is not
// in tables. Lightup has been seen to use both key styles handled here.
func findTableUUID(tables []map[string]interface{}, schemaName, tableName string) string {
	for _, table := range tables {
		if firstString(table, "tableName", "name") != tableName {
			continue
		}
		if schema := firstString(table, "schemaName", "schema_name"); schema != "" && schema != schemaName {
			continue
		}
		if uuid := firstString(table, "uuid", "id"); uuid != "" {
			return uuid
		}
	}
	return ""
}

func mapValue(m map[string]interface{}, key string) map[string]interface{} {
	value, _ := m[key].(map[string]interface{})
	return value
}

func stringValue(m map[string]interface{}, key string) string {
	value, _ := m[key].(string)
	return value
}

func firstString(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if value := stringValue(m, key); value != "" {
			return value
		}
	}
	return ""
}

func copyMap(m map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{}, len(m))
	for key, value := range m {
		result[key] = value
	}
	return result
}

// setOrDelete sets key to value. An empty value removes the key, or is stored
// as "" when keepEmpty is true.
func setOrDelete(m map[string]interface{}, key, value string, keepEmpty bool) {
	if value == "" && !keepEmpty {
		delete(m, key)
		return
	}
	m[key] = value
}

func stringOr(value types.String, fallback string) string {
	if value.IsNull() || value.IsUnknown() {
		return fallback
	}
	return value.ValueString()
}

func stringList(ctx context.Context, list types.List, diags *diag.Diagnostics) []string {
	result := []string{}
	if !list.IsNull() && !list.IsUnknown() {
		diags.Append(list.ElementsAs(ctx, &result, false)...)
	}
	return result
}

func toStrings(values []interface{}) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			result = append(result, text)
		}
	}
	return result
}

func valueColumnNames(config map[string]interface{}) []string {
	columns, _ := config["valueColumns"].([]interface{})
	names := make([]string, 0, len(columns))
	for _, column := range columns {
		if fields, ok := column.(map[string]interface{}); ok {
			names = append(names, stringValue(fields, "columnName"))
		}
	}
	return names
}

func sameElements(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

func refreshString(target *types.String, m map[string]interface{}, key, defaultValue string) {
	value, ok := m[key].(string)
	if !ok || (target.IsNull() && value == defaultValue) {
		return
	}
	*target = types.StringValue(value)
}

func refreshBool(target *types.Bool, m map[string]interface{}, key string, defaultValue bool) {
	if value, ok := m[key].(bool); ok {
		*target = types.BoolValue(value)
	} else if target.IsNull() {
		*target = types.BoolValue(defaultValue)
	}
}

func refreshList(ctx context.Context, target *types.List, values []string, diags *diag.Diagnostics) {
	list, listDiags := types.ListValueFrom(ctx, types.StringType, values)
	diags.Append(listDiags...)
	if !listDiags.HasError() {
		*target = list
	}
}
