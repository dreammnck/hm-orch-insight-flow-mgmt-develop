package identityflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/identityflow/access"
	"github.com/gin-gonic/gin"
)

type AuthRequest struct {
	GoogleAccessToken string `json:"googleAccessToken" binding:"required"`
}

type AuthResponse struct {
	Username     string                            `json:"username"`
	Email        string                            `json:"email"`
	Role         access.OrganizationMemberRoleType `json:"role"`
	ProfileImage string                            `json:"profileImage"`
	AccessToken  string                            `json:"accessToken"`
}

func (h *handler) Authenticate(c *gin.Context) {
	ctx := c.Request.Context()

	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	// Step 1: Call resolve-identity
	resolveResp, err := h.authClient.ResolveIdentity(ctx, access.ResolveIdentityRequest{
		GoogleAccessToken: req.GoogleAccessToken,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if resolveResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
			HTTPStatus: resolveResp.Code,
			Code:       resolveResp.Response.Code,
			Message:    resolveResp.Response.Message,
		})
		return
	}

	if resolveResp.Response.Data == nil {
		wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	var identity *access.ResolveIdentityResponse

	if !resolveResp.Response.Data.IsMember {
		// Step 2: Register member first (using user profile data)
		memberResp, err := h.memberClient.RegisterMember(ctx, access.RegisterMemberRequest{
			Email: resolveResp.Response.Data.Email,
			Name:  resolveResp.Response.Data.Username,
		})
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				Err:        err,
			})
			return
		}

		if memberResp.Code >= 400 {
			wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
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
			wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				Err:        err,
			})
			return
		}

		if orgResp.Code >= 400 {
			wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
			})
			return
		}
		identity = &access.ResolveIdentityResponse{
			MemberID:       memberResp.Response.Data.MemberID,
			OrganizationID: orgResp.Response.Data.OrganizationID,
			Role:           access.OrganizationMemberRoleType(orgResp.Response.Data.Role),
		}
	} else {
		identity = resolveResp.Response.Data
	}

	// Step 2: Call issue-token
	issueResp, err := h.authClient.IssueToken(ctx, access.IssueTokenRequest{
		MemberID:       identity.MemberID,
		OrganizationID: identity.OrganizationID,
		MemberRole:     identity.Role,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if issueResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
			HTTPStatus: issueResp.Code,
			Code:       issueResp.Response.Code,
			Message:    issueResp.Response.Message,
		})
		return
	}

	if issueResp.Response.Data == nil {
		wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	tokenData := issueResp.Response.Data

	// Step 3: Return combined response
	wrapper.Respond(c, wrapper.ResponseOption[AuthResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &AuthResponse{
			Username:     identity.Username,
			Email:        identity.Email,
			Role:         identity.Role,
			ProfileImage: identity.ProfileImage,
			AccessToken:  tokenData.AccessToken,
		},
	})
}
