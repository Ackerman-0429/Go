// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package user

import (
	"context"

	"goshop/api/user/v1"
)

type IUserV1 interface {
	EmailCode(context.Context, *v1.EmailCodeReq) (*v1.EmailCodeRes, error)
	ResetPassword(context.Context, *v1.ResetPasswordReq) (*v1.ResetPasswordRes, error)
	Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error)
	Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error)
	Info(ctx context.Context, req *v1.InfoReq) (res *v1.InfoRes, err error)
	Profile(ctx context.Context, req *v1.ProfileReq) (res *v1.ProfileRes, err error)
	Password(ctx context.Context, req *v1.PasswordReq) (res *v1.PasswordRes, err error)
	Logout(ctx context.Context, req *v1.LogoutReq) (res *v1.LogoutRes, err error)
}
