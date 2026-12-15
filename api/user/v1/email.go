package v1

import "github.com/gogf/gf/v2/frame/g"

type EmailCodeReq struct {
	g.Meta  `path:"/user/email-code" method:"post" summary:"发送邮箱验证码" tags:"用户"`
	Email   string `json:"email" v:"required|email|max-length:100"`
	Purpose string `json:"purpose" v:"required|in:register,reset"`
}
type EmailCodeRes struct{}

type ResetPasswordReq struct {
	g.Meta   `path:"/user/password/reset" method:"post" summary:"邮箱重置密码" tags:"用户"`
	Email    string `json:"email" v:"required|email|max-length:100"`
	Code     string `json:"code" v:"required|regex:^[0-9]{4}$"`
	Password string `json:"password" v:"required|length:6,32"`
}
type ResetPasswordRes struct{}
