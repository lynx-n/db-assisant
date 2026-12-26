package controller

import (
	"errors"
	"net/http"
	"strconv"

	"DBAssistant/internal/instance-service/service"
	"DBAssistant/internal/instance-service/service/scheduledjob"
	response "DBAssistant/pkg/response"

	"github.com/gin-gonic/gin"
)

type ScheduledJobController struct {
	jobs scheduledjob.ScheduledJobService
}

func NewScheduledJobController() *ScheduledJobController {
	return &ScheduledJobController{jobs: service.NewScheduledJobService()}
}

func (c *ScheduledJobController) ListHandlers(ctx *gin.Context) {
	response.RespOK(ctx, http.StatusOK, c.jobs.RegisteredHandlers())
}

func (c *ScheduledJobController) ListJobs(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "20"))
	jobs, total, err := c.jobs.ListJobs(page, pageSize)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(ctx, http.StatusOK, jobs, page, pageSize, total)
}

func (c *ScheduledJobController) CreateJob(ctx *gin.Context) {
	var input service.ScheduledJobInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	job, err := c.jobs.CreateJob(input, ctx.GetString("username"))
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	response.RespOK(ctx, http.StatusCreated, job)
}

func (c *ScheduledJobController) UpdateJob(ctx *gin.Context) {
	id, err := parseJobID(ctx)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	var input service.ScheduledJobInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	job, err := c.jobs.UpdateJob(id, input)
	if err != nil {
		response.RespErr(ctx, jobErrStatus(err), err)
		return
	}
	response.RespOK(ctx, http.StatusOK, job)
}

func (c *ScheduledJobController) DeleteJob(ctx *gin.Context) {
	id, err := parseJobID(ctx)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	if err := c.jobs.DeleteJob(id); err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOK(ctx, http.StatusOK, nil)
}

func (c *ScheduledJobController) RunNow(ctx *gin.Context) {
	id, err := parseJobID(ctx)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	run, err := c.jobs.RunJobNow(ctx.Request.Context(), id)
	if err != nil {
		response.RespErr(ctx, jobErrStatus(err), err)
		return
	}
	response.RespOK(ctx, http.StatusOK, run)
}

func (c *ScheduledJobController) ListRuns(ctx *gin.Context) {
	id, err := parseJobID(ctx)
	if err != nil {
		response.RespErr(ctx, http.StatusBadRequest, err)
		return
	}
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "20"))
	runs, total, err := c.jobs.ListJobRuns(id, page, pageSize)
	if err != nil {
		response.RespErr(ctx, http.StatusInternalServerError, err)
		return
	}
	response.RespOKWithPage(ctx, http.StatusOK, runs, page, pageSize, total)
}

func parseJobID(ctx *gin.Context) (int64, error) {
	return strconv.ParseInt(ctx.Param("id"), 10, 64)
}

func jobErrStatus(err error) int {
	if errors.Is(err, service.ErrJobNotFound) {
		return http.StatusNotFound
	}
	return http.StatusBadRequest
}
