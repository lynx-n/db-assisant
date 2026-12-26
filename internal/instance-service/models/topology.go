package model

import (
	"encoding/json"
	"strings"
)

// Topology 是数据库部署拓扑的通用描述。
// 核心层只保存“模式 + 节点组 + 扩展参数”，不解释具体数据库的节点语义。
type Topology struct {
	Mode    string               `json:"mode"`
	Groups  map[string]NodeGroup `json:"groups,omitempty"`
	Options map[string]any       `json:"options,omitempty"`
}

// NodeGroup 是一组同角色节点，例如 replica、shard、mongos、primary。
type NodeGroup struct {
	Count      int            `json:"count"`
	CPU        int            `json:"cpu,omitempty"`
	MemoryMB   int            `json:"memoryMB,omitempty"`
	VolumeGB   int            `json:"volumeGB,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

func (t Topology) Group(name string) NodeGroup {
	if t.Groups == nil {
		return NodeGroup{}
	}
	return t.Groups[name]
}

func (t Topology) Count(name string) int {
	return t.Group(name).Count
}

// UnmarshalJSON 兼容上一版平铺的 nodeCount/shardCount/routerCount/mongosCount。
// 新代码只读写 groups，兼容逻辑只存在于 API 边界。
func (t *Topology) UnmarshalJSON(data []byte) error {
	type topologyAlias Topology
	aux := struct {
		*topologyAlias
		NodeCount   int `json:"nodeCount"`
		ShardCount  int `json:"shardCount"`
		RouterCount int `json:"routerCount"`
		MongosCount int `json:"mongosCount"`
	}{topologyAlias: (*topologyAlias)(t)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(t.Groups) > 0 {
		return nil
	}
	mode := strings.ToUpper(strings.TrimSpace(t.Mode))
	switch mode {
	case "REPLSET":
		t.Groups = map[string]NodeGroup{}
		if aux.NodeCount > 0 {
			t.Groups["replica"] = NodeGroup{Count: aux.NodeCount}
		}
	case "SHARD":
		router := aux.RouterCount
		if router == 0 {
			router = aux.MongosCount
		}
		t.Groups = map[string]NodeGroup{}
		if aux.ShardCount > 0 {
			t.Groups["shard"] = NodeGroup{Count: aux.ShardCount}
		}
		if aux.NodeCount > 0 {
			t.Groups["replica"] = NodeGroup{Count: aux.NodeCount}
		}
		if router > 0 {
			t.Groups["mongos"] = NodeGroup{Count: router}
		}
	}
	return nil
}

// UnmarshalTopology 解析持久化 JSON。
func UnmarshalTopology(raw string) Topology {
	var topology Topology
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &topology)
	}
	return topology
}

// MarshalTopology 序列化持久化 JSON。
func MarshalTopology(topology Topology) string {
	raw, _ := json.Marshal(topology)
	return string(raw)
}
