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
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSaveInterviewSession(t *testing.T) {

	r := require.New(t)

	interviewSessionID := uuid.New().String()
	interviewGroupID := uuid.New().String()
	personaID := uuid.New().String()
	insightResearchID := uuid.New().String()

	type mockArgs struct {
		interviewSessionClient *access_mocks.InterviewSessionClientMock
	}

	type args struct {
		ctx context.Context
		req insightflow.SaveInterviewSessionsRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]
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
				m.interviewSessionClient.
					EXPECT().
					SaveInterviewSessions(args.ctx, mock.MatchedBy(func(req access.SaveInterviewSessionsRequest) bool {
						return req.InterviewSessionID == interviewSessionID &&
							req.InterviewGroupID == interviewGroupID &&
							req.PersonaID == personaID &&
							req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.SaveInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.SaveInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
						Decision: insightflow.Decision{
							Winner:     "option_a",
							Status:     "completed",
							Confidence: 0.95,
						},
						Evidence: []insightflow.Evidence{
							{
								Id:              "evidence-1",
								Flow:            "flow-1",
								Area:            "area-1",
								PersonaReaction: "positive",
								Observation:     "Test observation",
								Impact: insightflow.Impact{
									GoalSupport: "high",
									Severity:    "low",
								},
								Tradeoff: "none",
							},
						},
						Summary: insightflow.Summary{
							AlignWithProductObjective: "aligned",
							OverallRisk:               "low",
							TopReasons:                []string{"reason1", "reason2"},
						},
						Note: "Test note",
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "success, case valid request with multiple evidences",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					SaveInterviewSessions(args.ctx, mock.MatchedBy(func(req access.SaveInterviewSessionsRequest) bool {
						return req.InterviewSessionID == interviewSessionID &&
							len(req.Output.Evidence) == 2
					})).
					Return(httpclient.Response[app.Response[access.SaveInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.SaveInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
						Decision: insightflow.Decision{
							Winner:     "option_b",
							Status:     "completed",
							Confidence: 0.85,
						},
						Evidence: []insightflow.Evidence{
							{
								Id:              "evidence-1",
								Flow:            "flow-1",
								Area:            "area-1",
								PersonaReaction: "positive",
								Observation:     "First observation",
								Impact: insightflow.Impact{
									GoalSupport: "high",
									Severity:    "low",
								},
								Tradeoff: "minimal",
							},
							{
								Id:              "evidence-2",
								Flow:            "flow-2",
								Area:            "area-2",
								PersonaReaction: "negative",
								Observation:     "Second observation",
								Impact: insightflow.Impact{
									GoalSupport: "medium",
									Severity:    "high",
								},
								Tradeoff: "significant",
							},
						},
						Summary: insightflow.Summary{
							AlignWithProductObjective: "partially aligned",
							OverallRisk:               "medium",
							TopReasons:                []string{"reason1", "reason2", "reason3"},
						},
						Note: "Multiple evidences note",
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "success, case valid request with empty evidence",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					SaveInterviewSessions(args.ctx, mock.MatchedBy(func(req access.SaveInterviewSessionsRequest) bool {
						return req.InterviewSessionID == interviewSessionID &&
							len(req.Output.Evidence) == 0
					})).
					Return(httpclient.Response[app.Response[access.SaveInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.SaveInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
						Decision: insightflow.Decision{
							Winner:     "option_a",
							Status:     "pending",
							Confidence: 0.5,
						},
						Evidence: []insightflow.Evidence{},
						Summary: insightflow.Summary{
							AlignWithProductObjective: "unknown",
							OverallRisk:               "unknown",
							TopReasons:                []string{},
						},
						Note: "",
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing interview session id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					// missing InterviewSessionID
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing interview group id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					// missing InterviewGroupID
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing persona id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					// missing PersonaID
					InsightResearchID: insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing insight research id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					// missing InsightResearchID
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid request body - invalid uuid format for interview session id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: "invalid-uuid",
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case interview session client error",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					SaveInterviewSessions(args.ctx, mock.MatchedBy(func(req access.SaveInterviewSessionsRequest) bool {
						return req.InterviewSessionID == interviewSessionID
					})).
					Return(httpclient.Response[app.Response[access.SaveInterviewSessionsResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
						Decision: insightflow.Decision{
							Winner:     "option_a",
							Status:     "completed",
							Confidence: 0.95,
						},
						Evidence: []insightflow.Evidence{},
						Summary: insightflow.Summary{
							AlignWithProductObjective: "aligned",
							OverallRisk:               "low",
							TopReasons:                []string{},
						},
						Note: "",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case interview session client http error code >= 400 (bad request)",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					SaveInterviewSessions(args.ctx, mock.MatchedBy(func(req access.SaveInterviewSessionsRequest) bool {
						return req.InterviewSessionID == interviewSessionID
					})).
					Return(httpclient.Response[app.Response[access.SaveInterviewSessionsResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.SaveInterviewSessionsResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
						Decision: insightflow.Decision{
							Winner:     "option_a",
							Status:     "completed",
							Confidence: 0.95,
						},
						Evidence: []insightflow.Evidence{},
						Summary: insightflow.Summary{
							AlignWithProductObjective: "aligned",
							OverallRisk:               "low",
							TopReasons:                []string{},
						},
						Note: "",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case interview session client http error code >= 400 (not found)",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					SaveInterviewSessions(args.ctx, mock.MatchedBy(func(req access.SaveInterviewSessionsRequest) bool {
						return req.InterviewSessionID == interviewSessionID
					})).
					Return(httpclient.Response[app.Response[access.SaveInterviewSessionsResponse]]{
						Code: http.StatusNotFound,
						Response: app.Response[access.SaveInterviewSessionsResponse]{
							Code:    app.CodeNotFound,
							Message: app.MessageNotFound,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
						Decision: insightflow.Decision{
							Winner:     "option_a",
							Status:     "completed",
							Confidence: 0.95,
						},
						Evidence: []insightflow.Evidence{},
						Summary: insightflow.Summary{
							AlignWithProductObjective: "aligned",
							OverallRisk:               "low",
							TopReasons:                []string{},
						},
						Note: "",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				Message: app.MessageNotFound,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
					HTTPStatus: http.StatusNotFound,
					Code:       app.CodeNotFound,
					Message:    app.MessageNotFound,
				},
			},
		},
		{
			name: "fail, case interview session client http error code >= 400 (internal server error)",
			prepare: func(m mockArgs, args args) {
				m.interviewSessionClient.
					EXPECT().
					SaveInterviewSessions(args.ctx, mock.MatchedBy(func(req access.SaveInterviewSessionsRequest) bool {
						return req.InterviewSessionID == interviewSessionID
					})).
					Return(httpclient.Response[app.Response[access.SaveInterviewSessionsResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.SaveInterviewSessionsResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SaveInterviewSessionsRequest{
					InterviewSessionID: interviewSessionID,
					InterviewGroupID:   interviewGroupID,
					PersonaID:          personaID,
					InsightResearchID:  insightResearchID,
					Output: insightflow.SaveInterviewSessionDetail{
						Mode: "test_mode",
						Decision: insightflow.Decision{
							Winner:     "option_a",
							Status:     "completed",
							Confidence: 0.95,
						},
						Evidence: []insightflow.Evidence{},
						Summary: insightflow.Summary{
							AlignWithProductObjective: "aligned",
							OverallRisk:               "low",
							TopReasons:                []string{},
						},
						Note: "",
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]{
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview-session/save", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				interviewSessionClient: access_mocks.NewInterviewSessionClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := insightflow.NewHandler(insightflow.HandlerConfig{
				InterviewSessionClient: m.interviewSessionClient,
			})

			// Act
			h.SaveInterviewSession(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.SaveInterviewSessionResponse]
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
