package provision

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"strings"
	"time"

	model "DBAssistant/internal/instance-service/models"
	"DBAssistant/pkg/constant"
	"DBAssistant/pkg/utils"
)

// BaseCreateStep 提供云无关的公共实现。
// 每朵云嵌入它，只覆盖自己需要的步骤；未覆盖的可选步骤自动标记为“跳过”。
type BaseCreateStep struct{}

// SkipStepError 表示该步骤在当前云/当前请求下不需要执行。
// 它不算失败，Runner 会把它记录为 SKIPPED，并继续执行后续步骤。
type SkipStepError struct {
	Reason string
}

func (e *SkipStepError) Error() string { return e.Reason }

func SkipStep(reason string) error { return &SkipStepError{Reason: reason} }

// IsSkipStep 判断错误是否是“跳过”，并返回跳过原因。
func IsSkipStep(err error) (bool, string) {
	if err == nil {
		return false, ""
	}
	var skip *SkipStepError
	if errors.As(err, &skip) {
		return true, skip.Reason
	}
	return false, ""
}

func (b *BaseCreateStep) Validate(_ context.Context, c *Context) error {
	if c.Request == nil || c.Instance == nil {
		return ErrContextMissing
	}
	req := c.Request
	if strings.TrimSpace(req.DBType) == "" {
		return constant.ErrDBTypeNotSupport
	}
	if req.Count > 1 {
		return ErrSingleInstanceOnly
	}
	if strings.TrimSpace(req.InstanceName) == "" {
		return constant.ErrInstanceNameEmpty
	}
	if req.ClientToken == "" {
		req.ClientToken = c.TaskID
	}
	if req.AdminPassword == "" {
		password, err := generatePassword(generatedPasswordLength)
		if err != nil {
			return fmt.Errorf(MsgGeneratePassword, err)
		}
		req.AdminPassword = password
	}

	now := time.Now()
	inst := c.Instance
	inst.DBType = req.DBType
	inst.Topology = req.Topology
	inst.DeploymentMode = req.Topology.Mode
	inst.InstanceName = strings.TrimSpace(req.InstanceName)
	inst.AdminAccount = req.AdminAccount
	if inst.AdminAccount == "" {
		inst.AdminAccount = constant.DEFAULT_INSTANCE_ADMIN_ACCOUNT
	}
	inst.AdminPassword = req.AdminPassword
	inst.Status = model.InstanceStatusCreating
	inst.Source = model.InstanceSourceProvisioned
	if req.ChargeType == model.InstanceChargeTypePrepaid {
		months := req.PeriodMonths
		if months <= 0 {
			months = 1
		}
		inst.ChargeType = model.InstanceChargeTypePrepaid
		expire := now.AddDate(0, months, 0)
		inst.ExpireTime = &expire
	} else {
		inst.ChargeType = model.InstanceChargeTypePostpaid
	}
	inst.CreatedTime = now
	inst.UpdatedTime = now
	if inst.ID == 0 {
		inst.ID = utils.MustGetUID()
	}
	if inst.InstanceID == "" {
		// 平台实例 ID 直接复用雪花主键：一个实例一个身份，不再额外生成 ID 并拼前缀
		inst.InstanceID = strconv.FormatInt(inst.ID, 10)
	}
	return nil
}

func (b *BaseCreateStep) ResolveConfig(ctx context.Context, c *Context) error {
	if c.Resolver == nil {
		return ErrResolverNotReady
	}
	cfg, err := c.Resolver.Resolve(ctx, c.Request)
	if err != nil {
		return err
	}
	c.Config = cfg

	inst := c.Instance
	inst.CloudProvider = cfg.Provider
	inst.CloudAccount = cfg.AccountName
	inst.Region = cfg.Network.Region
	inst.Zone = cfg.Network.Zone
	inst.VpcID = cfg.Network.VpcID
	inst.SubnetID = cfg.Network.SubnetID
	inst.SecurityGroupID = cfg.Network.SecurityGroupID
	inst.Spec = cfg.Spec.LogicalSpec
	inst.StorageGB = cfg.Spec.VolumeGB
	inst.CPU = cfg.Spec.CPU
	inst.Version = cfg.Spec.EngineVersion
	inst.Port = cfg.Port
	inst.UpdatedTime = time.Now()
	if inst.CloudInstanceID == "" {
		// 云上 ID 要等创建接口返回后才知道。先用唯一的草稿值占位，
		// 避免 (cloud_provider, cloud_instance_id) 唯一索引被并发草稿撞上。
		inst.CloudInstanceID = DraftCloudInstancePrefix + inst.InstanceID
	}

	if err := c.Store.Create(ctx, inst); err != nil {
		return fmt.Errorf(MsgSaveDraft, err)
	}
	if c.Artifacts == nil {
		c.Artifacts = make(map[string]any)
	}
	c.Artifacts["draftPersisted"] = true
	return nil
}

