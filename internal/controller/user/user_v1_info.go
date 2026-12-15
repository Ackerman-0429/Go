package user

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	v1 "goshop/api/user/v1"
	"goshop/internal/middleware"
)

// Info 处理 GET /user/info，返回 JWT 对应的当前用户
func (c *ControllerV1) Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error) {
	user, err := middleware.CurrentUser(g.RequestFromCtx(ctx))
	if err != nil {
		return nil, err
	}

	return &v1.InfoRes{
		ID:       user.Id,
		Username: user.Username,
		Nickname: user.Nickname,
		Email:    user.Email,
		Phone:    user.Phone,
		Role:     user.Role,
	}, nil
}
