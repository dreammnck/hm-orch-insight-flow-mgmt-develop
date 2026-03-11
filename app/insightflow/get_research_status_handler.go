package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetResearchStatusRequest struct {
	InsightResearchID string `json:"insightResearchId" binding:"required,uuid"`
}

type GetResearchStatusResponse struct {
	InsightResearchID string `json:"insightResearchId"`
	Status            string `json:"status"`
}

func (h *handler) GetResearchStatus(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetResearchStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchStatusResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	resp, err := h.researchClient.GetResearch(ctx, access.GetResearchRequest{
		InsightResearchID: uuid.MustParse(req.InsightResearchID),
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchStatusResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if resp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchStatusResponse]{
			HTTPStatus: resp.Code,
			Code:       resp.Response.Code,
			Message:    resp.Response.Message,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[GetResearchStatusResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &GetResearchStatusResponse{
			InsightResearchID: req.InsightResearchID,
			Status:            resp.Response.Data.Status,
		},
	})
}
