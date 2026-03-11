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

func TestGetResearch(t *testing.T) {

	r := require.New(t)

	organizationID := uuid.New()
	insightResearchID := uuid.New()

	type mockArgs struct {
		researchClient         *access_mocks.ResearchClientMock
		personaClient          *access_mocks.PersonaClientMock
		interviewSessionClient *access_mocks.InterviewSessionClientMock
		reportClient           *access_mocks.ReportClientMock
	}

	type args struct {
		ctx context.Context
		req insightflow.GetResearchRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.GetResearchResponse]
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
					GetResearch(args.ctx, access.GetResearchRequest{
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								InsightResearchID:  insightResearchID,
								OrganizationID:     organizationID,
								ProductDescription: "Test Product",
								ProductObjective:   "Test Objective",
								Status:             "DRAFT",
							},
						},
					}, nil)

				m.personaClient.
					EXPECT().
					ListPersonas(args.ctx, access.ListPersonasRequest{
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.ListPersonasResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ListPersonasResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    &access.ListPersonasResponse{Personas: []access.Persona{}},
						},
					}, nil)
			},
			args: args{
				req: insightflow.GetResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.GetResearchResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &insightflow.GetResearchResponse{
						ProductDescription: "Test Product",
						ProductObjective:   "Test Objective",
						Status:             "DRAFT",
						PersonaList:        nil,
						ReportDetail:       insightflow.ReportDetail{},
					},
				},
			},
		},
		{
			name: "success, case interview completed",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, access.GetResearchRequest{
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								InsightResearchID:  insightResearchID,
								OrganizationID:     organizationID,
								ProductDescription: "Test Product",
								ProductObjective:   "Test Objective",
								Status:             "INTERVIEW_COMPLETED",
							},
						},
					}, nil)

				m.personaClient.
					EXPECT().
					ListPersonas(args.ctx, access.ListPersonasRequest{
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.ListPersonasResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ListPersonasResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    &access.ListPersonasResponse{Personas: []access.Persona{}},
						},
					}, nil)

				m.reportClient.
					EXPECT().
					GetReportByInsightResearchId(args.ctx, access.GetReportRequest{
						InsightResearchId: "019c17ad-fd7a-7197-8b40-f00768337453", // Hardcoded mock ID
					}).
					Return(httpclient.Response[app.Response[access.GetReportResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetReportResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetReportResponse{
								InsightReport: access.GetReportResponseData{
									InsightReportId: "report-id",
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					ListInterviewSessions(args.ctx, access.ListInterviewSessionsRequest{
						InsightResearchID: insightResearchID.String(),
					}).
					Return(httpclient.Response[app.Response[access.ListInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.ListInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data:    &access.ListInterviewSessionsResponse{InterviewSessions: []access.InterviewSessionDetail{}},
						},
					}, nil)
			},
			args: args{
				req: insightflow.GetResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.GetResearchResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
					Data: &insightflow.GetResearchResponse{
						ProductDescription: "Test Product",
						ProductObjective:   "Test Objective",
						Status:             "INTERVIEW_COMPLETED",
						PersonaList:        nil,
						ReportDetail: insightflow.ReportDetail{
							InsightReportId: "report-id",
							KeyInsights:     []insightflow.KeyInsight{},
						},
						InterviewSessions: []insightflow.InterviewSessionDetail{},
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
				req: insightflow.GetResearchRequest{
					// missing InsightResearchID
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.GetResearchResponse]{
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
					GetResearch(args.ctx, access.GetResearchRequest{
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.GetResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.GetResearchResponse]{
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
					GetResearch(args.ctx, access.GetResearchRequest{
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusNotFound,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeNotFound,
							Message: app.MessageNotFound,
						},
					}, nil)
			},
			args: args{
				req: insightflow.GetResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				Message: app.MessageNotFound,
				data: wrapper.ResponseOption[insightflow.GetResearchResponse]{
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
			args: args{
				req: insightflow.GetResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.GetResearchResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case organization id mismatch - forbidden",
			prepare: func(m mockArgs, args args) {
				differentOrgID := uuid.New()
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, access.GetResearchRequest{
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								InsightResearchID:  insightResearchID,
								OrganizationID:     differentOrgID, // Different organization
								ProductDescription: "Test Product",
								ProductObjective:   "Test Objective",
								Status:             "DRAFT",
							},
						},
					}, nil)
			},
			args: args{
				req: insightflow.GetResearchRequest{
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeForbidden,
				Message: app.MessageForbidden,
				data: wrapper.ResponseOption[insightflow.GetResearchResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeForbidden,
					Message:    app.MessageForbidden,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/get", &payload)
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
				researchClient:         access_mocks.NewResearchClientMock(t),
				personaClient:          access_mocks.NewPersonaClientMock(t),
				interviewSessionClient: access_mocks.NewInterviewSessionClientMock(t),
				reportClient:           access_mocks.NewReportClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := insightflow.NewHandler(insightflow.HandlerConfig{
				ResearchClient:         m.researchClient,
				PersonaClient:          m.personaClient,
				InterviewSessionClient: m.interviewSessionClient,
				ReportClient:           m.reportClient,
			})

			// Act
			h.GetResearch(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.GetResearchResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
				r.Equal(tt.want.data.Data.ProductDescription, resp.Data.ProductDescription)
				r.Equal(tt.want.data.Data.ProductObjective, resp.Data.ProductObjective)
				r.Equal(tt.want.data.Data.Status, resp.Data.Status)
			}
		})
	}
}
