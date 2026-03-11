package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GetPersonaRequest struct {
	PersonaID         uuid.UUID `json:"personaId" binding:"required,uuid"`
	InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type GetPersonaResponse struct {
	Persona PersonaDetail `json:"persona"`
}

type PersonaDetail struct {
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

func (h *handler) GetPersona(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetPersonaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	getResp, err := h.personaClient.GetPersona(ctx, access.GetPersonaRequest{
		PersonaID:         req.PersonaID,
		InsightResearchID: req.InsightResearchID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.PersonaID.String(),
		})
		return
	}

	if getResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
			HTTPStatus: getResp.Code,
			Code:       getResp.Response.Code,
			Message:    getResp.Response.Message,

			TraceID: req.PersonaID.String(),
		})
		return
	}

	response := GetPersonaResponse{
		Persona: PersonaDetail{
			PersonaID:              getResp.Response.Data.Persona.PersonaID,
			InsightResearchID:      getResp.Response.Data.Persona.InsightResearchID,
			PersonaName:            getResp.Response.Data.Persona.PersonaName,
			PersonaDescription:     getResp.Response.Data.Persona.PersonaDescription,
			ImageUrl:               h.GetImageUrl(getResp.Response.Data.Persona.ImageKey),
			AgeRange:               getResp.Response.Data.Persona.AgeRange,
			Goals:                  getResp.Response.Data.Persona.Goals,
			FrustrationsPainPoints: getResp.Response.Data.Persona.FrustrationsPainPoints,
			ProductUsageBehaviors:  getResp.Response.Data.Persona.ProductUsageBehaviors,
		},
	}

	wrapper.Respond(c, wrapper.ResponseOption[GetPersonaResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       &response,

		TraceID: req.PersonaID.String(),
	})
}
