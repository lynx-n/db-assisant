package mongodb

import (
	"testing"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

func TestNormalizeTopology(t *testing.T) {
	t.Parallel()
	engine := NewEngine()

	replset, err := engine.NormalizeTopology(model.Topology{})
	if err != nil {
		t.Fatalf("default topology: %v", err)
	}
	if replset.Mode != constant.DEPLOYMENT_MODE_REPLSET || replset.Count("replica") != 3 {
		t.Fatalf("unexpected replset topology: %+v", replset)
	}

	shard, err := engine.NormalizeTopology(model.Topology{Mode: constant.DEPLOYMENT_MODE_SHARD})
	if err != nil {
		t.Fatalf("shard topology: %v", err)
	}
	if shard.Count("shard") != 2 || shard.Count("replica") != 3 || shard.Count("mongos") != 3 || shard.Count("config") != 3 {
		t.Fatalf("unexpected shard topology: %+v", shard)
	}

	if _, err := engine.NormalizeTopology(model.Topology{Mode: constant.DEPLOYMENT_MODE_REPLSET,
		Groups: map[string]model.NodeGroup{"replica": {Count: 2}}}); err == nil {
		t.Fatal("two-node replica set must be rejected")
	}
	if _, err := engine.NormalizeTopology(model.Topology{Mode: "BAD"}); err == nil {
		t.Fatal("invalid mode must be rejected")
	}
}
