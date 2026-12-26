package mongodb

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"DBAssistant/internal/instance-service/engine"
	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
)

type accounts struct {
	engine *Engine
}

type mongoRole struct {
	Role string `bson:"role"`
	DB   string `bson:"db"`
}

type mongoUser struct {
	User       string      `bson:"user"`
	Roles      []mongoRole `bson:"roles"`
	CustomData bson.M      `bson:"customData"`
}

func (a *accounts) Exists(ctx context.Context, instance *model.Instance, username, _ string) (bool, error) {
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return false, err
	}
	defer client.Disconnect(context.Background())
	user, err := findUser(ctx, client, username)
	if err != nil {
		return false, err
	}
	return user != nil, nil
}

func (a *accounts) Create(ctx context.Context, instance *model.Instance, spec engine.AccountSpec) error {
	if err := validateMongoPassword(spec.Password); err != nil {
		return err
	}
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	roles := buildRoles(spec.SchemaName, spec.GlobalPrivileges, spec.SchemaPrivileges)
	command := bson.D{
		{Key: "createUser", Value: spec.Username},
		{Key: "pwd", Value: spec.Password},
		{Key: "roles", Value: roles},
		{Key: "customData", Value: bson.M{"platform": true, "platformLifecycle": constant.ACCOUNT_LIFECYCLE_ACTIVE}},
	}
	if err := client.Database("admin").RunCommand(ctx, command).Err(); err != nil {
		return fmt.Errorf("创建 MongoDB 账号失败: %w", err)
	}
	return nil
}

func (a *accounts) Drop(ctx context.Context, instance *model.Instance, username, _ string) error {
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	if err := client.Database("admin").RunCommand(ctx, bson.D{
		{Key: "dropUser", Value: username},
	}).Err(); err != nil {
		return fmt.Errorf("删除 MongoDB 账号失败: %w", err)
	}
	return nil
}

func (a *accounts) ChangePassword(ctx context.Context, instance *model.Instance, username, _, password string) error {
	if err := validateMongoPassword(password); err != nil {
		return err
	}
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	if err := client.Database("admin").RunCommand(ctx, bson.D{
		{Key: "updateUser", Value: username},
		{Key: "pwd", Value: password},
	}).Err(); err != nil {
		return fmt.Errorf("修改 MongoDB 账号密码失败: %w", err)
	}
	return nil
}

func (a *accounts) SetLifecycle(ctx context.Context, instance *model.Instance, username, _, lifecycle string) error {
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	user, err := findUser(ctx, client, username)
	if err != nil {
		return err
	}
	if user == nil {
		return fmt.Errorf("MongoDB 账号不存在: %s", username)
	}
	update := bson.D{{Key: "updateUser", Value: username}}
	if lifecycle == constant.ACCOUNT_LIFECYCLE_DISABLED {
		update = append(update,
			bson.E{Key: "roles", Value: bson.A{}},
			bson.E{Key: "customData", Value: bson.M{
				"platform": true, "platformLifecycle": lifecycle, "platformRoles": user.Roles,
			}},
		)
	} else {
		update = append(update, bson.E{Key: "customData", Value: bson.M{
			"platform": true, "platformLifecycle": constant.ACCOUNT_LIFECYCLE_ACTIVE,
		}})
		if stored := customRoles(user.CustomData); len(stored) > 0 {
			update = append(update, bson.E{Key: "roles", Value: rolesToBSON(stored)})
		}
	}
	if err := client.Database("admin").RunCommand(ctx, update).Err(); err != nil {
		return fmt.Errorf("修改 MongoDB 账号状态失败: %w", err)
	}
	return nil
}

func (a *accounts) SetPrivileges(ctx context.Context, instance *model.Instance, privileges engine.PrivilegeSpec) error {
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	user, err := findUser(ctx, client, privileges.Username)
	if err != nil {
		return err
	}
	if user == nil {
		return fmt.Errorf("MongoDB 账号不存在: %s", privileges.Username)
	}
	roles := buildRoles(privileges.SchemaName, privileges.GlobalPrivileges, privileges.SchemaPrivileges)
	update := bson.D{{Key: "updateUser", Value: privileges.Username}}
	if lifecycleOf(user.CustomData) == constant.ACCOUNT_LIFECYCLE_DISABLED {
		update = append(update, bson.E{Key: "customData", Value: bson.M{
			"platform": true, "platformLifecycle": constant.ACCOUNT_LIFECYCLE_DISABLED, "platformRoles": roles,
		}})
	} else {
		update = append(update, bson.E{Key: "roles", Value: roles})
	}
	if err := client.Database("admin").RunCommand(ctx, update).Err(); err != nil {
		return fmt.Errorf("修改 MongoDB 账号权限失败: %w", err)
	}
	return nil
}

