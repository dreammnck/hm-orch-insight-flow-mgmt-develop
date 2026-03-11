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
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"

	"hm-orch-insight-flow-mgmt-develop/app/insightflow"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	access_mocks "hm-orch-insight-flow-mgmt-develop/app/insightflow/access/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSuggestObjective(t *testing.T) {

	r := require.New(t)

	type mockArgs struct {
		researchClient         *access_mocks.ResearchClientMock
		personaClient          *access_mocks.PersonaClientMock
		interviewSessionClient *access_mocks.InterviewSessionClientMock
		reportClient           *access_mocks.ReportClientMock
	}

	type args struct {
		ctx context.Context
		req insightflow.SuggestObjectiveRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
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
					SuggestObjective(args.ctx, access.SuggestObjectiveRequest{
						ProductPurpose: "Test Product Purpose",
						PrimaryUser:    "Test Primary User",
						PersonaHelp:    "Test Persona Help",
					}).
					Return(httpclient.Response[app.Response[access.SuggestObjectiveResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.SuggestObjectiveResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.SuggestObjectiveResponse{
								SuggestedObjective: "Test Suggested Objective",
							},
						},
					}, nil)
			},
			args: args{
				req: insightflow.SuggestObjectiveRequest{
					ProductPurpose: "Test Product Purpose",
					PrimaryUser:    "Test Primary User",
					PersonaHelp:    "Test Persona Help",
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
			},
		},
		{
			name: "fail, case invalid request body - missing product purpose",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SuggestObjectiveRequest{
					// missing ProductPurpose
					PrimaryUser: "Test Primary User",
					PersonaHelp: "Test Persona Help",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case invalid request body - missing primary user",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SuggestObjectiveRequest{
					ProductPurpose: "Test Product Purpose",
					// missing PrimaryUser
					PersonaHelp: "Test Persona Help",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case invalid request body - missing persona help",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SuggestObjectiveRequest{
					ProductPurpose: "Test Product Purpose",
					PrimaryUser:    "Test Primary User",
					// missing PersonaHelp
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
			},
		},
		{
			name: "fail, case research client error",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					SuggestObjective(args.ctx, access.SuggestObjectiveRequest{
						ProductPurpose: "Test Product Purpose",
						PrimaryUser:    "Test Primary User",
						PersonaHelp:    "Test Persona Help",
					}).
					Return(httpclient.Response[app.Response[access.SuggestObjectiveResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.SuggestObjectiveRequest{
					ProductPurpose: "Test Product Purpose",
					PrimaryUser:    "Test Primary User",
					PersonaHelp:    "Test Persona Help",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
			},
		},
		{
			name: "fail, case research client http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					SuggestObjective(args.ctx, access.SuggestObjectiveRequest{
						ProductPurpose: "Test Product Purpose",
						PrimaryUser:    "Test Primary User",
						PersonaHelp:    "Test Persona Help",
					}).
					Return(httpclient.Response[app.Response[access.SuggestObjectiveResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.SuggestObjectiveResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SuggestObjectiveRequest{
					ProductPurpose: "Test Product Purpose",
					PrimaryUser:    "Test Primary User",
					PersonaHelp:    "Test Persona Help",
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/research/suggest-objective", &payload)
			req.Header.Set("Content-Type", "application/json")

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
			h.SuggestObjective(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.SuggestObjectiveResponse]
			json.NewDecoder(w.Body).Decode(&resp)

			if tt.want.err {
				r.NotEqual(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			} else {
				r.Equal(http.StatusOK, w.Code)
				r.Equal(tt.want.code, resp.Code)
				r.Equal(tt.want.Message, resp.Message)
			}
		})
	}
}
