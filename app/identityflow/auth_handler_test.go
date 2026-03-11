package identityflow_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"

	"hm-orch-insight-flow-mgmt-develop/app/identityflow"
	"hm-orch-insight-flow-mgmt-develop/app/identityflow/access"
	access_mocks "hm-orch-insight-flow-mgmt-develop/app/identityflow/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthenticate(t *testing.T) {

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
		req identityflow.AuthRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[identityflow.AuthResponse]
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case valid google access token",
			prepare: func(m mockArgs, args args) {
				// Step 1: ResolveIdentity
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:       true,
								MemberID:       memberID,
								Username:       "testuser",
								Email:          "test@example.com",
								HashedEmail:    "hashed_email",
								Status:         access.MemberStatusActive,
								OrganizationID: organizationID,
								Role:           access.OrganizationMemberRoleAdmin,
								ProfileImage:   "https://example.com/profile.jpg",
							},
						},
					}, nil)

				// Step 2: IssueToken
				m.authClient.
					EXPECT().
					IssueToken(args.ctx, access.IssueTokenRequest{
						MemberID:       memberID,
						OrganizationID: organizationID,
						MemberRole:     access.OrganizationMemberRoleAdmin,
					}).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.IssueTokenResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.IssueTokenResponse{
								AccessToken: "valid.jwt.token",
							},
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &identityflow.AuthResponse{
						Username:     "testuser",
						Email:        "test@example.com",
						Role:         access.OrganizationMemberRoleAdmin,
						ProfileImage: "https://example.com/profile.jpg",
						AccessToken:  "valid.jwt.token",
					},
				},
			},
		},
		{
			name: "fail, case invalid request body - missing google access token",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: identityflow.AuthRequest{
					// missing GoogleAccessToken
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "success, case new member (not yet registered)",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Username: "newuser",
								Email:    "new@example.com",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, access.RegisterMemberRequest{
						Email: "new@example.com",
						Name:  "newuser",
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

				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, access.RegisterOrganizationRequest{
						Email:    "new@example.com",
						Name:     "newuser",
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
								Role:           string(access.OrganizationMemberRoleAdmin),
							},
						},
					}, nil)

				m.authClient.
					EXPECT().
					IssueToken(args.ctx, access.IssueTokenRequest{
						MemberID:       memberID,
						OrganizationID: organizationID,
						MemberRole:     access.OrganizationMemberRoleAdmin,
					}).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.IssueTokenResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.IssueTokenResponse{
								AccessToken: "new.jwt.token",
							},
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &identityflow.AuthResponse{
						AccessToken: "new.jwt.token",
					},
				},
			},
		},
		{
			name: "fail, case register member client error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Username: "newuser",
								Email:    "new@example.com",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, access.RegisterMemberRequest{
						Email: "new@example.com",
						Name:  "newuser",
					}).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{}, assert.AnError)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case register member http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Username: "newuser",
								Email:    "new@example.com",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, access.RegisterMemberRequest{
						Email: "new@example.com",
						Name:  "newuser",
					}).
					Return(httpclient.Response[app.Response[access.RegisterMemberResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.RegisterMemberResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case register organization client error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Username: "newuser",
								Email:    "new@example.com",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, access.RegisterMemberRequest{
						Email: "new@example.com",
						Name:  "newuser",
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

				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, access.RegisterOrganizationRequest{
						Email:    "new@example.com",
						Name:     "newuser",
						MemberID: memberID,
					}).
					Return(httpclient.Response[app.Response[access.RegisterOrganizationResponse]]{}, assert.AnError)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case register organization http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember: false,
								Username: "newuser",
								Email:    "new@example.com",
							},
						},
					}, nil)

				m.memberClient.
					EXPECT().
					RegisterMember(args.ctx, access.RegisterMemberRequest{
						Email: "new@example.com",
						Name:  "newuser",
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

				m.organizationClient.
					EXPECT().
					RegisterOrganization(args.ctx, access.RegisterOrganizationRequest{
						Email:    "new@example.com",
						Name:     "newuser",
						MemberID: memberID,
					}).
					Return(httpclient.Response[app.Response[access.RegisterOrganizationResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.RegisterOrganizationResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case resolve identity client error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{}, assert.AnError)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case resolve identity http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "invalid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusUnauthorized,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeUnauthorized,
							Message: app.MessageUnauthorized,
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "invalid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeUnauthorized,
				Message: app.MessageUnauthorized,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusUnauthorized,
					Code:       app.CodeUnauthorized,
					Message:    app.MessageUnauthorized,
				},
			},
		},
		{
			name: "fail, case resolve identity returns nil data",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    nil,
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case issue token client error",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:       true,
								MemberID:       memberID,
								Username:       "testuser",
								Email:          "test@example.com",
								HashedEmail:    "hashed_email",
								Status:         access.MemberStatusActive,
								OrganizationID: organizationID,
								Role:           access.OrganizationMemberRoleAdmin,
								ProfileImage:   "https://example.com/profile.jpg",
							},
						},
					}, nil)

				m.authClient.
					EXPECT().
					IssueToken(args.ctx, access.IssueTokenRequest{
						MemberID:       memberID,
						OrganizationID: organizationID,
						MemberRole:     access.OrganizationMemberRoleAdmin,
					}).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{}, assert.AnError)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case issue token http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:       true,
								MemberID:       memberID,
								Username:       "testuser",
								Email:          "test@example.com",
								HashedEmail:    "hashed_email",
								Status:         access.MemberStatusActive,
								OrganizationID: organizationID,
								Role:           access.OrganizationMemberRoleAdmin,
								ProfileImage:   "https://example.com/profile.jpg",
							},
						},
					}, nil)

				m.authClient.
					EXPECT().
					IssueToken(args.ctx, access.IssueTokenRequest{
						MemberID:       memberID,
						OrganizationID: organizationID,
						MemberRole:     access.OrganizationMemberRoleAdmin,
					}).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.IssueTokenResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case issue token returns nil data",
			prepare: func(m mockArgs, args args) {
				m.authClient.
					EXPECT().
					ResolveIdentity(args.ctx, access.ResolveIdentityRequest{
						GoogleAccessToken: "valid_google_token",
					}).
					Return(httpclient.Response[app.Response[access.ResolveIdentityResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ResolveIdentityResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ResolveIdentityResponse{
								IsMember:       true,
								MemberID:       memberID,
								Username:       "testuser",
								Email:          "test@example.com",
								HashedEmail:    "hashed_email",
								Status:         access.MemberStatusActive,
								OrganizationID: organizationID,
								Role:           access.OrganizationMemberRoleAdmin,
								ProfileImage:   "https://example.com/profile.jpg",
							},
						},
					}, nil)

				m.authClient.
					EXPECT().
					IssueToken(args.ctx, access.IssueTokenRequest{
						MemberID:       memberID,
						OrganizationID: organizationID,
						MemberRole:     access.OrganizationMemberRoleAdmin,
					}).
					Return(httpclient.Response[app.Response[access.IssueTokenResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.IssueTokenResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    nil,
						},
					}, nil)
			},
			args: args{
				req: identityflow.AuthRequest{
					GoogleAccessToken: "valid_google_token",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[identityflow.AuthResponse]{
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
			var payload bytes.Buffer
			json.NewEncoder(&payload).Encode(tt.args.req)

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/identity/auth", &payload)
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

			h := identityflow.NewHandler(identityflow.HandlerConfig{
				AuthClient:         m.authClient,
				MemberClient:       m.memberClient,
				OrganizationClient: m.organizationClient,
			})

			// Act
			h.Authenticate(ctx)

			// Assert
			var resp wrapper.ResponseOption[identityflow.AuthResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
				r.Equal(tt.want.data.Data.Username, resp.Data.Username)
				r.Equal(tt.want.data.Data.Email, resp.Data.Email)
				r.Equal(tt.want.data.Data.AccessToken, resp.Data.AccessToken)
			}
		})
	}
}
