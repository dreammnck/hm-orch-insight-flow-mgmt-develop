package insightflow_test

import (
	"bytes"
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

func TestSubmitResearch(t *testing.T) {

	r := require.New(t)

	organizationID := uuid.New()
	insightResearchID := uuid.New()

	type mockArgs struct {
		researchClient *access_mocks.ResearchClientMock
		personaClient  *access_mocks.PersonaClientMock
	}

	type args struct {
		ctx context.Context
		req insightflow.SubmitResearchRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.SubmitResearchResponse]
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
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "SUBMIT",
					}).
					Return(httpclient.Response[app.Response[access.UpdateResearchStageResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.UpdateResearchStageResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SubmitResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.SubmitResearchResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &insightflow.SubmitResearchResponse{
						InsightResearchID: insightResearchID,
						Status:            "SUBMIT",
					},
				},
			},
		},
		{
			name: "fail, case invalid request body - missing insight research id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SubmitResearchRequest{
					// missing InsightResearchID
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SubmitResearchResponse]{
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
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "SUBMIT",
					}).
					Return(httpclient.Response[app.Response[access.UpdateResearchStageResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.SubmitResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.SubmitResearchResponse]{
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
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "SUBMIT",
					}).
					Return(httpclient.Response[app.Response[access.UpdateResearchStageResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.UpdateResearchStageResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SubmitResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SubmitResearchResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case failed to get auth claims",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SubmitResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SubmitResearchResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/submit", &payload)
			req.Header.Set("Content-Type", "application/json")

			// Set auth claims in context (skip for auth claims error test)
			if tt.name != "fail, case failed to get auth claims" {
				claims := &token.Claims{
					Sub:            uuid.New().String(),
					OrganizationID: organizationID.String(),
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
			h.SubmitResearch(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.SubmitResearchResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
				r.Equal(tt.want.data.Data.InsightResearchID, resp.Data.InsightResearchID)
				r.Equal(tt.want.data.Data.Status, resp.Data.Status)
			}
		})
	}
}