func (b *BaseCreateStep) WaitReady(ctx context.Context, c *Context) error {
	if c.Provider == nil || c.Config == nil {
		return ErrWaitReadyMissing
	}
	if c.Instance.CloudInstanceID == "" {
		return ErrCloudIDMissing
	}

	timeout := c.Config.WaitTimeout
	if timeout <= 0 {
		timeout = 30 * time.Minute
	}
	interval := c.Config.PollInterval
	if interval <= 0 {
		interval = 10 * time.Second
	}
	deadline := time.Now().Add(timeout)
	lastStatus := ""

	for {
		remote, err := c.Provider.DescribeInstance(ctx, c.Config, c.Instance.CloudInstanceID)
		if err == nil {
			if remote.Failed {
				return fmt.Errorf(MsgInstanceFailed, remote.Message)
			}
			if remote.Ready {
				c.Remote = remote
				// 立即把就绪后的连接信息写回实例表。
				// 后续系统账号、白名单步骤都要靠这个地址连库，不能等 Persist 才写。
				if err := b.persistEndpoint(ctx, c, remote); err != nil {
					return err
				}
				return nil
			}
			if remote.Status != lastStatus {
				log.Printf("[provision] task %s instance %s status=%s", c.TaskID, c.Instance.CloudInstanceID, remote.Status)
				lastStatus = remote.Status
			}
		} else {
			if !IsRetryable(err) {
				return fmt.Errorf(MsgDescribeFailed, err)
			}
			log.Printf("[provision] task %s query instance %s retry: %v", c.TaskID, c.Instance.CloudInstanceID, err)
		}

		if time.Now().After(deadline) {
			return fmt.Errorf(MsgWaitTimeout, timeout, lastStatus)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

func (b *BaseCreateStep) persistEndpoint(ctx context.Context, c *Context, remote *RemoteInstance) error {
	if c == nil || c.Instance == nil || c.Store == nil || remote == nil {
		return nil
	}
	ip, port := endpointFor(c, remote)
	if ip != "" {
		c.Instance.IP = ip
		c.Instance.Host = ip
	}
	if port > 0 {
		c.Instance.Port = port
	}
	if remote.Zone != "" {
		c.Instance.Zone = remote.Zone
	}
	if remote.Region != "" {
		c.Instance.Region = remote.Region
	}
	if remote.MemoryMB > 0 {
		c.Instance.Memory = remote.MemoryMB
	}
	if remote.VolumeGB > 0 {
		c.Instance.StorageGB = remote.VolumeGB
	}
	if err := c.Store.Update(ctx, c.Instance); err != nil {
		return fmt.Errorf(MsgUpdateEndpoint, err)
	}
	return nil
}

func endpointFor(c *Context, remote *RemoteInstance) (string, int) {
	ip, port := remote.IP, remote.Port
	if c != nil && c.Config != nil && c.Config.UsePublicEndpoint && remote.PublicIP != "" && remote.PublicPort > 0 {
		ip, port = remote.PublicIP, remote.PublicPort
	}
	return ip, port
}

func (b *BaseCreateStep) Persist(ctx context.Context, c *Context) error {
	if c.Remote == nil {
		return ErrRemoteEmpty
	}
	remote := c.Remote
	inst := c.Instance
	endpointIP, endpointPort := endpointFor(c, remote)
	inst.CloudInstanceID = remote.CloudInstanceID
	inst.IP = endpointIP
	inst.Host = endpointIP
	inst.Port = endpointPort
	inst.Zone = remote.Zone
	if remote.Region != "" {
		inst.Region = remote.Region
	}
	if remote.EngineVersion != "" {
		inst.Version = remote.EngineVersion
	}
	inst.Memory = (remote.MemoryMB + 1023) / 1024
	if remote.VolumeGB > 0 {
		inst.StorageGB = remote.VolumeGB
	}
	inst.Status = model.InstanceStatusRunning
	inst.UpdatedTime = time.Now()
	if inst.Network == "" && inst.VpcID != "" {
		inst.Network = model.InstanceNetworkVPC
	}
	if err := c.Store.Update(ctx, inst); err != nil {
		return fmt.Errorf(MsgUpdateInstance, err)
	}

	nodeName := inst.InstanceName + "-master"
	node := model.InstanceNode{
		InstanceID:  inst.InstanceID,
		NodeName:    nodeName,
		IP:          endpointIP,
		Port:        endpointPort,
		Role:        model.InstanceNodeRoleMaster,
		Status:      model.InstanceNodeStatusNormal,
		Disk:        inst.StorageGB,
		Version:     inst.Version,
		CreatedTime: time.Now(),
		UpdatedTime: time.Now(),
	}
	if err := c.Store.SaveNodes(ctx, inst.InstanceID, []model.InstanceNode{node}); err != nil {
		return fmt.Errorf(MsgSaveNodes, err)
	}
	return nil
}

// Precheck / InitAccount / InitSystemAccounts / InitWhitelist
// 是可选步骤，默认跳过。云厂商覆盖这些方法即可参与流程，不需要改 Runner 或任务表。
func (b *BaseCreateStep) Precheck(context.Context, *Context) error {
	return SkipStep(SkipReasonPrecheck)
}

func (b *BaseCreateStep) InitAccount(context.Context, *Context) error {
	return SkipStep(SkipReasonInitAccount)
}

func (b *BaseCreateStep) InitSystemAccounts(ctx context.Context, c *Context) error {
	if c == nil || c.SystemAccounts == nil || c.Instance == nil {
		return SkipStep(SkipReasonInitSystemAccounts)
	}
	return c.SystemAccounts.InitSystemAccounts(ctx, c.Instance)
}

func (b *BaseCreateStep) InitWhitelist(context.Context, *Context) error {
	return SkipStep(SkipReasonInitWhitelist)
}

// Rollback 是通用补偿：只要上下文里有真实的云实例 ID，就调用 Provider 删除。
// 云厂商如果有额外资源（白名单、账号等），可以覆盖该方法，并在 failedStep 上做分支。
func (b *BaseCreateStep) Rollback(ctx context.Context, c *Context, failedStep StepCode) error {
	if c == nil || c.Provider == nil || c.Config == nil {
		return nil
	}
	cloudID := ""
	if c.Remote != nil {
		cloudID = c.Remote.CloudInstanceID
	}
	if cloudID == "" && c.Instance != nil {
		id := c.Instance.CloudInstanceID
		if id != "" && !strings.HasPrefix(id, DraftCloudInstancePrefix) {
			cloudID = id
		}
	}
	if cloudID == "" {
		return nil
	}
	log.Printf("[provision] task %s rollback from step %s: deleting cloud instance %s", c.TaskID, failedStep, cloudID)
	return c.Provider.DeleteInstance(ctx, c.Config, cloudID)
}

// generatePassword 生成满足腾讯云 CDB 密码规则的随机密码。
// 规则：8-64 字符，至少包含字母、数字、符号中的两种；允许的符号：_+-&=!@#$%^*()
const (
	generatedPasswordLength = 20
	generatedPasswordPrefix = "Dba1!"
)

// GenerateDefaultPassword 生成满足当前默认数据库规则的创建密码。
func GenerateDefaultPassword() (string, error) {
	return generatePassword(generatedPasswordLength)
}

func generatePassword(length int) (string, error) {
	const alphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789_+-&=!@#$%^*()"
	if length < 8 {
		length = 8
	}
	var b strings.Builder
	b.WriteString(generatedPasswordPrefix)
	for i := len(generatedPasswordPrefix); i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return b.String(), nil
}
