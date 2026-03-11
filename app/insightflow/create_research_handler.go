package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/appcontext"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type (
	CreateResearchRequest struct {
		ResearchName       string              `json:"researchName" binding:"required"`
		ProductDescription string              `json:"productDescription" binding:"required"`
		ProductObjective   string              `json:"productObjective" binding:"required"`
		Industry           string              `json:"industry"`
		Flows              []CreateFlowRequest `json:"flows" binding:"required,dive,required"`
	}

	CreateFlowRequest struct {
		FlowKey string              `json:"flowKey" binding:"required"`
		OrderNo int                 `json:"orderNo" binding:"required"`
		Steps   []CreateStepRequest `json:"steps" binding:"required,dive,required"`
	}

	CreateStepRequest struct {
		StepKey string `json:"stepKey" binding:"required"`
		OrderNo int    `json:"orderNo" binding:"required"`
	}
)

type (
	CreateResearchResponse struct {
		InsightResearchID uuid.UUID            `json:"insightResearchId"`
		Flows             []CreateFlowResponse `json:"flows"`
	}

	CreateFlowResponse struct {
		FlowID  uuid.UUID            `json:"flowId"`
		FlowKey string               `json:"flowKey"`
		OrderNo int                  `json:"orderNo"`
		Steps   []CreateStepResponse `json:"steps"`
	}

	CreateStepResponse struct {
		StepID  uuid.UUID `json:"stepId"`
		StepKey string    `json:"stepKey"`
		OrderNo int       `json:"orderNo"`
		Status  string    `json:"status"`
	}
)

func (h *handler) CreateResearch(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	// Map request to access layer request
	accessFlows := lo.Map(req.Flows, func(f CreateFlowRequest, _ int) access.FlowRequest {
		return access.FlowRequest{
			FlowKey: f.FlowKey,
			OrderNo: f.OrderNo,
			Steps: lo.Map(f.Steps, func(s CreateStepRequest, _ int) access.StepRequest {
				return access.StepRequest{
					StepKey: s.StepKey,
					OrderNo: s.OrderNo,
				}
			}),
		}
	})

	claims, err := appcontext.GetAuthClaims(c)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	accessReq := access.CreateResearchRequest{
		OrganizationID:     uuid.MustParse(claims.OrganizationID),
		ResearchName:       req.ResearchName,
		ProductDescription: req.ProductDescription,
		ProductObjective:   req.ProductObjective,
		Industry:           req.Industry,
		Flows:              accessFlows,
		SampleType:         lo.Ternary(len(req.Flows) > 1, "COMPARE", "COMMENT"),
	}

	// Call core insight mgmt service
	resp, err := h.researchClient.CreateResearch(ctx, accessReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if resp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: resp.Code,
			Code:       resp.Response.Code,
			Message:    resp.Response.Message,
		})
		return
	}

	if resp.Response.Data == nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	// Map response
	data := resp.Response.Data
	flowResponses := lo.Map(data.Flows, func(f access.FlowResponse, _ int) CreateFlowResponse {
		return CreateFlowResponse{
			FlowID:  f.FlowID,
			FlowKey: f.FlowKey,
			OrderNo: f.OrderNo,
			Steps: lo.Map(f.Steps, func(s access.StepResponse, _ int) CreateStepResponse {
				return CreateStepResponse{
					StepID:  s.StepID,
					StepKey: s.StepKey,
					OrderNo: s.OrderNo,
					Status:  s.Status,
				}
			}),
		}
	})

	wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &CreateResearchResponse{
			InsightResearchID: data.InsightResearchID,
			Flows:             flowResponses,
		},

		TraceID: data.InsightResearchID.String(),
	})
}
