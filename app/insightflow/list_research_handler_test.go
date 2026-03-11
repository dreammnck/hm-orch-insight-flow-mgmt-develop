package insightflow_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"gitdev.devops.krungthai.com/starwolf/backend/common/token"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"

	"hm-orch-insight-flow-mgmt-develop/app/insightflow"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	access_mocks "hm-orch-insight-flow-mgmt-develop/app/insightflow/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListResearch(t *testing.T) {

	r := require.New(t)

	organizationID := uuid.New()

	type mockArgs struct {
		researchClient *access_mocks.ResearchClientMock
		personaClient  *access_mocks.PersonaClientMock
	}

	type args struct {
		ctx context.Context
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.ListResearchResponse]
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
				m.researchClient.
					EXPECT().
					ListResearch(args.ctx, access.ListResearchRequest{
						OrganizationID: organizationID,
					}).
					Return(httpclient.Response[app.Response[access.ListResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ListResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.ListResearchResponse{
								Researches: []access.ResearchSummary{
									{
										InsightResearchID:  uuid.New().String(),
										OrganizationID:     organizationID.String(),
										ProductDescription: "Product 1",
										ProductObjective:   "Objective 1",
										Status:             "DRAFT",
									},
									{
										InsightResearchID:  uuid.New().String(),
										OrganizationID:     organizationID.String(),
										ProductDescription: "Product 2",
										ProductObjective:   "Objective 2",
										Status:             "SUBMITTED",
									},
								},
							},
						},
					}, nil)
			},
			args: args{},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.ListResearchResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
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
				data: wrapper.ResponseOption[insightflow.ListResearchResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid organization id format",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.ListResearchResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case research client error",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					ListResearch(args.ctx, access.ListResearchRequest{
						OrganizationID: organizationID,
					}).
					Return(httpclient.Response[app.Response[access.ListResearchResponse]]{}, assert.AnError)
			},
			args: args{},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.ListResearchResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case research client http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					ListResearch(args.ctx, access.ListResearchRequest{
						OrganizationID: organizationID,
					}).
					Return(httpclient.Response[app.Response[access.ListResearchResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.ListResearchResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.ListResearchResponse]{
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
			req := httptest.NewRequest(http.MethodGet, "http://0.0.0.0/api/v1/insight/research/list", nil)
			req.Header.Set("Content-Type", "application/json")

			// Set auth claims in context (skip for auth claims error test)
			if tt.name != "fail, case failed to get auth claims" {
				var orgID string
				if tt.name == "fail, case invalid organization id format" {
					orgID = "invalid-uuid"
				} else {
					orgID = organizationID.String()
				}
				claims := &token.Claims{
					Sub:            uuid.New().String(),
					OrganizationID: orgID,
				}
				ctx.Set("auth_claims", claims)
			}
			ctx.Request = req

			m := mockArgs{
				researchClient: access_mocks.NewResearchClientMock(t),
				personaClient:  access_mocks.NewPersonaClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := insightflow.NewHandler(insightflow.HandlerConfig{
				ResearchClient: m.researchClient,
				PersonaClient:  m.personaClient,
			})

			// Act
			h.ListResearch(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.ListResearchResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
				r.NotNil(resp.Data)
				r.Equal(2, len(resp.Data.Researches))
			}
		})
	}
}
