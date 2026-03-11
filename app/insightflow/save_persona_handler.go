package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type (
	SavePersonaRequest struct {
		InsightResearchID uuid.UUID        `json:"insightResearchId" binding:"required,uuid"`
		Personas          []PersonaRequest `json:"personas" binding:"required,dive"`
	}

	PersonaRequest struct {
		ImageKey               string   `json:"imageKey"`
		PersonaName            string   `json:"personaName" binding:"required"`
		AgeRange               string   `json:"ageRange" binding:"required"`
		PersonaDescription     string   `json:"personaDescription" binding:"required"`
		Goals                  []string `json:"goals" binding:"required"`
		FrustrationsPainPoints []string `json:"frustrationsPainPoints" binding:"required"`
		ProductUsageBehaviors  []string `json:"productUsageBehaviors" binding:"required"`
	}

	SavePersonaResponse struct{}
)

func (h *handler) SavePersona(c *gin.Context) {
	ctx := c.Request.Context()

	var req SavePersonaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SavePersonaResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	// 1. Bulk create personas
	accessReq := access.BulkCreatePersonasRequest{
		InsightResearchID: req.InsightResearchID,
		Personas: lo.Map(req.Personas, func(p PersonaRequest, _ int) access.PersonaValue {
			return access.PersonaValue{
				PersonaName:            p.PersonaName,
				PersonaDescription:     p.PersonaDescription,
				AgeRange:               p.AgeRange,
				ImageKey:               p.ImageKey,
				Goals:                  p.Goals,
				FrustrationsPainPoints: p.FrustrationsPainPoints,
				ProductUsageBehaviors:  p.ProductUsageBehaviors,
			}
		}),
	}
	bulkCreatePersonaResponse, err := h.personaClient.BulkCreatePersonas(ctx, accessReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SavePersonaResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
			Err:        err,
		})
		return
	}

	if bulkCreatePersonaResponse.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[SavePersonaResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
		})
		return
	}

	researchInfoResp, err := h.researchClient.GetResearch(ctx, access.GetResearchRequest{
		InsightResearchID: req.InsightResearchID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	if researchInfoResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: researchInfoResp.Code,
			Code:       researchInfoResp.Response.Code,
			Message:    researchInfoResp.Response.Message,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	// 2. Update research stage
	updateResearchStageResponse, err := h.researchClient.UpdateResearchStage(ctx, access.UpdateResearchStageRequest{
		InsightResearchID: req.InsightResearchID,
		OrganizationID:    researchInfoResp.Response.Data.OrganizationID,
		NewStage:          "PERSONA_GENERATED",
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SavePersonaResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
			Err:        err,
		})
		return
	}

	if updateResearchStageResponse.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[SavePersonaResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchID.String(),
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SavePersonaResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		TraceID:    req.InsightResearchID.String(),
	})
}
