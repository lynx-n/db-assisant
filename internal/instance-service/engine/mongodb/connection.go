package mongodb

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	model "DBAssistant/internal/instance-service/models"
)

func (e *Engine) connect(ctx context.Context, instance *model.Instance) (*mongo.Client, error) {
	if instance == nil {
		return nil, fmt.Errorf("MongoDB 实例不能为空")
	}
	host := strings.TrimSpace(instance.Host)
	if host == "" {
		host = strings.TrimSpace(instance.IP)
	}
	if host == "" {
		return nil, fmt.Errorf("MongoDB 实例地址为空")
	}
	port := instance.Port
	if port == 0 {
		port = 27017
	}
	username := instance.AdminAccount
	if username == "" {
		username = "mongouser"
	}
	if instance.AdminPassword == "" {
		return nil, fmt.Errorf("MongoDB 管理员密码为空")
	}
	uri := (&url.URL{
		Scheme:   "mongodb",
		User:     url.UserPassword(username, instance.AdminPassword),
		Host:     net.JoinHostPort(host, fmt.Sprintf("%d", port)),
		Path:     "/",
		RawQuery: "authSource=admin&directConnection=true",
	}).String()
	if e.connectFactory != nil {
		return e.connectFactory(ctx, uri)
	}
	client, err := mongo.Connect(ctx, options.Client().
		ApplyURI(uri).
		SetConnectTimeout(15*time.Second).
		SetServerSelectionTimeout(15*time.Second).
		SetSocketTimeout(30*time.Second))
	if err != nil {
		return nil, fmt.Errorf("连接 MongoDB 失败: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("MongoDB ping 失败: %w", err)
	}
	return client, nil
}
