// Copyright (c) 2026 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const (
	testWorkspaceID = "00000000-0000-0000-0000-000000000001"
	testSourceID    = "00000000-0000-0000-0000-000000000002"
	testTableUUID   = "00000000-0000-0000-0000-000000000003"
	testSchemaUUID  = "00000000-0000-0000-0000-000000000004"
	testMetricID    = "00000000-0000-0000-0000-000000000100"
)

// fakeLightup is an in-memory Lightup API with one source that holds the schema
// sales and its table sales.orders. It also has an archive schema with its own
// orders table, to catch lookups that ignore the schema.
type fakeLightup struct {
	t            *testing.T
	url          string
	mu           sync.Mutex
	metrics      map[string]map[string]interface{}
	tableConfig  map[string]interface{} // profiler config of sales.orders
	schemaConfig map[string]interface{} // profiler config of sales
	tableGone    bool                   // sales.orders was removed outside Terraform
	schemaGone   bool                   // sales was removed outside Terraform
	writes       []string               // method and path of every request that changes something
	rejectDelete bool
}

// tableEnabled reports whether profiling is on for sales.orders.
func (f *fakeLightup) tableEnabled() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	enabled, _ := f.tableConfig["enabled"].(bool)
	return enabled
}

// newFakeLightup starts the server. It also hides this machine's Lightup
// credentials, which lightup-go would otherwise prefer over the test settings.
func newFakeLightup(t *testing.T) *fakeLightup {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{"LIGHTUP_CLUSTER_ID", "LIGHTUP_BASE_URL", "LIGHTUP_REFRESH_TOKEN", "LIGHTCTL_CREDENTIAL_PATH"} {
		t.Setenv(name, "")
	}

	fake := &fakeLightup{
		t:            t,
		metrics:      map[string]map[string]interface{}{},
		tableConfig:  map[string]interface{}{"enabled": false},
		schemaConfig: map[string]interface{}{"enabled": false},
	}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	fake.url = server.URL
	return fake
}

func (f *fakeLightup) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if r.Method != http.MethodGet {
		f.writes = append(f.writes, r.Method+" "+r.URL.Path)
	}
	var body map[string]interface{}
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.t.Errorf("%s %s: invalid JSON body: %s", r.Method, r.URL.Path, err)
		}
	}

	workspace := "/api/v1/ws/" + testWorkspaceID
	profile := workspace + "/sources/" + testSourceID + "/profile"
	tables := profile + "/tables"
	table := tables + "/" + testTableUUID
	schemas := profile + "/schemas"
	schema := schemas + "/" + testSchemaUUID

	switch {
	case r.URL.Path == tables:
		list := []interface{}{
			map[string]interface{}{"uuid": "00000000-0000-0000-0000-000000000009", "tableName": "orders", "schemaName": "archive"},
		}
		if !f.tableGone {
			list = append(list, map[string]interface{}{"uuid": testTableUUID, "tableName": "orders", "schemaName": "sales"})
		}
		f.reply(w, map[string]interface{}{"data": list})
	case r.URL.Path == schemas:
		list := []interface{}{
			map[string]interface{}{"uuid": "00000000-0000-0000-0000-000000000008", "name": "archive"},
		}
		if !f.schemaGone {
			list = append(list, map[string]interface{}{"uuid": testSchemaUUID, "name": "sales"})
		}
		f.reply(w, map[string]interface{}{"data": list})
	case f.tableGone && strings.HasPrefix(r.URL.Path, table), f.schemaGone && strings.HasPrefix(r.URL.Path, schema):
		http.Error(w, `{"detail":"not found"}`, http.StatusNotFound)
	case r.URL.Path == table:
		f.reply(w, map[string]interface{}{"uuid": testTableUUID, "tableName": "orders", "schemaName": "sales", "profilerConfig": f.tableConfig})
	case r.URL.Path == table+"/profiler-config":
		f.tableConfig = body
		f.reply(w, body)
	case r.URL.Path == schema:
		f.reply(w, map[string]interface{}{"uuid": testSchemaUUID, "name": "sales", "profilerConfig": f.schemaConfig})
	case r.URL.Path == schema+"/profiler-config":
		f.schemaConfig = body
		f.reply(w, body)
	case r.URL.Path == workspace+"/metrics/" && r.Method == http.MethodGet:
		list := []interface{}{}
		for _, metric := range f.metrics {
			list = append(list, metric)
		}
		f.reply(w, list)
	case r.URL.Path == workspace+"/metrics/" && r.Method == http.MethodPost:
		id := fmt.Sprintf("00000000-0000-0000-0000-%012d", 100+len(f.metrics))
		mapValue(body, "metadata")["uuid"] = id
		// Settings that only exist on the server, which an update must keep.
		mapValue(body, "metadata")["ownedBy"] = "server"
		mapValue(body, "config")["serverSetting"] = "keep me"
		f.metrics[id] = body
		f.reply(w, body)
	case strings.HasPrefix(r.URL.Path, workspace+"/metrics/"):
		f.serveMetric(w, r, strings.TrimPrefix(r.URL.Path, workspace+"/metrics/"), body)
	default:
		f.t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		http.Error(w, "unexpected request", http.StatusBadRequest)
	}
}

func (f *fakeLightup) serveMetric(w http.ResponseWriter, r *http.Request, id string, body map[string]interface{}) {
	if _, ok := f.metrics[id]; !ok {
		http.Error(w, `{"detail":"not found"}`, http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodPut:
		f.metrics[id] = body
	case http.MethodDelete:
		if r.Header.Get("X-Lup-Action-Type") != "" {
			f.t.Error("metric deleted with force, which also removes its monitors")
		}
		if f.rejectDelete {
			http.Error(w, "metric has monitors", http.StatusBadRequest)
			return
		}
		delete(f.metrics, id)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	f.reply(w, f.metrics[id])
}

func (f *fakeLightup) reply(w http.ResponseWriter, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		f.t.Errorf("encode reply: %s", err)
	}
}

// change runs edit with the server locked.
func (f *fakeLightup) change(edit func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	edit()
}
