package model

import (
	"encoding/json"
	"testing"
)

func TestTopologyGroupsRoundTrip(t *testing.T) {
	t.Parallel()
	topology := Topology{
		Mode: "SHARD",
		Groups: map[string]NodeGroup{
			"shard":   {Count: 2},
			"replica": {Count: 3},
			"mongos":  {Count: 3},
		},
		Options: map[string]any{"machineCode": "GE.LD.T2"},
	}
	raw, err := json.Marshal(topology)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Topology
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Mode != "SHARD" || decoded.Count("shard") != 2 || decoded.Count("mongos") != 3 {
		t.Fatalf("unexpected topology: %+v", decoded)
	}
}

func TestTopologyLegacyFields(t *testing.T) {
	t.Parallel()
	var topology Topology
	raw := []byte(`{"mode":"SHARD","nodeCount":3,"shardCount":2,"routerCount":3}`)
	if err := json.Unmarshal(raw, &topology); err != nil {
		t.Fatal(err)
	}
	if topology.Count("replica") != 3 || topology.Count("shard") != 2 || topology.Count("mongos") != 3 {
		t.Fatalf("legacy topology not converted: %+v", topology)
	}
}
