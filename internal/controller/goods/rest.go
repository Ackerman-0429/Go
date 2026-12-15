package goods

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	adminv1 "goshop/api/admin/v1"
	v1 "goshop/api/goods/v1"
	"goshop/internal/consts"
	"goshop/internal/controller/admin"
	"goshop/internal/middleware"
)

// BindREST exposes resource routes alongside the original shop APIs.
func BindREST(group *ghttp.RouterGroup) {
	group.Middleware(restErrors)
	shop := NewV1()
	management := admin.NewV1()

	group.GET("/goods", func(r *ghttp.Request) {
		var req v1.ListReq
		if err := r.ParseQuery(&req); err != nil {
			r.SetError(err)
			return
		}
		res, err := shop.List(r.Context(), &req)
		writeResult(r, http.StatusOK, res, err)
	})
	group.GET("/goods/:id", func(r *ghttp.Request) {
		id, err := resourceID(r)
		if err != nil {
			r.SetError(err)
			return
		}
		res, err := shop.Detail(r.Context(), &v1.DetailReq{ID: id})
		writeResult(r, http.StatusOK, res, err)
	})
	group.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.Auth, middleware.Admin)
		save := func(r *ghttp.Request) {
			var req adminv1.GoodsSaveReq
			if err := r.Parse(&req); err != nil {
				r.SetError(err)
				return
			}
			req.ID = 0
			status := http.StatusCreated
			if r.Method == http.MethodPut {
				id, err := resourceID(r)
				if err != nil {
					r.SetError(err)
					return
				}
				req.ID = id
				status = http.StatusOK
			}
			res, err := management.GoodsSave(r.Context(), &req)
			if err == nil && status == http.StatusCreated {
				r.Response.Header().Set("Location", "/api/goods/"+strconv.FormatUint(res.ID, 10))
			}
			writeResult(r, status, res, err)
		}
		group.POST("/goods", save)
		group.PUT("/goods/:id", save)
		group.DELETE("/goods/:id", func(r *ghttp.Request) {
			id, err := resourceID(r)
			if err != nil {
				r.SetError(err)
				return
			}
			_, err = management.GoodsDelete(r.Context(), &adminv1.GoodsDeleteReq{ID: id})
			writeResult(r, http.StatusNoContent, nil, err)
		})
	})
}

func resourceID(r *ghttp.Request) (uint64, error) {
	id, err := strconv.ParseUint(r.GetRouter("id").String(), 10, 64)
	if err != nil || id == 0 {
		return 0, gerror.NewCode(gcode.CodeValidationFailed, "商品 ID 不合法")
	}
	return id, nil
}

func writeResult(r *ghttp.Request, status int, body any, err error) {
	if err != nil {
		r.SetError(err)
		return
	}
	r.Response.WriteHeader(status)
	if body != nil {
		r.Response.WriteJson(body)
	}
}

func restErrors(r *ghttp.Request) {
	r.Middleware.Next()
	err := r.GetError()
	if err == nil {
		return
	}
	status, message := http.StatusInternalServerError, "服务器处理请求失败"
	switch gerror.Code(err).Code() {
	case gcode.CodeInvalidParameter.Code(), gcode.CodeValidationFailed.Code(), gcode.CodeMissingParameter.Code():
		status, message = http.StatusBadRequest, err.Error()
	case gcode.CodeNotAuthorized.Code():
		status, message = http.StatusUnauthorized, err.Error()
	case consts.CodeNotAdmin.Code():
		status, message = http.StatusForbidden, err.Error()
	case gcode.CodeNotFound.Code():
		status, message = http.StatusNotFound, err.Error()
	}
	r.Response.Header().Set("Content-Type", "application/json")
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		// Authentication may return before the GoFrame handler reads the request body.
		_, _ = io.Copy(io.Discard, r.Body)
	}
	r.Response.WriteHeader(status)
	r.Response.WriteJson(map[string]any{"status": status, "message": message})
}
