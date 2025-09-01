package api

import (
	"net/http"
	"strconv"

	"to-do-list/consts"
	"to-do-list/pkg/util"
	"to-do-list/service"
	"to-do-list/types"

	"github.com/gin-gonic/gin"
)

// CreateTaskHandler @Tags TASK
// @Summary 创建任务
// @Produce json
// @Security ApiKeyAuth
// @Accept json
// @Header 200 {string} Authorization "必备"
// @Param data body types.CreateTaskReq true  "title"
// @Success 200 {object} interface{} "{"success":true,"data":{},"msg":"ok"}"
// @Failure 500 {json} {"status":500,"data":{},"Msg":{},"Error":"error"}
// @Router /task [post]
func CreateTaskHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req types.CreateTaskReq
		if err := ctx.ShouldBind(&req); err == nil {
			// 参数校验
			l := service.GetTaskSrv()
			resp, err := l.CreateTask(ctx.Request.Context(), &req)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
				return
			}
			ctx.JSON(http.StatusOK, resp)
		} else {
			util.LogrusObj.Infoln(err)
			ctx.JSON(http.StatusBadRequest, ErrorResponse(err))
		}

	}
}

// ListTaskHandler @Tags TASK
// @Summary 获取任务列表
// @Produce json
// @Security ApiKeyAuth
// @Accept json
// @Header 200 {string} Authorization "必备"
// @Param data body types.ListTasksReq true "rush"
// @Success 200 {object} interface{} "{"success":true,"data":{},"msg":"ok"}"
// @Failure 500 {json} {"status":500,"data":{},"Msg":{},"Error":"error"}
// @Router /tasks [get]
func ListTaskHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req types.ListTasksReq
		if err := ctx.ShouldBind(&req); err == nil {
			// 参数校验
			if req.Limit == 0 {
				req.Limit = consts.BasePageLimit
			}
			l := service.GetTaskSrv()
			resp, err := l.ListTask(ctx.Request.Context(), &req)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
				return
			}
			ctx.JSON(http.StatusOK, resp)
		} else {
			util.LogrusObj.Infoln(err)
			ctx.JSON(http.StatusBadRequest, ErrorResponse(err))
		}

	}
}

// ShowTaskHandler @Tags TASK
// @Summary 展示任务详细信息
// @Produce json
// @Security ApiKeyAuth
// @Accept json
// @Header 200 {string} Authorization "必备"
// @Param id path int true "id"
// @Success 200 {object} interface{} "{"success":true,"data":{},"msg":"ok"}"
// @Failure 500 {json} {"status":500,"data":{},"Msg":{},"Error":"error"}
// @Router /task/{id} [get]
func ShowTaskHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if idStr := ctx.Param("id"); idStr != "" {
			l := service.GetTaskSrv()
			id, err := strconv.Atoi(idStr)
			if err != nil {
				util.LogrusObj.Infoln(err)
				ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
				return
			}

			resp, err := l.ShowTask(ctx.Request.Context(), uint(id))
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
				return
			}
			ctx.JSON(http.StatusOK, resp)
		}
	}
}

// DeleteTaskHandler @Tags TASK
// @Summary 删除任务
// @Produce json
// @Security ApiKeyAuth
// @Accept json
// @Header 200 {string} Authorization "必备"
// @Param id path int true "任务id"
// @Success 200 {object} interface{} "{"success":true,"data":{},"msg":"ok"}"
// @Failure 500 {json} {"status":500,"data":{},"Msg":{},"Error":"error"}
// @Router /taskDelete/{id} [delete]
func DeleteTaskHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		idStr := ctx.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			util.LogrusObj.Infoln(err)
			ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
			return
		}
		if idStr == "" {
			util.LogrusObj.Infoln(err)
			ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
			return
		}
		l := service.GetTaskSrv()
		resp, err := l.DeleteTask(ctx.Request.Context(), uint(id))

		if err != nil {
			ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
			return
		}
		ctx.JSON(http.StatusOK, resp)

	}
}

// UpdateTaskHandler @Tags TASK
// @Summary 修改任务
// @Produce json
// @Security ApiKeyAuth
// @Accept json
// @Header 200 {string} Authorization "必备"
// @Param data body	types.UpdateTaskReq true "2"
// @Success 200 {object} interface{} "{"success":true,"data":{},"msg":"ok"}"
// @Failure 500 {json} {"status":500,"data":{},"Msg":{},"Error":"error"}
// @Router /taskUpdate [put]
func UpdateTaskHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		req := new(types.UpdateTaskReq)
		if err := ctx.ShouldBind(&req); err == nil {
			// 参数校验
			l := service.GetTaskSrv()
			resp, err := l.UpdateTask(ctx.Request.Context(), req)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
				return
			}
			ctx.JSON(http.StatusOK, resp)
		} else {
			util.LogrusObj.Infoln(err)
			ctx.JSON(http.StatusBadRequest, ErrorResponse(err))
		}

	}
}

// SearchTaskHandler @Tags TASK
// @Summary 查询任务
// @Security ApiKeyAuth
// @Produce json
// @Accept json
// @Header 200 {string} Authorization "必备"
// @Param data body types.SearchTaskReq true "2"
// @Success 200 {object} interface{} "{"success":true,"data":{},"msg":"ok"}"
// @Failure 500 {json}  {"status":500,"data":{},"Msg":{},"Error":"error"}
// @Router /search [post]
func SearchTaskHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req types.SearchTaskReq
		if err := ctx.ShouldBind(&req); err == nil {
			// 参数校验
			l := service.GetTaskSrv()
			resp, err := l.SearchTask(ctx.Request.Context(), &req)
			if err != nil {
				ctx.JSON(http.StatusInternalServerError, ErrorResponse(err))
				return
			}
			ctx.JSON(http.StatusOK, resp)
		} else {
			util.LogrusObj.Infoln(err)
			ctx.JSON(http.StatusBadRequest, ErrorResponse(err))
		}

	}
}
