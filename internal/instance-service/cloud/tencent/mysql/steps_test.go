package mysql

import (
	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
)

type recordedRequest struct {
	action  string
	payload map[string]any
}

type mockTransport struct {
	requests []recordedRequest
	respond  func(action string, payload map[string]any) string
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(req.Body)
	var payload map[string]any
	_ = json.Unmarshal(body, &payload)
	action := req.Header.Get("X-TC-Action")
	m.requests = append(m.requests, recordedRequest{action: action, payload: payload})
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(m.respond(action, payload))),
	}, nil
}

type fakeInstanceStore struct {
	updated *model.Instance
}

func (s *fakeInstanceStore) Create(context.Context, *model.Instance) error { return nil }

func (s *fakeInstanceStore) Update(_ context.Context, instance *model.Instance) error {
	s.updated = instance
	return nil
}

func (s *fakeInstanceStore) SaveNodes(context.Context, string, []model.InstanceNode) error {
	return nil
}

func newTestStep(mock *mockTransport) *createStep {
	provider := &Provider{
		clientFactory: func(cfg *provision.ResolvedConfig) *tencent.Client {
			client := tencent.NewClient("ak", "sk", cfg.Credential.Region, cdbService, "cdb.tencentcloudapi.com")
			client.HTTP = &http.Client{Transport: mock}
			return client
		},
	}
	return &createStep{provider: provider}
}

func newTestContext() (*provision.Context, *fakeInstanceStore) {
	store := &fakeInstanceStore{}
	cfg := &provision.ResolvedConfig{
		Credential: provision.Credential{
			Provider:  constant.CLOUD_PROVIDER_TENCENT,
			SecretID:  "ak",
			SecretKey: "sk",
			Region:    "ap-guangzhou",
		},
		Network: provision.Network{
			Region:          "ap-guangzhou",
			Zone:            "ap-guangzhou-6",
			VpcID:           "vpc-1",
			SubnetID:        "subnet-1",
			SecurityGroupID: "sg-1",
		},
		Spec: provision.Spec{
			LogicalSpec:   "1C1G",
			MemoryMB:      1000,
			CPU:           1,
			VolumeGB:      25,
			EngineVersion: "8.0",
		},
		Port:     3306,
		Endpoint: "cdb.tencentcloudapi.com",
	}
	return &provision.Context{
		TaskID: "pt-test",
		Request: &model.CreateInstanceRequest{
			InstanceName: "cdb-test",
			ClientToken:  "token",
		},
		Instance: &model.Instance{
			InstanceID:      "inst-test",
			CloudInstanceID: "cdb-test",
			AdminAccount:    "root",
			AdminPassword:   "Dba1!Test123",
		},
		Config: cfg,
		Store:  store,
	}, store
}

type fakeSystemAccounts struct {
	calls []string
}

func (f *fakeSystemAccounts) InitSystemAccounts(_ context.Context, instance *model.Instance) error {
	f.calls = append(f.calls, instance.InstanceID+":db_query", instance.InstanceID+":db_change")
	return nil
}

func TestInitSystemAccountsStep(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(string, map[string]any) string {
		return `{"Response":{"RequestId":"unexpected"}}`
	}}
	step := newTestStep(mock)
	c, _ := newTestContext()
	fake := &fakeSystemAccounts{}
	c.SystemAccounts = fake

	if err := step.InitSystemAccounts(context.Background(), c); err != nil {
		t.Fatalf("InitSystemAccounts: %v", err)
	}
	if len(fake.calls) != 2 || fake.calls[0] != "inst-test:db_query" || fake.calls[1] != "inst-test:db_change" {
		t.Fatalf("unexpected system account calls: %+v", fake.calls)
	}
	if len(mock.requests) != 0 {
		t.Fatalf("system accounts step should not call Tencent API directly: %+v", mock.requests)
	}
}

