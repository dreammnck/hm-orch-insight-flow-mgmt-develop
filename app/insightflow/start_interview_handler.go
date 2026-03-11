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

type StartInterviewRequest struct {
	InsightResearchID string        `json:"insightResearchID" binding:"required"`
	PersonaList       []PersonaList `json:"personaList" binding:"required"`
}

type PersonaList struct {
	PersonaID  string `json:"personaID" binding:"required"`
	UserAmount int    `json:"userAmount" binding:"required"`
}

type StartInterviewResponse struct {
}

func (h *handler) StartInterview(c *gin.Context) {
	ctx := c.Request.Context()

	var req StartInterviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	authClaims, err := appcontext.GetAuthClaims(c)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID,
		})
		return
	}

	var interviewGroupDetail []access.InterviewGroupDetail
	for _, p := range req.PersonaList {
		persona, err := h.personaClient.GetPersona(ctx, access.GetPersonaRequest{
			PersonaID:         uuid.MustParse(p.PersonaID),
			InsightResearchID: uuid.MustParse(req.InsightResearchID),
		})
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				Err:        err,

				TraceID: req.InsightResearchID,
			})
			return
		}
		interviewGroupDetail = append(interviewGroupDetail, access.InterviewGroupDetail{
			PersonaID:          uuid.MustParse(p.PersonaID),
			PersonaDescription: persona.Response.Data.Persona.PersonaDescription,
			Goals:              persona.Response.Data.Persona.Goals,
			Fructuations:       persona.Response.Data.Persona.FrustrationsPainPoints,
			Behaviors:          persona.Response.Data.Persona.ProductUsageBehaviors,
			UserAmount:         p.UserAmount,
		})
	}

	startInterviewGroupsReq := access.StartInterviewGroupsRequest{
		InsightResearchID:    uuid.MustParse(req.InsightResearchID),
		InterviewGroupDetail: interviewGroupDetail,
	}

	startInterviewGroupsResp, err := h.interviewGroupClient.StartInterviewGroups(ctx, startInterviewGroupsReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID,
		})
		return
	}

	if startInterviewGroupsResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
			HTTPStatus: startInterviewGroupsResp.Code,
			Code:       startInterviewGroupsResp.Response.Code,
			Message:    startInterviewGroupsResp.Response.Message,

			TraceID: req.InsightResearchID,
		})
		return
	}

	updateResearchStageReq := access.UpdateResearchStageRequest{
		InsightResearchID: uuid.MustParse(req.InsightResearchID),
		OrganizationID:    uuid.MustParse(authClaims.OrganizationID),
		NewStage:          "PROCESSING_INTERVIEW",
	}

	updateResearchStageResp, err := h.researchClient.UpdateResearchStage(ctx, updateResearchStageReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID,
		})
		return
	}

	if updateResearchStageResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
			HTTPStatus: updateResearchStageResp.Code,
			Code:       updateResearchStageResp.Response.Code,
			Message:    updateResearchStageResp.Response.Message,

			TraceID: req.InsightResearchID,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[StartInterviewResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       nil,

		TraceID: req.InsightResearchID,
	})
}
