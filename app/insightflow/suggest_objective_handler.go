package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
)

type SuggestObjectiveRequest struct {
	ProductPurpose string `json:"productPurpose" binding:"required"`
	PrimaryUser    string `json:"primaryUser" binding:"required"`
	PersonaHelp    string `json:"personaHelp" binding:"required"`
}

type SuggestObjectiveResponse struct {
	SuggestedObjective string `json:"suggestedObjective"`
}

func (h *handler) SuggestObjective(c *gin.Context) {
	ctx := c.Request.Context()

	var req SuggestObjectiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SuggestObjectiveResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	clientReq := access.SuggestObjectiveRequest{
		ProductPurpose: req.ProductPurpose,
		PrimaryUser:    req.PrimaryUser,
		PersonaHelp:    req.PersonaHelp,
	}

	resp, err := h.researchClient.SuggestObjective(ctx, clientReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[SuggestObjectiveResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if resp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[SuggestObjectiveResponse]{
			HTTPStatus: resp.Code,
			Code:       resp.Response.Code,
			Message:    resp.Response.Message,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[SuggestObjectiveResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &SuggestObjectiveResponse{
			SuggestedObjective: resp.Response.Data.SuggestedObjective,
		},
	})
}
