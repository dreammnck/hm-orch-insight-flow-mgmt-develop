package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"

	"github.com/gin-gonic/gin"
)

type EvaluateCompletionRequest struct {
	InsightResearchID string `json:"insightResearchID" binding:"required,uuid"`
}

func (h *handler) EvaluateCompletion(c *gin.Context) {
	ctx := c.Request.Context()

	var req EvaluateCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	resp, err := h.interviewSessionClient.EvaluateCompletedInterviewSession(ctx, access.EvaluateCompletedInterviewSessionRequest{
		InsightResearchID: req.InsightResearchID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if resp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: resp.Code,
			Code:       resp.Response.Code,
			Message:    resp.Response.Message,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[any]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
	})
}
