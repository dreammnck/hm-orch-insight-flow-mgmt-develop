package registerflow_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/registerflow"
	"hm-orch-insight-flow-mgmt-develop/app/registerflow/access"
	access_mocks "hm-orch-insight-flow-mgmt-develop/app/registerflow/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRegister(t *testing.T) {
	r := require.New(t)

	memberID := uuid.New()
	organizationID := uuid.New()

	type mockArgs struct {
		authClient         *access_mocks.AuthClientMock
		memberClient       *access_mocks.MemberClientMock
		organizationClient *access_mocks.OrganizationClientMock
	}

	type args struct {
		ctx context.Context
		req registerflow.RegisterRequest
	}

	type want struct {
		err        bool
		httpStatus int
		code       app.Code
		message    string
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid new user registration",
			prepare: func(m mockArgs, args args) {
				// Step 1: ResolveIdentity returns new user
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: args.req.GoogleAccessToken,
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:     false,
								Email:        "newuser@example.com",
								Username:     "New User",
								ProfileImage: "https://example.com/profile.jpg",
							},
						},
					}, nil)

				// Step 2: RegisterMember
				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, access.RegisterMemberRequest{
						Email: "newuser@example.com",
						Name:  "New User",
					}).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterMemberResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.RegisterMemberResponse{
								MemberID: memberID,
							},
						},
					}, nil)

				// Step 3: RegisterOrganization
				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, access.RegisterOrganizationRequest{
						Email:    "newuser@example.com",
						Name:     "New User",
						MemberID: memberID,
					}).
					Return(httpclient.Response[app.Response[access.RegisterOrganizationResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterOrganizationResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.RegisterOrganizationResponse{
								OrganizationID: organizationID,
								MemberID:       memberID,
								Role:           "ADMIN",
							},
						},
					}, nil)

				// Step 4: IssueToken
				m.authClient.
					EXPECT().
					IssueToken(args.ctx, access.IssueTokenRequest{
						MemberID:       memberID,
						OrganizationID: organizationID,
						MemberRole:     "ADMIN",
					}).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.IssueTokenResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.IssueTokenResponse{
								AccessToken: "test_access_token",
							},
						},
					}, nil)
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        false,
				httpStatus: http.StatusOK,
				code:       app.CodeSuccess,
				message:    string(app.MessageSuccess),
			},
		},
		{
			name: "fail, case user already exists (isMember: true)",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: args.req.GoogleAccessToken,
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:       true,
								MemberID:       memberID,
								Email:          "existing@example.com",
								Username:       "Existing User",
								OrganizationID: organizationID,
							},
						},
					}, nil)
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusConflict,
				code:       app.CodeBadRequest,
				message:    string(app.MessageBadRequest),
			},
		},
		{
			name: "fail, case invalid Google token (HTTP 401)",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: args.req.GoogleAccessToken,
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusUnauthorized,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeUnauthorized,
							Message: "Invalid or expired Google access token",
						},
					}, nil)
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "invalid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusUnauthorized,
				code:       app.CodeUnauthorized,
				message:    "Invalid or expired Google access token",
			},
		},
		{
			name: "fail, case ResolveIdentity client error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: args.req.GoogleAccessToken,
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{}, errors.New("network error"))
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
		{
			name: "fail, case RegisterMember error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: args.req.GoogleAccessToken,
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:     false,
								Email:        "newuser@example.com",
								Username:     "New User",
								ProfileImage: "https://example.com/profile.jpg",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{}, errors.New("database error"))
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
		{
			name: "fail, case missing request body",
			prepare: func(m mockArgs, args args) {
				// no calls
			},
			args: args{
				req: registerflow.RegisterRequest{
					// missing GoogleAccessToken
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusBadRequest,
				code:       app.CodeBadRequest,
				message:    string(app.MessageBadRequest),
			},
		},
		{
			name: "fail, case ResolveIdentity HTTP error >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: args.req.GoogleAccessToken,
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
		{
			name: "fail, case RegisterMember HTTP error >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: args.req.GoogleAccessToken,
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:     false,
								Email:        "newuser@example.com",
								Username:     "New User",
								ProfileImage: "https://example.com/profile.jpg",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.RegisterMemberResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
		{
			name: "fail, case RegisterOrganization client error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Email:    "newuser@example.com",
								Username: "New User",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterMemberResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    &access.RegisterMemberResponse{MemberID: memberID},
						},
					}, nil)

				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterOrganizationResponse]]{}, errors.New("database error"))
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
		{
			name: "fail, case RegisterOrganization HTTP error >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Email:    "newuser@example.com",
								Username: "New User",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterMemberResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    &access.RegisterMemberResponse{MemberID: memberID},
						},
					}, nil)

				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterOrganizationResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.RegisterOrganizationResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
		{
			name: "fail, case IssueToken client error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Email:    "newuser@example.com",
								Username: "New User",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterMemberResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    &access.RegisterMemberResponse{MemberID: memberID},
						},
					}, nil)

				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterOrganizationResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterOrganizationResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.RegisterOrganizationResponse{
								OrganizationID: organizationID,
								MemberID:       memberID,
								Role:           "ADMIN",
							},
						},
					}, nil)

				m.authClient.
					EXPECT().
					IssueToken(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{}, errors.New("token service error"))
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
		{
			name: "fail, case IssueToken HTTP error >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Email:    "newuser@example.com",
								Username: "New User",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterMemberResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    &access.RegisterMemberResponse{MemberID: memberID},
						},
					}, nil)

				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.RegisterOrganizationResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.RegisterOrganizationResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.RegisterOrganizationResponse{
								OrganizationID: organizationID,
								MemberID:       memberID,
								Role:           "ADMIN",
							},
						},
					}, nil)

				m.authClient.
					EXPECT().
					IssueToken(args.ctx, mock.Anything).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.IssueTokenResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: registerflow.RegisterRequest{
					GoogleAccessToken: "valid_google_access_token",
				},
			},
			want: want{
				err:        true,
				httpStatus: http.StatusInternalServerError,
				code:       app.CodeInternalError,
				message:    string(app.MessageInternalError),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)

			// Arrange
			var payload bytes.Buffer
			json.NewEncoder(&payload).Encode(tt.args.req)

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/register-flow/register", &payload)
			req.Header.Set("Content-Type", "application/json")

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

			h := registerflow.NewHandler(registerflow.HandlerConfig{
				AuthClient:         m.authClient,
				MemberClient:       m.memberClient,
				OrganizationClient: m.organizationClient,
			})

			// Act
			h.Register(ctx)

			// Assert
			var resp wrapper.ResponseOption[registerflow.RegisterResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			r.Equal(tt.want.httpStatus, w.Code)
			r.Equal(tt.want.code, resp.Code)
			r.Equal(tt.want.message, string(resp.Message))

			if !tt.want.err {
				r.NotNil(resp.Data)
				r.NotEmpty(resp.Data.AccessToken)
				r.NotEmpty(resp.Data.Email)
				r.NotEmpty(resp.Data.Username)
			}
		})
	}
}
