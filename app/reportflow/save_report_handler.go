package reportflow

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/reportflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type CreateInsightReportRequest struct {
	InsightResearchId uuid.UUID           `json:"insightResearchId" binding:"required,uuid"`
	OrganizationId    uuid.UUID           `json:"organizationId" binding:"required,uuid"`
	InsightReports    []InsightReportItem `json:"insightReports" binding:"required,dive"`
	RequestData       []RequestData       `json:"requestData"`
}

type RequestData struct {
	PersonaId          uuid.UUID `json:"personaId"`
	InterviewSessionId []string  `json:"interviewSessionId"`
}
type InsightReportItem struct {
	PersonaId  uuid.UUID         `json:"personaId" binding:"required,uuid"`
	KeyInsight InsightReportBody `json:"keyInsight" binding:"required"`
}

// This matches the object under "keyInsight" in each array item
type InsightReportBody struct {
	KeyInsight        KeyInsight   `json:"keyInsight" binding:"required"`
	ShortTermPlanning TermPlanning `json:"shortTermPlanning" binding:"required"`
	MidTermPlanning   TermPlanning `json:"midTermPlanning" binding:"required"`
	LongTermPlanning  TermPlanning `json:"longTermPlanning" binding:"required"`
}

type KeyInsight struct {
	Summary          string           `json:"summary" binding:"required"`
	Statement        string           `json:"statement" binding:"required"`
	StrategicTension StrategicTension `json:"strategicTension" binding:"required"`
}

type StrategicTension struct {
	GrowthGoal string `json:"growthGoal" binding:"required"`
	CoreValue  string `json:"coreValue" binding:"required"`
	Resolution string `json:"resolution" binding:"required"`
}

type TermPlanning struct {
	TimeFrame           string   `json:"timeframe" binding:"required"`
	Focus               string   `json:"focus"`
	FromInsightToAction string   `json:"fromInsightToAction" binding:"required"`
	Suggestion          []string `json:"suggestion" binding:"required"`
	Metric              []string `json:"metric" binding:"required"`
	Limitation          []string `json:"limitation" binding:"required"`
	Ref                 []string `json:"ref" binding:"required"`
}

type CreateInsightReportResponse struct{}

func (h *handler) SaveReportHandler(c *gin.Context) {
	ctx := c.Request.Context()

	req := new(CreateInsightReportRequest)
	if err := c.ShouldBindJSON(req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	slog.Debug(fmt.Sprintf("%v", req))
	createInsightReportRes, err := h.reportClient.CreateReport(ctx, access.CreateReportRequest{
		InsightResearchId: req.InsightResearchId,
		KeyInsights: lo.Map(req.InsightReports, func(val InsightReportItem, idx int) access.KeyInsight {
			return access.KeyInsight{
				Summary:           val.KeyInsight.KeyInsight.Summary,
				PersonaId:         req.RequestData[idx].PersonaId,
				Statement:         val.KeyInsight.KeyInsight.Statement,
				StrategicTension:  access.StrategicTension(val.KeyInsight.KeyInsight.StrategicTension),
				ShortTermPlanning: access.TermPlaning(val.KeyInsight.ShortTermPlanning),
				MidTermPlanning:   access.TermPlaning(val.KeyInsight.MidTermPlanning),
				LongTermPlanning:  access.TermPlaning(val.KeyInsight.LongTermPlanning),
			}
		}),
	})
	if err != nil {
		slog.Error(fmt.Sprintf("call core save report error with %s", err.Error()))
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	if createInsightReportRes.Code >= 400 {
		slog.Error("call core save report got status code >= 400")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: createInsightReportRes.Code,
			Code:       createInsightReportRes.Response.Code,
			Message:    createInsightReportRes.Response.Message,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	researchInfoResp, err := h.researchClient.GetResearch(ctx, access.GetResearchRequest{
		InsightResearchID: req.InsightResearchId,
	})
	if err != nil {
		slog.Error(fmt.Sprintf("get research error with %s", err.Error()))
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	if researchInfoResp.Code >= 400 {
		slog.Error("call gte research info code >= 400")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: researchInfoResp.Code,
			Code:       researchInfoResp.Response.Code,
			Message:    researchInfoResp.Response.Message,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	if researchInfoResp.Response.Data == nil {
		slog.Error("not found insight research")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusNotFound,
			Code:       app.CodeNotFound,
			Message:    app.MessageNotFound,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	slog.Debug(fmt.Sprintf("sample type %s", researchInfoResp.Response.Data.SampleType))
	updateResearchStageResponse, err := h.researchClient.UpdateResearchStage(ctx, access.UpdateResearchStageRequest{
		InsightResearchID: req.InsightResearchId,
		OrganizationID:    researchInfoResp.Response.Data.OrganizationID,
		NewStage:          "GENERATE_SUGGESTION",
	})
	if err != nil {
		slog.Error(fmt.Sprintf("update research stage error with %s", err.Error()))
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
			Err:        err,
		})
		return
	}

	if updateResearchStageResponse.Code >= 400 {
		slog.Error("call update stage got status code >= 400")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
		})
		return
	}

	// trigger generate suggestion
	interviewSessionResp, err := h.interviewSessionClient.ListByInsightResearchId(ctx, access.ListInterviewSessionsRequest{InsightResearchID: req.InsightResearchId.String()})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
		})
		return
	}

	if interviewSessionResp.Code >= 400 {
		slog.Error("call list interview-session got error")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
		})
		return
	}

	imageRef := []string{}
	switch researchInfoResp.Response.Data.SampleType {
	case "COMMENT":
		{
			// Prepare Flows
			if len(researchInfoResp.Response.Data.Flows) != 1 {
				wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
					TraceID:    req.InsightResearchId.String(),
				})
				return
			}

			for _, step := range researchInfoResp.Response.Data.Flows[0].Steps {
				imageRef = append(imageRef, url.PathEscape(step.ObjectKey))
			}
		}
	case "COMPARE":
		{
			// Find winner
			winner := ""
			if len(interviewSessionResp.Response.Data.InterviewSessions) > 0 {

				if resultMap, ok := interviewSessionResp.Response.Data.InterviewSessions[0].Result.(map[string]interface{}); ok {
					if decisionMap, ok := resultMap["Decision"].(map[string]interface{}); ok {
						winner, _ = decisionMap["Winner"].(string)
					}
				}
			}

			targetIdx := 0
			for idx, val := range researchInfoResp.Response.Data.Flows {
				if winner == "A" && val.OrderNo == 1 {
					targetIdx = idx
					break
				}
			}

			for _, step := range researchInfoResp.Response.Data.Flows[targetIdx].Steps {
				imageRef = append(imageRef, url.PathEscape(step.ObjectKey))
			}

		}
	}

	startSuggestionWorkflowResp, err := h.reportClient.StartSuggestionWorkflow(ctx, access.StartSuggestionWorkflowRequest{
		InsightResearchId:  req.InsightResearchId,
		ProductDescription: researchInfoResp.Response.Data.ProductDescription,
		ProductObjective:   researchInfoResp.Response.Data.ProductObjective,
		InterviewSessions:  interviewSessionResp.Response.Data.InterviewSessions,
		RefImages:          imageRef,
	})
	if err != nil {
		slog.Error("call start suggestion workflow got error")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
		})
		return
	}

	if startSuggestionWorkflowResp.Code >= 400 {
		slog.Error("call start suggestion workflow got error")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			TraceID:    req.InsightResearchId.String(),
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       &CreateInsightReportResponse{},

		TraceID: req.InsightResearchId.String(),
	})

}
