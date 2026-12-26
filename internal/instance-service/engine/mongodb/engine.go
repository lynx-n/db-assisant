package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

type Engine struct {
	connectFactory func(context.Context, string) (*mongo.Client, error)
}

var (
	_ engine.Engine              = (*Engine)(nil)
	_ engine.AccountEngine       = (*Engine)(nil)
	_ engine.SchemaEngine        = (*Engine)(nil)
	_ engine.SystemAccountEngine = (*Engine)(nil)
	_ engine.AccountPolicyEngine = (*Engine)(nil)
	_ engine.PasswordEngine      = (*Engine)(nil)
	_ engine.HealthEngine        = (*Engine)(nil)
)

func NewEngine() *Engine { return &Engine{} }

func (e *Engine) Descriptor() engine.Descriptor {
	return engine.Descriptor{
		Name:                 constant.DB_TYPE_MONGODB,
		DisplayName:          "MongoDB",
		DefaultPort:          27017,
		DefaultAdminAccount:  "mongouser",
		DefaultEngineVersion: "6.0",
	}
}

func (e *Engine) Capabilities() engine.Capabilities {
	return engine.Capabilities{
		engine.CapabilityAccounts:         {Enabled: true},
		engine.CapabilitySchemas:          {Enabled: true},
		engine.CapabilityMeta:             {Enabled: false, Metadata: map[string]any{"reason": "MongoDB Meta 能力暂未接入"}},
		engine.CapabilitySystemAccounts:   {Enabled: true},
		engine.CapabilityPasswordRotation: {Enabled: true},
		engine.CapabilityHealth:           {Enabled: true},
	}
}

func (e *Engine) Accounts() engine.AccountManager             { return &accounts{engine: e} }
func (e *Engine) Schemas() engine.SchemaManager               { return &schemas{engine: e} }
func (e *Engine) SystemAccounts() engine.SystemAccountManager { return &accounts{engine: e} }
func (e *Engine) Passwords() engine.PasswordManager           { return &accounts{engine: e} }
func (e *Engine) AccountPolicy() engine.AccountPolicy         { return accountPolicy{} }

func (e *Engine) Ping(ctx context.Context, instance *model.Instance) error {
	client, err := e.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	return client.Ping(ctx, nil)
}
