package identityflow_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"gitdev.devops.krungthai.com/starwolf/backend/common/token"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"

	"hm-orch-insight-flow-mgmt-develop/app/identityflow"
	"hm-orch-insight-flow-mgmt-develop/app/identityflow/access"
	access_mocks "hm-orch-insight-flow-mgmt-develop/app/identityflow/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetOrganization(t *testing.T) {

	r := require.New(t)

	memberID := uuid.New()
	organizationID := uuid.New()
	now := time.Date(2026, 1, 27, 10, 0, 0, 0, time.Local)
	joinedAt := time.Date(2026, 1, 20, 10, 0, 0, 0, time.Local)

	type mockArgs struct {
		authClient         *access_mocks.AuthClientMock
		memberClient       *access_mocks.MemberClientMock
		organizationClient *access_mocks.OrganizationClientMock
	}

	type args struct {
		ctx context.Context
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[identityflow.GetOrganizationResponse]
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid request",
			prepare: func(m mockArgs, args args) {
				m.organizationClient.
					EXPECT().
					GetCurrent(args.ctx, access.GetCurrentOrganizationRequest{
						MemberID: memberID,
					}).
					Return(httpclient.Response[app.Response[access.GetCurrentOrganizationResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetCurrentOrganizationResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetCurrentOrganizationResponse{
								OrganizationID: organizationID,
								Name:           "Test Organization",
								Status:         access.OrganizationStatusActive,
								Role:           access.OrganizationMemberRoleAdmin,
								JoinedAt:       &joinedAt,
								CreatedAt:      now,
								UpdatedAt:      now,
							},
						},
					}, nil)
			},
			args: args{},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[identityflow.GetOrganizationResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &identityflow.GetOrganizationResponse{
						OrganizationID: organizationID,
						Name:           "Test Organization",
						Status:         access.OrganizationStatusActive,
						Role:           access.OrganizationMemberRoleAdmin,
						JoinedAt:       &joinedAt,
						CreatedAt:      now,
						UpdatedAt:      now,
					},
				},
			},
		},
		{
			name: "fail, case organization client error",
			prepare: func(m mockArgs, args args) {
				m.organizationClient.
					EXPECT().
					GetCurrent(args.ctx, access.GetCurrentOrganizationRequest{
						MemberID: memberID,
					}).
					Return(httpclient.Response[app.Response[access.GetCurrentOrganizationResponse]]{}, assert.AnError)
			},
			args: args{},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.GetOrganizationResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case organization client http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.organizationClient.
					EXPECT().
					GetCurrent(args.ctx, access.GetCurrentOrganizationRequest{
						MemberID: memberID,
					}).
					Return(httpclient.Response[app.Response[access.GetCurrentOrganizationResponse]]{
						Code: http.StatusNotFound,
						Response: app.Response[access.GetCurrentOrganizationResponse]{
							Code:    app.CodeNotFound,
							Message: app.MessageNotFound,
						},
					}, nil)
			},
			args: args{},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				Message: app.MessageNotFound,
				data: wrapper.ResponseOption[identityflow.GetOrganizationResponse]{
					HTTPStatus: http.StatusNotFound,
					Code:       app.CodeNotFound,
					Message:    app.MessageNotFound,
				},
			},
		},
		{
			name: "fail, case failed to get auth claims",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[identityflow.GetOrganizationResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case organization client returns nil data",
			prepare: func(m mockArgs, args args) {
				m.organizationClient.
					EXPECT().
					GetCurrent(args.ctx, access.GetCurrentOrganizationRequest{
						MemberID: memberID,
					}).
					Return(httpclient.Response[app.Response[access.GetCurrentOrganizationResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetCurrentOrganizationResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    nil,
						},
					}, nil)
			},
			args: args{},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.GetOrganizationResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)

			// Arrange
			req := httptest.NewRequest(http.MethodGet, "http://0.0.0.0/api/v1/identity/organization/current", nil)
			req.Header.Set("Content-Type", "application/json")

			// Set auth claims in context (skip for auth claims error test)
			if tt.name != "fail, case failed to get auth claims" {
				claims := &token.Claims{
					Sub:            memberID.String(),
					OrganizationID: organizationID.String(),
				}
				ctx.Set("auth_claims", claims)
			}
			ctx.Request = req

			m := mockArgs{
				authClient:         access_mocks.NewAuthClientMock(t),
				memberClient:       access_mocks.NewMemberClientMock(t),
				organizationClient: access_mocks.NewOrganizationClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := identityflow.NewHandler(identityflow.HandlerConfig{
				AuthClient:         m.authClient,
				MemberClient:       m.memberClient,
				OrganizationClient: m.organizationClient,
			})

			// Act
			h.GetOrganization(ctx)

			// Assert
			var resp wrapper.ResponseOption[identityflow.GetOrganizationResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
				r.Equal(tt.want.data.Data.OrganizationID, resp.Data.OrganizationID)
				r.Equal(tt.want.data.Data.Name, resp.Data.Name)
				r.Equal(tt.want.data.Data.Status, resp.Data.Status)
				r.Equal(tt.want.data.Data.Role, resp.Data.Role)
			}
		})
	}
}
