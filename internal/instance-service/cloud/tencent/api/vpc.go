package api

import "context"

const vpcVersion = "2017-03-12"

const (
	actionCreateSecurityGroupPolicies = "CreateSecurityGroupPolicies"
	actionDescribeSecurityGroups      = "DescribeSecurityGroups"
	actionDescribeVpcs                = "DescribeVpcs"
	actionDescribeSubnets             = "DescribeSubnets"
)

type SecurityGroupIngressPolicy struct {
	Protocol          string `json:"Protocol"`
	Port              string `json:"Port"`
	CidrBlock         string `json:"CidrBlock"`
	Action            string `json:"Action"`
	PolicyDescription string `json:"PolicyDescription,omitempty"`
}

type SecurityGroupPolicySet struct {
	Ingress []SecurityGroupIngressPolicy `json:"Ingress,omitempty"`
}

type CreateSecurityGroupPoliciesRequest struct {
	SecurityGroupID        string                 `json:"SecurityGroupId"`
	SecurityGroupPolicySet SecurityGroupPolicySet `json:"SecurityGroupPolicySet"`
}

func CreateSecurityGroupPolicies(ctx context.Context, client Caller, req CreateSecurityGroupPoliciesRequest) error {
	return invoke(ctx, client, actionCreateSecurityGroupPolicies, vpcVersion, req, nil)
}

type DescribeSecurityGroupsRequest struct {
	Limit int `json:"Limit,omitempty"`
}

type SecurityGroup struct {
	SecurityGroupID   string `json:"SecurityGroupId"`
	SecurityGroupName string `json:"SecurityGroupName"`
}

type DescribeSecurityGroupsResponse struct {
	SecurityGroupSet []SecurityGroup `json:"SecurityGroupSet"`
}

func DescribeSecurityGroups(ctx context.Context, client Caller, req DescribeSecurityGroupsRequest) (DescribeSecurityGroupsResponse, error) {
	var resp DescribeSecurityGroupsResponse
	return resp, invoke(ctx, client, actionDescribeSecurityGroups, vpcVersion, req, &resp)
}

type DescribeVpcsRequest struct {
	Limit int `json:"Limit,omitempty"`
}

type VPC struct {
	VpcID   string `json:"VpcId"`
	VpcName string `json:"VpcName"`
}

type DescribeVpcsResponse struct {
	VpcSet []VPC `json:"VpcSet"`
}

func DescribeVpcs(ctx context.Context, client Caller, req DescribeVpcsRequest) (DescribeVpcsResponse, error) {
	var resp DescribeVpcsResponse
	return resp, invoke(ctx, client, actionDescribeVpcs, vpcVersion, req, &resp)
}

type DescribeSubnetsRequest struct {
	Limit int `json:"Limit,omitempty"`
}

type Subnet struct {
	SubnetID string `json:"SubnetId"`
	VpcID    string `json:"VpcId"`
}

type DescribeSubnetsResponse struct {
	SubnetSet []Subnet `json:"SubnetSet"`
}

func DescribeSubnets(ctx context.Context, client Caller, req DescribeSubnetsRequest) (DescribeSubnetsResponse, error) {
	var resp DescribeSubnetsResponse
	return resp, invoke(ctx, client, actionDescribeSubnets, vpcVersion, req, &resp)
}
