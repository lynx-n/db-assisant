package mysql

import (
	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	"context"
	"net/http"
	"testing"

	"DBAssistant/internal/instance-service/provision"
)

func newOperationProvider(mock *mockTransport) *Provider {
	return &Provider{clientFactory: func(cfg *provision.ResolvedConfig) *tencent.Client {
		client := tencent.NewClient("ak", "sk", cfg.Credential.Region, cdbService, "cdb.tencentcloudapi.com")
		client.HTTP = &http.Client{Transport: mock}
		return client
	}}
}

func TestExecuteOperations(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		req     provision.OperationRequest
		action  string
		respond string
		check   func(t *testing.T, payload map[string]any)
	}{
		{
			name: "restart", req: provision.OperationRequest{Type: provision.OperationRestart},
			action: "RestartDBInstances", respond: `{"Response":{"AsyncRequestId":"a1"}}`,
			check: func(t *testing.T, p map[string]any) {
				t.Helper()
				if ids, ok := p["InstanceIds"].([]any); !ok || len(ids) != 1 || ids[0] != "cdb-test" {
					t.Fatalf("unexpected InstanceIds: %+v", p)
				}
			},
		},
		{
			name: "scale", req: provision.OperationRequest{Type: provision.OperationScale, CPU: 4, MemoryMB: 8000, StorageGB: 200},
			action: "UpgradeDBInstance", respond: `{"Response":{"AsyncRequestId":"a2"}}`,
			check: func(t *testing.T, p map[string]any) {
				t.Helper()
				if p["Memory"] != float64(8000) || p["Volume"] != float64(200) || p["Cpu"] != float64(4) {
					t.Fatalf("unexpected scale payload: %+v", p)
				}
			},
		},
		{
			name: "switch", req: provision.OperationRequest{Type: provision.OperationSwitchMasterSlave, DstSlave: "second"},
			action: "SwitchDBInstanceMasterSlave", respond: `{"Response":{"AsyncRequestId":"a3"}}`,
			check: func(t *testing.T, p map[string]any) {
				t.Helper()
				if p["DstSlave"] != "second" {
					t.Fatalf("unexpected switch payload: %+v", p)
				}
			},
		},
		{
			name: "root", req: provision.OperationRequest{Type: provision.OperationResetRootPassword, Password: "Root@12345678"},
			action: "ModifyAccountPassword", respond: `{"Response":{"AsyncRequestId":"a4"}}`,
			check: func(t *testing.T, p map[string]any) {
				t.Helper()
				if p["NewPassword"] != "Root@12345678" {
					t.Fatalf("unexpected root payload: %+v", p)
				}
			},
		},
		{
			name: "stop", req: provision.OperationRequest{Type: provision.OperationStop},
			action: "IsolateDBInstance", respond: `{"Response":{}}`,
		},
		{
			name: "start", req: provision.OperationRequest{Type: provision.OperationStart},
			action: "ReleaseIsolatedDBInstances", respond: `{"Response":{"Items":[{"InstanceId":"cdb-test","Code":0}]}}`,
		},
		{
			name: "backup", req: provision.OperationRequest{Type: provision.OperationBackup, BackupMethod: "physical"},
			action: "CreateBackup", respond: `{"Response":{"BackupId":123}}`,
			check: func(t *testing.T, p map[string]any) {
				t.Helper()
				if p["BackupMethod"] != "physical" {
					t.Fatalf("unexpected backup payload: %+v", p)
				}
			},
		},
		{
			name: "rename", req: provision.OperationRequest{Type: provision.OperationRename, InstanceName: "new-name"},
			action: "ModifyDBInstanceName", respond: `{"Response":{}}`,
		},
		{
			name: "security", req: provision.OperationRequest{Type: provision.OperationSecurityGroups, SecurityGroupIDs: []string{"sg-1"}},
			action: "ModifyDBInstanceSecurityGroups", respond: `{"Response":{}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mock := &mockTransport{respond: func(string, map[string]any) string { return tc.respond }}
			provider := newOperationProvider(mock)
			cfg := &provision.ResolvedConfig{Credential: provision.Credential{Region: "ap-guangzhou"}}
			result, err := provider.ExecuteOperation(context.Background(), cfg, "cdb-test", tc.req)
			if err != nil {
				t.Fatalf("ExecuteOperation: %v", err)
			}
			if len(mock.requests) != 1 || mock.requests[0].action != tc.action {
				t.Fatalf("unexpected action: %+v", mock.requests)
			}
			if tc.check != nil {
				tc.check(t, mock.requests[0].payload)
			}
			if tc.name == "backup" && result.BackupID != 123 {
				t.Fatalf("unexpected backup id: %+v", result)
			}
		})
	}
}

func TestWaitOperationSuccess(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(string, map[string]any) string {
		return `{"Response":{"Status":"SUCCESS","Info":"ok"}}`
	}}
	provider := newOperationProvider(mock)
	if err := provider.WaitOperation(context.Background(), &provision.ResolvedConfig{}, "a1"); err != nil {
		t.Fatalf("WaitOperation: %v", err)
	}
}
