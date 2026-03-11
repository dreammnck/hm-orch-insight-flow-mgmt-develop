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
	GeneratePersonasRequest struct {
		InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
	}

	GeneratePersonasResponse struct {
		InsightResearchID uuid.UUID `json:"insightResearchId"`
	}
)

func (h *handler) GeneratePersonas(c *gin.Context) {
	ctx := c.Request.Context()

	var req GeneratePersonasRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GeneratePersonasResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	claims, err := appcontext.GetAuthClaims(c)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GeneratePersonasResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	accessReq := access.GeneratePersonasRequest{
		InsightResearchID: req.InsightResearchID,
		OrganizationID:    uuid.MustParse(claims.OrganizationID),
	}

	resp, err := h.personaClient.GeneratePersonas(ctx, accessReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GeneratePersonasResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	if resp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[GeneratePersonasResponse]{
			HTTPStatus: resp.Code,
			Code:       resp.Response.Code,
			Message:    resp.Response.Message,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	updateStateRequest := access.UpdateResearchStageRequest{
		InsightResearchID: req.InsightResearchID,
		OrganizationID:    uuid.MustParse(claims.OrganizationID),
		NewStage:          "GENERATE_PERSONA",
	}

	updateStateResp, err := h.researchClient.UpdateResearchStage(ctx, updateStateRequest)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GeneratePersonasResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	if updateStateResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[GeneratePersonasResponse]{
			HTTPStatus: updateStateResp.Code,
			Code:       updateStateResp.Response.Code,
			Message:    updateStateResp.Response.Message,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[GeneratePersonasResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &GeneratePersonasResponse{
			InsightResearchID: req.InsightResearchID,
		},

		TraceID: req.InsightResearchID.String(),
	})
}
