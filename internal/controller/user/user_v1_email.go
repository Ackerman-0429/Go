package user

import (
	"context"

	v1 "goshop/api/user/v1"
	"goshop/internal/logic/emailauth"
)

func (c *ControllerV1) EmailCode(ctx context.Context, req *v1.EmailCodeReq) (*v1.EmailCodeRes, error) {
	return &v1.EmailCodeRes{}, emailauth.Send(ctx, req.Email, req.Purpose)
}

func (c *ControllerV1) ResetPassword(ctx context.Context, req *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error) {
	return &v1.ResetPasswordRes{}, emailauth.Reset(ctx, req.Email, req.Code, req.Password)
}
