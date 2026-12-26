package tencent

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const actionCreateSecurityGroupPolicies = "CreateSecurityGroupPolicies"

// NormalizeCIDR 接受裸 IP 或 CIDR，返回可提交给安全组 API 的 CIDR。
func NormalizeCIDR(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if _, _, err := net.ParseCIDR(raw); err == nil {
		return raw
	}
	if ip := net.ParseIP(raw); ip != nil {
		if ip.To4() != nil {
			return raw + "/32"
		}
		return raw + "/128"
	}
	return ""
}

// EnsureSecurityGroupWhitelist 为指定端口增加管理端入站规则。
// 已存在的规则按幂等处理。
func EnsureSecurityGroupWhitelist(ctx context.Context, client *Client, securityGroupID string, port int, cidrs []string, description string) error {
	if strings.TrimSpace(securityGroupID) == "" {
		return fmt.Errorf("配置了 clientCIDRs 但未配置安全组")
	}
	if port <= 0 {
		return fmt.Errorf("安全组白名单端口必须大于 0")
	}
	seen := make(map[string]struct{}, len(cidrs))
	for _, raw := range cidrs {
		cidr := NormalizeCIDR(raw)
		if cidr == "" {
			return fmt.Errorf("非法 clientCIDR: %s", raw)
		}
		if _, ok := seen[cidr]; ok {
			continue
		}
		seen[cidr] = struct{}{}
		_, err := client.Call(ctx, actionCreateSecurityGroupPolicies, "2017-03-12", map[string]any{
			"SecurityGroupId": securityGroupID,
			"SecurityGroupPolicySet": map[string]any{
				"Ingress": []map[string]any{{
					"Protocol":          "TCP",
					"Port":              strconv.Itoa(port),
					"CidrBlock":         cidr,
					"Action":            "ACCEPT",
					"PolicyDescription": description,
				}},
			},
		})
		if err == nil {
			continue
		}
		lower := strings.ToLower(err.Error())
		if strings.Contains(lower, "exist") || strings.Contains(lower, "duplicate") ||
			strings.Contains(err.Error(), "已存在") || strings.Contains(err.Error(), "重复") {
			continue
		}
		return fmt.Errorf("添加安全组白名单 %s 失败: %w", cidr, err)
	}
	return nil
}
