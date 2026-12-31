package api

import (
	"context"
	"encoding/json"
)

// Caller 是腾讯云低级客户端的最小接口，api 包不依赖 HTTP/签名细节。
type Caller interface {
	Call(ctx context.Context, action, version string, payload any) (json.RawMessage, error)
}

func invoke(ctx context.Context, client Caller, action, version string, req, resp any) error {
	raw, err := client.Call(ctx, action, version, req)
	if err != nil {
		return err
	}
	if resp == nil {
		return nil
	}
	return json.Unmarshal(raw, resp)
}

type AsyncResponse struct {
	AsyncRequestID string `json:"AsyncRequestId"`
}

type InstanceIDsRequest struct {
	InstanceIDs []string `json:"InstanceIds,omitempty"`
}

type InstanceIDRequest struct {
	InstanceID string `json:"InstanceId"`
}

type SecurityGroupsRequest struct {
	InstanceID       string   `json:"InstanceId"`
	SecurityGroupIDs []string `json:"SecurityGroupIds,omitempty"`
}
