package mongodb

import (
	"context"
	"fmt"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
)

type schemas struct {
	engine *Engine
}

func (s *schemas) List(ctx context.Context, instance *model.Instance) ([]model.Schema, error) {
	client, err := s.engine.connect(ctx, instance)
	if err != nil {
		return nil, err
	}
	defer client.Disconnect(context.Background())
	names, err := client.ListDatabaseNames(ctx, map[string]any{})
	if err != nil {
		return nil, err
	}
	result := make([]model.Schema, 0, len(names))
	for _, name := range names {
		if isSystemDatabase(name) {
			continue
		}
		collections, err := client.Database(name).ListCollectionNames(ctx, map[string]any{})
		if err != nil {
			return nil, err
		}
		tables := 0
		for _, collection := range collections {
			if collection != schemaMarkerCollection {
				tables++
			}
		}
		result = append(result, model.Schema{
			InstanceID: instance.InstanceID,
			SchemaName: name,
			Tables:     tables,
		})
	}
	return result, nil
}

func (s *schemas) Exists(ctx context.Context, instance *model.Instance, schemaName string) (bool, error) {
	client, err := s.engine.connect(ctx, instance)
	if err != nil {
		return false, err
	}
	defer client.Disconnect(context.Background())
	names, err := client.ListDatabaseNames(ctx, map[string]any{"name": schemaName})
	if err != nil {
		return false, err
	}
	for _, name := range names {
		if name == schemaName {
			return true, nil
		}
	}
	return false, nil
}

// Create 用内部集合让 MongoDB 真正创建 database。
// MongoDB 没有 CREATE DATABASE DDL，空 database 不会持久化；集合名从业务列表中隐藏。
func (s *schemas) Create(ctx context.Context, instance *model.Instance, schemaName, _, _ string) error {
	client, err := s.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	if err := client.Database(schemaName).CreateCollection(ctx, schemaMarkerCollection); err != nil {
		return fmt.Errorf("创建 MongoDB database 失败: %w", err)
	}
	return nil
}

func (s *schemas) Alter(context.Context, *model.Instance, string, string, string) error {
	return fmt.Errorf("%w: MongoDB 不支持字符集/排序规则修改", engine.ErrCapabilityNotSupport)
}

func (s *schemas) Drop(ctx context.Context, instance *model.Instance, schemaName string) error {
	if isSystemDatabase(schemaName) {
		return fmt.Errorf("禁止删除 MongoDB 系统库 %s", schemaName)
	}
	client, err := s.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	if err := client.Database(schemaName).Drop(ctx); err != nil {
		return fmt.Errorf("删除 MongoDB 数据库失败: %w", err)
	}
	return nil
}

const schemaMarkerCollection = "_dba_schema"

func isSystemDatabase(name string) bool {
	switch name {
	case "admin", "local", "config":
		return true
	default:
		return false
	}
}
