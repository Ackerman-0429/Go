package user

import (
	"context"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"
	"goshop/internal/token"

	v1 "goshop/api/user/v1"
	"goshop/internal/model"
	"goshop/internal/service"
)

// Password 处理 POST /user/password，用户凭原密码修改自己的登录密码
func (c *ControllerV1) Password(ctx context.Context, req *v1.PasswordReq) (res *v1.PasswordRes, err error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	if err = service.User().ChangePassword(ctx, model.UserPasswordInput{
		ID:          userId,
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	}); err != nil {
		return nil, err
	}
	updated, err := service.User().GetById(ctx, userId)
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(updated.Password), []byte(req.NewPassword)) != nil {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "密码已更新，请重新登录")
	}
	signed, err := token.Issue(ctx, updated.Id, updated.Password)
	if err != nil {
		return nil, err
	}
	r := g.RequestFromCtx(ctx)
	token.SetCookie(r.Response.BufferWriter, r.Request, signed)
	r.Response.Header().Set("Cache-Control", "no-store")
	return &v1.PasswordRes{Token: signed}, nil
}
