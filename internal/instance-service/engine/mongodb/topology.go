package mongodb

import (
	"fmt"
	"strings"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

const defaultNodes = 3

var _ = model.Topology{}

func (e *Engine) NormalizeTopology(topology model.Topology) (model.Topology, error) {
	mode := strings.ToUpper(strings.TrimSpace(topology.Mode))
	if mode == "" {
		mode = constant.DEPLOYMENT_MODE_REPLSET
	}
	if mode != constant.DEPLOYMENT_MODE_REPLSET && mode != constant.DEPLOYMENT_MODE_SHARD {
		return model.Topology{}, fmt.Errorf("不支持的 MongoDB 部署形态: %s", mode)
	}
	if topology.Groups == nil {
		topology.Groups = map[string]model.NodeGroup{}
	}
	topology.Mode = mode
	if mode == constant.DEPLOYMENT_MODE_REPLSET {
		replica := topology.Group("replica")
		if replica.Count <= 0 {
			replica.Count = defaultNodes
		}
		if replica.Count < 3 {
			return model.Topology{}, fmt.Errorf("MongoDB 副本集至少需要 3 个节点")
		}
		topology.Groups = map[string]model.NodeGroup{"replica": replica}
		return topology, nil
	}
	replica := topology.Group("replica")
	if replica.Count <= 0 {
		replica.Count = defaultNodes
	}
	if replica.Count < 3 {
		return model.Topology{}, fmt.Errorf("MongoDB 每分片副本集至少需要 3 个节点")
	}
	shard := topology.Group("shard")
	if shard.Count <= 0 {
		shard.Count = 2
	}
	mongos := topology.Group("mongos")
	if mongos.Count <= 0 {
		mongos.Count = 3
	}
	if mongos.Count < 3 {
		return model.Topology{}, fmt.Errorf("MongoDB Mongos 至少需要 3 个")
	}
	config := topology.Group("config")
	if config.Count <= 0 {
		config.Count = 3
	}
	topology.Groups["shard"] = shard
	topology.Groups["replica"] = replica
	topology.Groups["mongos"] = mongos
	topology.Groups["config"] = config
	return topology, nil
}
