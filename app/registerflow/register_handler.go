package registerflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/registerflow/access"
	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	GoogleAccessToken string `json:"googleAccessToken" binding:"required"`
}

type RegisterResponse struct {
	Username     string `json:"username"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	ProfileImage string `json:"profileImage"`
	AccessToken  string `json:"accessToken"`
}

func (h *handler) Register(c *gin.Context) {
	ctx := c.Request.Context()

	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	// Step 1: Resolve identity to validate token and check if user exists
	resolveResp, err := h.authClient.ResolveIdentity(ctx, access.ResolveIdentityRequest{
		GoogleAccessToken: req.GoogleAccessToken,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	// Check if token validation failed (HTTP 401)
	if resolveResp.Code == http.StatusUnauthorized {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusUnauthorized,
			Code:       app.CodeUnauthorized,
			Message:    "Invalid or expired Google access token",
		})
		return
	}

	if resolveResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	// Check if user already exists
	if resolveResp.Response.Data.IsMember {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusConflict,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
		})
		return
	}

	// Step 2: Register member first (using user profile data)
	memberResp, err := h.memberClient.RegisterMember(ctx, access.RegisterMemberRequest{
		Email: resolveResp.Response.Data.Email,
		Name:  resolveResp.Response.Data.Username,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if memberResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	// Step 3: Register organization with memberID (creates org and org-member relationship)
	orgResp, err := h.organizationClient.RegisterOrganization(ctx, access.RegisterOrganizationRequest{
		Email:    resolveResp.Response.Data.Email,
		Name:     resolveResp.Response.Data.Username,
		MemberID: memberResp.Response.Data.MemberID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if orgResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	// Step 4: Issue token
	tokenResp, err := h.authClient.IssueToken(ctx, access.IssueTokenRequest{
		MemberID:       memberResp.Response.Data.MemberID,
		OrganizationID: orgResp.Response.Data.OrganizationID,
		MemberRole:     orgResp.Response.Data.Role,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if tokenResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	// Return user details and access token
	wrapper.Respond(c, wrapper.ResponseOption[RegisterResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &RegisterResponse{
			Username:     resolveResp.Response.Data.Username,
			Email:        resolveResp.Response.Data.Email,
			Role:         string(orgResp.Response.Data.Role),
			ProfileImage: resolveResp.Response.Data.ProfileImage,
			AccessToken:  tokenResp.Response.Data.AccessToken,
		},
	})
}
