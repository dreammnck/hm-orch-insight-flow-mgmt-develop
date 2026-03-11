package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
)

type SaveInterviewSessionsRequest struct {
	InterviewSessionID string                     `json:"interviewSessionID" binding:"required,uuid"`
	InterviewGroupID   string                     `json:"interviewGroupID" binding:"required,uuid"`
	PersonaID          string                     `json:"personaID" binding:"required,uuid"`
	InsightResearchID  string                     `json:"insightResearchID" binding:"required,uuid"`
	Output             SaveInterviewSessionDetail `json:"output" binding:"required"`
}

type SaveInterviewSessionDetail struct {
	Mode     string     `json:"mode"`
	Decision Decision   `json:"decision"`
	Evidence []Evidence `json:"evidence"`
	Summary  Summary    `json:"summary"`
	Note     string     `json:"note"`
}
type Decision struct {
	Winner     string  `json:"winner"`
	Status     string  `json:"status"`
	Confidence float64 `json:"confidence"`
}

type Evidence struct {
	ImageIndex      int    `json:"imageIndex"`
	Id              string `json:"id"`
	Flow            string `json:"flow"`
	Area            string `json:"area"`
	PersonaReaction string `json:"personaReaction"`
	Observation     string `json:"observation"`
	Impact          Impact `json:"impact"`
	Tradeoff        string `json:"tradeoff"`
}

type Impact struct {
	GoalSupport string `json:"goalSupport"`
	Severity    string `json:"severity"`
}

type Summary struct {
	AlignWithProductObjective string   `json:"alignWithProductObjective"`
	OverallRisk               string   `json:"overallRisk"`
	TopReasons                []string `json:"topReasons"`
}

type SaveInterviewSessionResponse struct {
}

func (h *handler) SaveInterviewSession(c *gin.Context) {
	ctx := c.Request.Context()

	var req SaveInterviewSessionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	saveInterviewSessionsReq := access.SaveInterviewSessionsRequest{
		InterviewSessionID: req.InterviewSessionID,
		InterviewGroupID:   req.InterviewGroupID,
		PersonaID:          req.PersonaID,
		InsightResearchID:  req.InsightResearchID,
		Output: access.SaveInterviewSessionDetail{
			Mode: req.Output.Mode,
			Decision: access.Decision{
				Winner:     req.Output.Decision.Winner,
				Status:     req.Output.Decision.Status,
				Confidence: req.Output.Decision.Confidence,
			},
			Summary: access.Summary{
				AlignWithProductObjective: req.Output.Summary.AlignWithProductObjective,
				OverallRisk:               req.Output.Summary.OverallRisk,
				TopReasons:                req.Output.Summary.TopReasons,
			},
			Note: req.Output.Note,
		},
	}

	var evidences []access.Evidence
	var evidence access.Evidence
	for _, e := range req.Output.Evidence {
		evidence.Id = e.Id
		evidence.Flow = e.Flow
		evidence.Area = e.Area
		evidence.PersonaReaction = e.PersonaReaction
		evidence.Observation = e.Observation
		evidence.Impact.GoalSupport = e.Impact.GoalSupport
		evidence.Impact.Severity = e.Impact.Severity
		evidence.Tradeoff = e.Tradeoff
		evidence.ImageIndex = e.ImageIndex

		evidences = append(evidences, evidence)
	}
	saveInterviewSessionsReq.Output.Evidence = evidences

	saveInterviewSessionsResp, err := h.interviewSessionClient.SaveInterviewSessions(ctx, saveInterviewSessionsReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID,
		})
		return
	}

	if saveInterviewSessionsResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionResponse]{
			HTTPStatus: saveInterviewSessionsResp.Code,
			Code:       saveInterviewSessionsResp.Response.Code,
			Message:    saveInterviewSessionsResp.Response.Message,

			TraceID: req.InsightResearchID,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SaveInterviewSessionResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       nil,

		TraceID: req.InsightResearchID,
	})
}