func (a *accounts) QueryPrivileges(ctx context.Context, instance *model.Instance, username, _ string, _ string) (*model.AccountPrivilege, error) {
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return nil, err
	}
	defer client.Disconnect(context.Background())
	user, err := findUser(ctx, client, username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("MongoDB 账号不存在: %s", username)
	}
	roles := user.Roles
	if len(roles) == 0 {
		roles = customRoles(user.CustomData)
	}
	result := &model.AccountPrivilege{}
	for _, role := range roles {
		if role.DB == "admin" {
			result.GlobalPrivileges = append(result.GlobalPrivileges, role.Role)
		} else {
			result.SchemaPrivileges = append(result.SchemaPrivileges, role.Role+"@"+role.DB)
		}
	}
	return result, nil
}

func (a *accounts) Ensure(ctx context.Context, instance *model.Instance, username, _, password string, globalPrivileges []string) error {
	if err := validateMongoPassword(password); err != nil {
		return err
	}
	client, err := a.engine.connect(ctx, instance)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())
	roles := buildRoles("", globalPrivileges, nil)
	user, err := findUser(ctx, client, username)
	if err != nil {
		return err
	}
	if user == nil {
		if err := client.Database("admin").RunCommand(ctx, bson.D{
			{Key: "createUser", Value: username},
			{Key: "pwd", Value: password},
			{Key: "roles", Value: roles},
			{Key: "customData", Value: bson.M{"platform": true, "platformLifecycle": constant.ACCOUNT_LIFECYCLE_ACTIVE}},
		}).Err(); err != nil {
			return fmt.Errorf("初始化 MongoDB 系统账号失败: %w", err)
		}
		return nil
	}
	if err := client.Database("admin").RunCommand(ctx, bson.D{
		{Key: "updateUser", Value: username},
		{Key: "pwd", Value: password},
		{Key: "roles", Value: roles},
		{Key: "customData", Value: bson.M{"platform": true, "platformLifecycle": constant.ACCOUNT_LIFECYCLE_ACTIVE}},
	}).Err(); err != nil {
		return fmt.Errorf("修复 MongoDB 系统账号失败: %w", err)
	}
	return nil
}

func (a *accounts) DropAsAdmin(ctx context.Context, instance *model.Instance, username, _ string) error {
	return a.Drop(ctx, instance, username, "")
}

func (a *accounts) ChangeAsAdmin(ctx context.Context, instance *model.Instance, username, _, password string) error {
	return a.ChangePassword(ctx, instance, username, "", password)
}

func findUser(ctx context.Context, client *mongo.Client, username string) (*mongoUser, error) {
	var result struct {
		Users []mongoUser `bson:"users"`
	}
	err := client.Database("admin").RunCommand(ctx, bson.D{
		{Key: "usersInfo", Value: bson.D{{Key: "user", Value: username}, {Key: "db", Value: "admin"}}},
	}).Decode(&result)
	if err != nil {
		var commandErr mongo.CommandError
		if errors.As(err, &commandErr) && commandErr.Code == 11 {
			return nil, nil
		}
		return nil, err
	}
	if len(result.Users) == 0 {
		return nil, nil
	}
	return &result.Users[0], nil
}

func buildRoles(schema string, global, scoped []string) bson.A {
	roles := make(bson.A, 0, len(global)+len(scoped))
	for _, role := range global {
		if strings.TrimSpace(role) != "" {
			roles = append(roles, mongoRole{Role: strings.TrimSpace(role), DB: "admin"})
		}
	}
	for _, role := range scoped {
		if schema != "" && strings.TrimSpace(role) != "" {
			roles = append(roles, mongoRole{Role: strings.TrimSpace(role), DB: schema})
		}
	}
	return roles
}

func rolesToBSON(roles []mongoRole) bson.A {
	result := make(bson.A, 0, len(roles))
	for _, role := range roles {
		result = append(result, role)
	}
	return result
}

func lifecycleOf(data bson.M) string {
	if value, ok := data["platformLifecycle"].(string); ok {
		return value
	}
	return ""
}

func validateMongoPassword(password string) error {
	if len(password) < 8 || len(password) > 32 {
		return fmt.Errorf("MongoDB 密码长度必须为 8-32 位")
	}
	for _, char := range password {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			continue
		}
		if strings.ContainsRune("!@#%^*()_", char) {
			continue
		}
		return fmt.Errorf("MongoDB 密码包含不支持的字符: %c", char)
	}
	return nil
}

func customRoles(data bson.M) []mongoRole {
	raw, ok := data["platformRoles"]
	if !ok {
		return nil
	}
	bytes, err := bson.Marshal(bson.M{"roles": raw})
	if err != nil {
		return nil
	}
	var decoded struct {
		Roles []mongoRole `bson:"roles"`
	}
	if err := bson.Unmarshal(bytes, &decoded); err != nil {
		return nil
	}
	return decoded.Roles
}
