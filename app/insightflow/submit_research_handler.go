package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/appcontext"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type (
	SubmitResearchRequest struct {
		InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
	}

	SubmitResearchResponse struct {
		InsightResearchID uuid.UUID `json:"insightResearchId"`
		Status            string    `json:"status"`
	}
)

func (h *handler) SubmitResearch(c *gin.Context) {
	ctx := c.Request.Context()

	var req SubmitResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	claims, err := appcontext.GetAuthClaims(c)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	accessReq := access.UpdateResearchStageRequest{
		InsightResearchID: req.InsightResearchID,
		OrganizationID:    uuid.MustParse(claims.OrganizationID),
		NewStage:          "SUBMIT",
	}

	resp, err := h.researchClient.UpdateResearchStage(ctx, accessReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	if resp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
			HTTPStatus: resp.Code,
			Code:       resp.Response.Code,
			Message:    resp.Response.Message,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SubmitResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &SubmitResearchResponse{
			InsightResearchID: req.InsightResearchID,
			Status:            "SUBMIT",
		},

		TraceID: req.InsightResearchID.String(),
	})
}
