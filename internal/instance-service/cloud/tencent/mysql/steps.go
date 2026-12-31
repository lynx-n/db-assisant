package mysql

import (
	tencent "DBAssistant/internal/instance-service/cloud/tencent"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/internal/instance-service/provision"
	"DBAssistant/pkg/constant"
)

// createStep 是腾讯云对公共 CreateStep 接口的完整实现。
// 通用步骤（Validate/ResolveConfig/WaitReady/Persist/Rollback）由 BaseCreateStep 提供。
type createStep struct {
	provision.BaseCreateStep
	provider *Provider
}

var _ provision.CreateStep = (*createStep)(nil)

func (s *createStep) cloudClient(c *provision.Context) *tencent.Client {
	provider := s.provider
	if provider == nil {
		provider = &Provider{}
	}
	return provider.client(c.Config)
}

// Precheck 使用 CreateDBInstanceHour 的 DryRun 预检参数、配额和权限，不会真正下单。
func (s *createStep) Precheck(ctx context.Context, c *provision.Context) error {
	payload, err := buildCreatePayload(c)
	if err != nil {
		return err
	}
	payload["DryRun"] = true
	// DryRun 不参与真实创建，移除幂等键，避免和后续真实下单共用 ClientToken。
	delete(payload, "ClientToken")

	raw, err := s.cloudClient(c).Call(ctx, actionCreateDBInstanceHour, cdbVersion, payload)
	if err != nil {
		return fmt.Errorf(msgPrecheckFailed, err)
	}
	log.Printf("[provision] task %s tencent precheck passed: %s", c.TaskID, tencent.Truncate(string(raw), 200))
	return nil
}

// Create 调用腾讯云 CDB 的 CreateDBInstanceHour（按量计费）。
func (s *createStep) Create(ctx context.Context, c *provision.Context) error {
	payload, err := buildCreatePayload(c)
	if err != nil {
		return err
	}

	action := actionCreateDBInstanceHour
	if c.Instance != nil && c.Instance.ChargeType == model.InstanceChargeTypePrepaid {
		action = actionCreateDBInstance
		months := 1
		if c.Request != nil && c.Request.PeriodMonths > 0 {
			months = c.Request.PeriodMonths
		}
		payload["Period"] = months
	}

	raw, err := s.cloudClient(c).Call(ctx, action, cdbVersion, payload)
	if err != nil {
		return fmt.Errorf(msgCreateFailed, err)
	}

	var resp createDBInstanceHourResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return fmt.Errorf(msgCreateDecodeFailed, err)
	}
	if len(resp.InstanceIDs) == 0 {
		return fmt.Errorf(msgCreateNoInstanceID, resp.DealIDs)
	}

	cloudID := resp.InstanceIDs[0]
	c.Instance.CloudInstanceID = cloudID
	c.Instance.UpdatedTime = time.Now()
	c.Remote = &provision.RemoteInstance{
		CloudInstanceID: cloudID,
		Status:          provision.RemoteStatusCreating,
	}
	if err := c.Store.Update(ctx, c.Instance); err != nil {
		return fmt.Errorf(msgCreateUpdateFailed, cloudID, err)
	}
	log.Printf("[provision] task %s created tencent cdb instance %s, deal=%v", c.TaskID, cloudID, resp.DealIDs)
	return nil
}

