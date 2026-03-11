package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ListPersonaRequest struct {
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type ListPersonaResponse struct {
	Personas []PersonaSummary `json:"personas"`
}

type PersonaSummary struct {
	PersonaID              string   `json:"personaId"`
	InsightResearchID      string   `json:"insightResearchId"`
	ImageUrl               string   `json:"imageUrl"`
	PersonaName            string   `json:"personaName"`
	AgeRange               string   `json:"ageRange"`
	PersonaDescription     string   `json:"personaDescription"`
	Goals                  []string `json:"goals"`
	FrustrationsPainPoints []string `json:"frustrationsPainPoints"`
	ProductUsageBehaviors  []string `json:"productUsageBehaviors"`
}

func (h *handler) ListPersona(c *gin.Context) {
	ctx := c.Request.Context()

	var req ListPersonaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListPersonaResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	listResp, err := h.personaClient.ListPersonas(ctx, access.ListPersonasRequest{
		InsightResearchID: req.InsightResearchID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListPersonaResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	if listResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[ListPersonaResponse]{
			HTTPStatus: listResp.Code,
			Code:       listResp.Response.Code,
			Message:    listResp.Response.Message,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	response := ListPersonaResponse{
		Personas: make([]PersonaSummary, len(listResp.Response.Data.Personas)),
	}
	for i, persona := range listResp.Response.Data.Personas {
		response.Personas[i] = PersonaSummary{
			PersonaID:              persona.PersonaID,
			InsightResearchID:      persona.InsightResearchID,
			PersonaName:            persona.PersonaName,
			PersonaDescription:     persona.PersonaDescription,
			AgeRange:               persona.AgeRange,
			ImageUrl:               h.GetImageUrl(persona.ImageKey),
			Goals:                  persona.Goals,
			FrustrationsPainPoints: persona.FrustrationsPainPoints,
			ProductUsageBehaviors:  persona.ProductUsageBehaviors,
		}
	}

	wrapper.Respond(c, wrapper.ResponseOption[ListPersonaResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       &response,

		TraceID: req.InsightResearchID.String(),
	})
}
