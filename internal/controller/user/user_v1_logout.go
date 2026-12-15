package user

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "goshop/api/user/v1"
	"goshop/internal/token"
)

// Logout 处理 POST /user/logout，清除登录 Cookie
func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error) {
	r := g.RequestFromCtx(ctx)
	token.SetCookie(r.Response.BufferWriter, r.Request, "")
	return &v1.LogoutRes{}, nil
}
