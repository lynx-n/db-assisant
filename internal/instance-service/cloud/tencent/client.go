package tencent

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	defaultCDBEndpoint = "cdb.tencentcloudapi.com"
	defaultVpcEndpoint = "vpc.tencentcloudapi.com"
)

// Client 是腾讯云 API 3.0 的最小 HTTP 客户端，只依赖 net/http，不引入任何 SDK。
// 签名算法：TC3-HMAC-SHA256。
type Client struct {
	SecretID  string
	SecretKey string
	Region    string
	Service   string
	Endpoint  string
	HTTP      *http.Client
}

func NewClient(secretID, secretKey, region, service, endpoint string) *Client {
	if endpoint == "" {
		switch service {
		case cdbService:
			endpoint = defaultCDBEndpoint
		case vpcService:
			endpoint = defaultVpcEndpoint
		default:
			endpoint = service + ".tencentcloudapi.com"
		}
	}
	return &Client{
		SecretID:  secretID,
		SecretKey: secretKey,
		Region:    region,
		Service:   service,
		Endpoint:  endpoint,
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Call 调用一个腾讯云接口，返回 Response 内部的原始 JSON。
// Call 调用接口；网络/限流/5xx 等可重试错误自动重试。
func (c *Client) Call(ctx context.Context, action, version string, payload any) (json.RawMessage, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		raw, err := c.callOnce(ctx, action, version, payload)
		if err == nil {
			return raw, nil
		}
		lastErr = err
		if attempt == 2 || !clientRetryable(err) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 200 * time.Millisecond):
		}
	}
	return nil, lastErr
}

func clientRetryable(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Retryable()
}

func (c *Client) callOnce(ctx context.Context, action, version string, payload any) (json.RawMessage, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf(msgMarshalPayload, err)
	}

	timestamp := time.Now().Unix()
	date := time.Unix(timestamp, 0).UTC().Format("2006-01-02")
	contentType := "application/json; charset=utf-8"

	url := "https://" + c.Endpoint + "/"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf(msgBuildRequest, err)
	}
	req.Host = c.Endpoint
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-TC-Action", action)
	req.Header.Set("X-TC-Version", version)
	req.Header.Set("X-TC-Timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("X-TC-Language", "zh-CN")
	if c.Region != "" {
		req.Header.Set("X-TC-Region", c.Region)
	}
	req.Header.Set("Authorization", c.authorization(contentType, body, timestamp, date))

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, &APIError{Code: "NetworkError", Message: err.Error(), RetryableFlag: true}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, &APIError{Code: "ReadError", Message: err.Error(), RetryableFlag: true}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{
			Code:          "HTTP" + strconv.Itoa(resp.StatusCode),
			Message:       strings.TrimSpace(string(respBody)),
			HTTPStatus:    resp.StatusCode,
			RetryableFlag: resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests,
		}
	}

	var root struct {
		Response json.RawMessage `json:"Response"`
	}
	if err := json.Unmarshal(respBody, &root); err != nil {
		return nil, fmt.Errorf(msgDecodeResponse, err, truncate(string(respBody), 512))
	}
	if len(root.Response) == 0 {
		return nil, fmt.Errorf(msgEmptyResponse, action)
	}

	var meta struct {
		Error *struct {
			Code    string `json:"Code"`
			Message string `json:"Message"`
		} `json:"Error"`
		RequestID string `json:"RequestId"`
	}
	if err := json.Unmarshal(root.Response, &meta); err != nil {
		return nil, fmt.Errorf(msgDecodeResponseMeta, err)
	}
	if meta.Error != nil {
		return nil, &APIError{
			Code:          meta.Error.Code,
			Message:       meta.Error.Message,
			RequestID:     meta.RequestID,
			RetryableFlag: retryableCode(meta.Error.Code),
		}
	}
	return root.Response, nil
}

func (c *Client) authorization(contentType string, body []byte, timestamp int64, date string) string {
	canonicalHeaders := "content-type:" + contentType + "\n" + "host:" + c.Endpoint + "\n"
	signedHeaders := "content-type;host"
	hashedPayload := sha256Hex(body)
	canonicalRequest := "POST\n" +
		"/\n" +
		"\n" +
		canonicalHeaders + "\n" +
		signedHeaders + "\n" +
		hashedPayload

	credentialScope := date + "/" + c.Service + "/tc3_request"
	stringToSign := "TC3-HMAC-SHA256\n" +
		strconv.FormatInt(timestamp, 10) + "\n" +
		credentialScope + "\n" +
		sha256Hex([]byte(canonicalRequest))

	secretDate := hmacSHA256([]byte("TC3"+c.SecretKey), date)
	secretService := hmacSHA256(secretDate, c.Service)
	secretSigning := hmacSHA256(secretService, "tc3_request")
	signature := hex.EncodeToString(hmacSHA256(secretSigning, stringToSign))

	return "TC3-HMAC-SHA256 Credential=" + c.SecretID + "/" + credentialScope +
		", SignedHeaders=" + signedHeaders +
		", Signature=" + signature
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(data))
	return h.Sum(nil)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Truncate 截断日志/错误中的长文本。
func Truncate(s string, n int) string { return truncate(s, n) }

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func retryableCode(code string) bool {
	switch {
	case strings.Contains(code, "InstanceNotFound"):
		// 创建中的实例短时间内查不到，属于正常现象。
		return true
	case strings.HasPrefix(code, "AuthFailure"),
		strings.HasPrefix(code, "UnauthorizedOperation"),
		strings.HasPrefix(code, "InvalidParameter"),
		strings.HasPrefix(code, "InvalidParameterValue"),
		strings.Contains(code, "WrongPassword"):
		return false
	default:
		return true
	}
}

// APIError 是腾讯云返回的业务错误，NoError 之外的错误都带 Code/RequestID。
type APIError struct {
	Code          string
	Message       string
	RequestID     string
	HTTPStatus    int
	RetryableFlag bool
}

func (e *APIError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf(msgAPIErrorWithID, e.Code, e.Message, e.RequestID)
	}
	return fmt.Sprintf(msgAPIError, e.Code, e.Message)
}

func (e *APIError) Retryable() bool { return e.RetryableFlag }
