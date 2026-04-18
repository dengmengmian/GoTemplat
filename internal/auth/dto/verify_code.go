package dto

// 本文件定义验证码相关请求结构，供后续认证能力扩展使用。

// VerifyCodeRequest 表示验证码相关接口的请求参数。
type VerifyCodeRequest struct {
	Target string `json:"target"`
	Scene  string `json:"scene"`
}
