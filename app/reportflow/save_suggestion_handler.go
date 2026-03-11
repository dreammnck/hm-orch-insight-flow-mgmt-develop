package reportflow

import (
	"fmt"
	"log/slog"
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/reportflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type SaveSuggestionRequest struct {
	InsightResearchId uuid.UUID    `json:"insightResearchId" binding:"uuid,required"`
	Suggestions       []Suggestion `json:"suggestions" binding:"required"`
	Trends            []Trend      `json:"trends" binding:"required"`
}

type Suggestion struct {
	PersonaId         string   `json:"personaId" binding:"uuid,required"`
	DesignSuggestions []string `json:"designSuggestions" binding:"required"`
	Images            []string `json:"images" binding:"required"`
}

type Trend struct {
	RelatedTrend string `json:"relatedTrend"`
	Reference    string `json:"reference"`
}

type SaveSuggestionResponse struct{}

func (h *handler) SaveSuggestionhandler(c *gin.Context) {
	ctx := c.Request.Context()
	var req SaveSuggestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveSuggestionResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	resp, err := h.reportClient.SaveSuggestion(ctx, access.SaveSuggestionRequest{
		InsightResearchId: req.InsightResearchId,
		Trends: lo.Map(req.Trends, func(val Trend, _ int) access.Trend {
			return access.Trend{
				RelatedTrend: val.RelatedTrend,
				Reference:    val.Reference,
			}
		}),
		Suggestions: lo.Map(req.Suggestions, func(val Suggestion, _ int) access.Suggestion {
			return access.Suggestion{
				PersonaId:         val.PersonaId,
				DesignSuggestions: val.DesignSuggestions,
				Images:            val.Images,
			}
		}),
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SaveSuggestionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	if resp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[SaveSuggestionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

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
		slog.Error("call core get research got status code >= 400")
		wrapper.Respond(c, wrapper.ResponseOption[CreateInsightReportResponse]{
			HTTPStatus: researchInfoResp.Code,
			Code:       researchInfoResp.Response.Code,
			Message:    researchInfoResp.Response.Message,

			TraceID: req.InsightResearchId.String(),
		})
		return
	}

	updateResearchStageResponse, err := h.researchClient.UpdateResearchStage(ctx, access.UpdateResearchStageRequest{
		InsightResearchID: req.InsightResearchId,
		OrganizationID:    researchInfoResp.Response.Data.OrganizationID,
		NewStage:          "INTERVIEW_COMPLETED",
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

	wrapper.Respond(c, wrapper.ResponseOption[SaveSuggestionResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       nil,

		TraceID: req.InsightResearchId.String(),
	})

}
