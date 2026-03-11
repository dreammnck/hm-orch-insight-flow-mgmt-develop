package insightflow

import (
	"net/http"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/appcontext"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type ListResearchResponse struct {
	Researches []ResearchSummary `json:"researches"`
}

type ResearchSummary struct {
	InsightResearchID  string    `json:"insightResearchId"`
	OrganizationID     string    `json:"organizationId"`
	ResearchName       string    `json:"researchName"`
	ProductDescription string    `json:"productDescription"`
	ProductObjective   string    `json:"productObjective"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

func (h *handler) ListResearch(c *gin.Context) {
	ctx := c.Request.Context()

	claims, err := appcontext.GetAuthClaims(c)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	organizationID, err := uuid.Parse(claims.OrganizationID)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	listResp, err := h.researchClient.ListResearch(ctx, access.ListResearchRequest{
		OrganizationID: organizationID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if listResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
			HTTPStatus: listResp.Code,
			Code:       listResp.Response.Code,
			Message:    listResp.Response.Message,
		})
		return
	}

	researches := lo.Map(listResp.Response.Data.Researches, func(research access.ResearchSummary, _ int) ResearchSummary {
		return ResearchSummary{
			InsightResearchID:  research.InsightResearchID,
			ResearchName:       research.ResearchName,
			OrganizationID:     research.OrganizationID,
			ProductDescription: research.ProductDescription,
			ProductObjective:   research.ProductObjective,
			Status:             research.Status,
			CreatedAt:          research.CreatedAt,
			UpdatedAt:          research.UpdatedAt,
		}
	})

	wrapper.Respond(c, wrapper.ResponseOption[ListResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &ListResearchResponse{
			Researches: researches,
		},
	})
}
