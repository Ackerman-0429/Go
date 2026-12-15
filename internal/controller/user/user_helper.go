package user

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"goshop/internal/middleware"
)

func currentUserID(ctx context.Context) (uint64, error) {
	user, err := middleware.CurrentUser(g.RequestFromCtx(ctx))
	if err != nil {
		return 0, err
	}
	return user.Id, nil
}
