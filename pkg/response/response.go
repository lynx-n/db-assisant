package respons

import (
	"DBAssistant/pkg/constant"
	"github.com/gin-gonic/gin"
)

type Resp struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func RespErr(c *gin.Context, code int, err interface{}) {
	var message string
	switch v := err.(type) {
	case string:
		message = v
	case error:
		message = v.Error()
	default:
		message = "unknown error"
	}
	c.JSON(code, &Resp{
		Code: code,
		Msg:  message,
		Data: nil,
	})
}

func RespOK(c *gin.Context, code int, data interface{}) {
	c.JSON(code, &Resp{
		Code: code,
		Msg:  "success",
		Data: data,
	})
}

// 定义分页信息结构体
type PageInfo struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

// 定义带分页的响应结构体
type PageResp struct {
	Code       int         `json:"code"`
	Msg        string      `json:"msg"`
	Data       interface{} `json:"data"`
	Pagination PageInfo    `json:"pagination"`
}

// 带分页的成功响应函数
func RespOKWithPage(c *gin.Context, code int, data interface{}, page, pageSize int, total int) {
	pagination := PageInfo{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
	c.JSON(code, &PageResp{
		Code:       code,
		Msg:        constant.QUERY_STATUS_SUCCESS,
		Data:       data,
		Pagination: pagination,
	})
}

// 更详细的错误响应函数
func RespDetErr(c *gin.Context, code int, err error, details interface{}) {
	var message string
	if err != nil {
		message = err.Error()
	} else {
		message = "unknown error"
	}
	errorResponse := struct {
		Code    int         `json:"code"`
		Message string      `json:"message"`
		Details interface{} `json:"details,omitempty"`
	}{
		Code:    code,
		Message: message,
		Details: details,
	}
	c.JSON(code, errorResponse)
}
