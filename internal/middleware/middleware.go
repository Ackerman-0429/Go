// Package middleware 提供 HTTP 层中间件：登录态校验等，与业务逻辑解耦。
package middleware

import (
	"crypto/hmac"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	"goshop/internal/consts"
	"goshop/internal/model/entity"
	"goshop/internal/service"
	"goshop/internal/token"
)

const (

	// CtxUserID 校验通过后写入请求上下文的用户 ID，供 controller 读取
	CtxUserID = "ctxUserId"

	// CtxUserRole 登录用户角色，由本中间件写入，Admin 中间件直接复用，避免重复查库
	CtxUserRole = "ctxUserRole"
)

func CurrentUser(r *ghttp.Request) (*entity.User, error) {
	id, version := token.Read(r.Request)
	if id == 0 {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "请先登录")
	}
	user, err := service.User().GetById(r.Context(), id)
	if err != nil || user == nil || !hmac.Equal([]byte(version), []byte(token.PasswordVersion(r.Context(), user.Password))) {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "请重新登录")
	}
	if user.Status != consts.UserStatusNormal {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "账号已被禁用")
	}
	return user, nil
}

func Auth(r *ghttp.Request) {
	user, err := CurrentUser(r)
	if err != nil {
		r.SetError(err)
		return
	}
	r.SetCtxVar(CtxUserID, user.Id)
	r.SetCtxVar(CtxUserRole, user.Role)
	r.Middleware.Next()
}