// InitAccount 校验创建时设置的 root 账号已经生效。
// 腾讯云在 CreateDBInstanceHour 阶段已经创建 root 并设置密码，这里做幂等的确认。
func (s *createStep) InitAccount(ctx context.Context, c *provision.Context) error {
	if c.Instance.CloudInstanceID == "" {
		return provision.ErrCloudIDMissing
	}

	// 实例刚变为 running 时账号信息可能短暂不可见，这里做有限重试。
	deadline := time.Now().Add(2 * time.Minute)
	var lastErr error
	for {
		raw, err := s.cloudClient(c).Call(ctx, actionDescribeAccounts, cdbVersion, map[string]any{
			"InstanceId": c.Instance.CloudInstanceID,
			"Limit":      100,
		})
		if err != nil {
			lastErr = fmt.Errorf(msgAccountQueryFailed, err)
			if !provision.IsRetryable(err) {
				return lastErr
			}
		} else {
			var resp describeAccountsResponse
			if err := json.Unmarshal(raw, &resp); err != nil {
				return fmt.Errorf(msgAccountDecodeFailed, err)
			}
			for _, item := range resp.Items {
				if item.User == c.Instance.AdminAccount {
					log.Printf("[provision] task %s admin account %s verified", c.TaskID, c.Instance.AdminAccount)
					return nil
				}
			}
			lastErr = fmt.Errorf(msgAdminAccountNotFound, c.Instance.AdminAccount)
		}

		if time.Now().After(deadline) {
			return lastErr
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}

// InitWhitelist 把配置管理里的安全组绑定到刚创建的实例。
func (s *createStep) InitWhitelist(ctx context.Context, c *provision.Context) error {
	if c.Config == nil {
		return fmt.Errorf(msgConfigEmpty)
	}
	if c.Instance.CloudInstanceID == "" {
		return provision.ErrCloudIDMissing
	}

	bound := false
	if sg := c.Config.Network.SecurityGroupID; sg != "" {
		if _, err := s.cloudClient(c).Call(ctx, actionAssociateSecurityGroups, cdbVersion, map[string]any{
			"SecurityGroupId": sg,
			"InstanceIds":     []string{c.Instance.CloudInstanceID},
		}); err != nil {
			return fmt.Errorf(msgWhitelistFailed, err)
		}
		c.Instance.SecurityGroupID = sg
		c.Instance.UpdatedTime = time.Now()
		if err := c.Store.Update(ctx, c.Instance); err != nil {
			return fmt.Errorf(provision.MsgUpdateInstance, err)
		}
		bound = true
		log.Printf("[provision] task %s bound security group %s to %s", c.TaskID, sg, c.Instance.CloudInstanceID)
	}

	if err := s.ensureSecurityGroupWhitelist(ctx, c); err != nil {
		return err
	}

	if c.Config.UsePublicEndpoint {
		return s.openPublicAccess(ctx, c)
	}
	if !bound {
		return provision.SkipStep(provision.SkipReasonNoSecurityGroup)
	}
	return nil
}

// ensureSecurityGroupWhitelist 为管理端 CIDR 增加数据库端口入站规则。
// 允许配置 clientCIDRs；私网和公网场景都可以显式控制来源。
func (s *createStep) ensureSecurityGroupWhitelist(ctx context.Context, c *provision.Context) error {
	if len(c.Config.Network.WhitelistCIDRs) == 0 {
		return nil
	}
	client := tencent.NewClient(c.Config.Credential.SecretID, c.Config.Credential.SecretKey, c.Config.Credential.Region, vpcService, "vpc.tencentcloudapi.com")
	port := c.Config.Port
	if port <= 0 {
		port = 3306
	}
	return tencent.EnsureSecurityGroupWhitelist(ctx, client, c.Config.Network.SecurityGroupID, port, c.Config.Network.WhitelistCIDRs, "DBAssistant provisioning whitelist")
}

// openPublicAccess 用于平台不在 VPC 内、必须通过外网管理实例的场景。
// 默认关闭；只有配置显式 publicAccess=true 才会执行。
func (s *createStep) openPublicAccess(ctx context.Context, c *provision.Context) error {
	provider := s.provider
	if provider == nil {
		provider = &Provider{}
	}

	var openErr error
	for attempt := 0; attempt < 30; attempt++ {
		openErr = provider.OpenWanService(ctx, c.Config, c.Instance.CloudInstanceID)
		if openErr == nil {
			break
		}
		if !isRetryableOpenWanError(openErr) {
			return openErr
		}
		log.Printf("[provision] task %s OpenWanService retry %d: %v", c.TaskID, attempt+1, openErr)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
	if openErr != nil {
		return openErr
	}

	deadline := time.Now().Add(10 * time.Minute)
	for {
		remote, err := provider.DescribeInstance(ctx, c.Config, c.Instance.CloudInstanceID)
		if err == nil && remote.PublicIP != "" && remote.PublicPort > 0 {
			c.Remote = remote
			c.Instance.IP = remote.PublicIP
			c.Instance.Host = remote.PublicIP
			c.Instance.Port = remote.PublicPort
			c.Instance.UpdatedTime = time.Now()
			if err := c.Store.Update(ctx, c.Instance); err != nil {
				return fmt.Errorf(provision.MsgUpdateEndpoint, err)
			}
			log.Printf("[provision] task %s public endpoint ready: %s:%d", c.TaskID, remote.PublicIP, remote.PublicPort)
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf(msgPublicEndpointTimeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

func isRetryableOpenWanError(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "wrongstatus") ||
		strings.Contains(text, "statusconflict") ||
		strings.Contains(text, "状态不为正常") ||
		strings.Contains(text, "operating")
}

// buildCreatePayload 把统一上下文转换成腾讯云 CreateDBInstanceHour 入参。
// 抽成独立函数，便于用 DryRun 单测校验参数，而不真正创建实例。
func buildCreatePayload(c *provision.Context) (map[string]any, error) {
	if c.Config == nil {
		return nil, fmt.Errorf(msgConfigEmpty)
	}
	if c.Config.Spec.MemoryMB <= 0 {
		return nil, fmt.Errorf(msgSpecMemoryMissing)
	}
	if c.Config.Spec.VolumeGB <= 0 {
		return nil, fmt.Errorf(msgSpecVolumeMissing)
	}

	engineVersion := c.Config.Spec.EngineVersion
	if engineVersion == "" {
		engineVersion = constant.DEFAULT_MYSQL_ENGINE_VERSION
	}
	clientToken := c.TaskID
	if clientToken == "" {
		clientToken = c.Request.ClientToken
	}
	if len(clientToken) > 64 {
		clientToken = clientToken[:64]
	}

	payload := map[string]any{
		"GoodsNum":      1,
		"Memory":        c.Config.Spec.MemoryMB,
		"Volume":        c.Config.Spec.VolumeGB,
		"EngineVersion": engineVersion,
		"InstanceRole":  model.InstanceNodeRoleMaster,
		"Port":          c.Config.Port,
		"Password":      c.Instance.AdminPassword,
		"InstanceName":  c.Request.InstanceName,
		"ClientToken":   clientToken,
		"ProjectId":     c.Config.ProjectID,
		"Cpu":           c.Config.Spec.CPU,
	}
	if c.Config.Network.Zone != "" {
		payload["Zone"] = c.Config.Network.Zone
	}
	if c.Config.Network.VpcID != "" {
		payload["UniqVpcId"] = c.Config.Network.VpcID
	}
	if c.Config.Network.SubnetID != "" {
		payload["UniqSubnetId"] = c.Config.Network.SubnetID
	}
	if c.Config.Spec.DeviceType != "" {
		payload["DeviceType"] = c.Config.Spec.DeviceType
	}
	// 安全组不在这里绑定，由 InitWhitelist 步骤单独完成，保证公共流程的步骤职责清晰。
	return payload, nil
}

type createDBInstanceHourResponse struct {
	DealIDs     []string `json:"DealIds"`
	InstanceIDs []string `json:"InstanceIds"`
}

type describeAccountsResponse struct {
	Items []struct {
		User string `json:"User"`
		Host string `json:"Host"`
	} `json:"Items"`
}
