// Copyright (c) 2026 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Values the table resource uses when Lightup has none.
const (
	defaultTableQueryScope     = "fullTable"
	defaultTableCollectionMode = "triggered"
	timeRangeQueryScope        = "timeRange"
)

// findSchemaUUID returns the UUID of the schema called name, or "" when it is
// not in schemas.
func findSchemaUUID(schemas []map[string]interface{}, name string) string {
	for _, schema := range schemas {
		if firstString(schema, "name", "schemaName") != name {
			continue
		}
		if uuid := firstString(schema, "uuid", "id"); uuid != "" {
			return uuid
		}
	}
	return ""
}

// parseProfileImportID splits an import ID of the form
// workspace_id/source_id/uuid. kind names the object in the error.
func parseProfileImportID(id, kind string) (workspaceID, sourceID, uuid string, err error) {
	parts := strings.Split(id, "/")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("expected workspace_id/source_id/%s_uuid, got: %q", kind, id)
	}
	return parts[0], parts[1], parts[2], nil
}

// knownString returns the value of s, or "" when it is null or unknown.
func knownString(s types.String) string {
	if s.IsNull() || s.IsUnknown() {
		return ""
	}
	return s.ValueString()
}

// nullableString returns value as a Terraform string, null when it is empty.
func nullableString(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

// collectionModeType reads a table's collection mode, which Lightup stores as
// {"type": "..."}; a plain string is accepted too.
func collectionModeType(config map[string]interface{}) string {
	if mode := stringValue(config, "collectionMode"); mode != "" {
		return mode
	}
	return stringValue(mapValue(config, "collectionMode"), "type")
}

// profilerEnabled reads "enabled" from the profilerConfig of a schema or table.
func profilerEnabled(object map[string]interface{}) (bool, bool) {
	enabled, ok := mapValue(object, "profilerConfig")["enabled"].(bool)
	return enabled, ok
}