func TestPrecheckUsesDryRun(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(string, map[string]any) string {
		return `{"Response":{"RequestId":"req-precheck"}}`
	}}
	step := newTestStep(mock)
	c, _ := newTestContext()

	if err := step.Precheck(context.Background(), c); err != nil {
		t.Fatalf("Precheck: %v", err)
	}
	if len(mock.requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(mock.requests))
	}
	req := mock.requests[0]
	if req.action != actionCreateDBInstanceHour {
		t.Fatalf("unexpected action: %s", req.action)
	}
	if req.payload["DryRun"] != true {
		t.Fatalf("DryRun not set: %+v", req.payload)
	}
	if _, ok := req.payload["ClientToken"]; ok {
		t.Fatalf("DryRun should not reuse ClientToken: %+v", req.payload)
	}
	if _, ok := req.payload["SecurityGroup"]; ok {
		t.Fatalf("security group should be bound by InitWhitelist: %+v", req.payload)
	}
}

func TestCreateParsesInstanceID(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(string, map[string]any) string {
		return `{"Response":{"InstanceIds":["cdb-123"],"DealIds":["deal-1"],"RequestId":"req-create"}}`
	}}
	step := newTestStep(mock)
	c, store := newTestContext()

	if err := step.Create(context.Background(), c); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if c.Instance.CloudInstanceID != "cdb-123" {
		t.Fatalf("cloud id not set: %s", c.Instance.CloudInstanceID)
	}
	if c.Remote == nil || c.Remote.CloudInstanceID != "cdb-123" {
		t.Fatalf("remote not set: %+v", c.Remote)
	}
	if store.updated == nil || store.updated.CloudInstanceID != "cdb-123" {
		t.Fatalf("instance not persisted: %+v", store.updated)
	}
}

func TestInitAccountVerifiesRoot(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(string, map[string]any) string {
		return `{"Response":{"TotalCount":1,"Items":[{"User":"root","Host":"%"}],"RequestId":"req-accounts"}}`
	}}
	step := newTestStep(mock)
	c, _ := newTestContext()

	if err := step.InitAccount(context.Background(), c); err != nil {
		t.Fatalf("InitAccount: %v", err)
	}
	if len(mock.requests) != 1 || mock.requests[0].action != actionDescribeAccounts {
		t.Fatalf("unexpected requests: %+v", mock.requests)
	}
	if mock.requests[0].payload["InstanceId"] != "cdb-test" {
		t.Fatalf("unexpected payload: %+v", mock.requests[0].payload)
	}
}

func TestInitWhitelistBindsSecurityGroup(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(string, map[string]any) string {
		return `{"Response":{"RequestId":"req-associate"}}`
	}}
	step := newTestStep(mock)
	c, store := newTestContext()

	if err := step.InitWhitelist(context.Background(), c); err != nil {
		t.Fatalf("InitWhitelist: %v", err)
	}
	if len(mock.requests) != 1 || mock.requests[0].action != actionAssociateSecurityGroups {
		t.Fatalf("unexpected requests: %+v", mock.requests)
	}
	if mock.requests[0].payload["SecurityGroupId"] != "sg-1" {
		t.Fatalf("unexpected payload: %+v", mock.requests[0].payload)
	}
	if c.Instance.SecurityGroupID != "sg-1" {
		t.Fatalf("instance security group not set: %+v", c.Instance)
	}
	if store.updated == nil || store.updated.SecurityGroupID != "sg-1" {
		t.Fatalf("instance not persisted: %+v", store.updated)
	}
}

func TestInitWhitelistSkipsWhenNoSecurityGroup(t *testing.T) {
	t.Parallel()
	mock := &mockTransport{respond: func(string, map[string]any) string {
		return `{"Response":{"RequestId":"unexpected"}}`
	}}
	step := newTestStep(mock)
	c, _ := newTestContext()
	c.Config.Network.SecurityGroupID = ""

	err := step.InitWhitelist(context.Background(), c)
	if skipped, reason := provision.IsSkipStep(err); !skipped || reason == "" {
		t.Fatalf("expected skip, got %v", err)
	}
	if len(mock.requests) != 0 {
		t.Fatalf("should not call API when no security group: %+v", mock.requests)
	}
}

func TestNormalizeCIDR(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{name: "ipv4", raw: "223.73.209.141", want: "223.73.209.141/32"},
		{name: "cidr", raw: "223.73.209.0/24", want: "223.73.209.0/24"},
		{name: "invalid", raw: "not-an-ip", want: ""},
		{name: "empty", raw: "  ", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tencent.NormalizeCIDR(tc.raw); got != tc.want {
				t.Fatalf("tencent.NormalizeCIDR(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}
