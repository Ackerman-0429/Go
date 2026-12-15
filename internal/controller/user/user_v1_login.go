package user

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	v1 "goshop/api/user/v1"
	"goshop/internal/service"
	"goshop/internal/token"
)

// Login 处理 POST /user/login，校验通过后签发 JWT
func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	user, err := service.User().Login(ctx, req.Username, req.Password)
	if err != nil {
		return nil, err
	}

	r := g.RequestFromCtx(ctx)
	signed, err := token.Issue(ctx, user.Id, user.Password)
	if err != nil {
		return nil, err
	}

	token.SetCookie(r.Response.BufferWriter, r.Request, signed)
	r.Response.Header().Set("Cache-Control", "no-store")
	return &v1.LoginRes{Token: signed,
		ID:       user.Id,
		Username: user.Username,
		Nickname: user.Nickname,
		Role:     user.Role,
	}, nil
}
