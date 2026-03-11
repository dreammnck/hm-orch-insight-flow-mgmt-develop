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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestStartInterview(t *testing.T) {

	r := require.New(t)

	organizationID := uuid.New()
	insightResearchID := uuid.New()
	personaID := uuid.New()
	personaID2 := uuid.New()

	type mockArgs struct {
		researchClient       *access_mocks.ResearchClientMock
		personaClient        *access_mocks.PersonaClientMock
		interviewGroupClient *access_mocks.InterviewGroupClientMock
	}

	type args struct {
		ctx            context.Context
		req            insightflow.StartInterviewRequest
		skipAuthClaims bool
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.StartInterviewResponse]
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
				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetPersonaResponse{
								Persona: access.Persona{
									PersonaID:              personaID.String(),
									InsightResearchID:      insightResearchID.String(),
									PersonaDescription:     "Test persona description",
									Goals:                  []string{"goal1", "goal2"},
									FrustrationsPainPoints: []string{"fructuation1"},
									ProductUsageBehaviors:  []string{"behavior1", "behavior2"},
								},
							},
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroups(args.ctx, mock.MatchedBy(func(req access.StartInterviewGroupsRequest) bool {
						return req.InsightResearchID == insightResearchID &&
							len(req.InterviewGroupDetail) == 1 &&
							req.InterviewGroupDetail[0].PersonaID == personaID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PROCESSING_INTERVIEW",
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
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "success, case valid request with multiple personas",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetPersonaResponse{
								Persona: access.Persona{
									PersonaID:              personaID.String(),
									InsightResearchID:      insightResearchID.String(),
									PersonaDescription:     "Test persona 1",
									Goals:                  []string{"goal1"},
									FrustrationsPainPoints: []string{"fructuation1"},
									ProductUsageBehaviors:  []string{"behavior1"},
								},
							},
						},
					}, nil)

				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID2,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetPersonaResponse{
								Persona: access.Persona{
									PersonaID:              personaID2.String(),
									InsightResearchID:      insightResearchID.String(),
									PersonaDescription:     "Test persona 2",
									Goals:                  []string{"goal2"},
									FrustrationsPainPoints: []string{"fructuation2"},
									ProductUsageBehaviors:  []string{"behavior2"},
								},
							},
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroups(args.ctx, mock.MatchedBy(func(req access.StartInterviewGroupsRequest) bool {
						return req.InsightResearchID == insightResearchID &&
							len(req.InterviewGroupDetail) == 2
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PROCESSING_INTERVIEW",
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
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 3,
						},
						{
							PersonaID:  personaID2.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing insight research id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.StartInterviewRequest{
					// missing InsightResearchID
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing persona list",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					// missing PersonaList
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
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
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
				skipAuthClaims: true,
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case persona client error",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case interview group client error",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetPersonaResponse{
								Persona: access.Persona{
									PersonaID:              personaID.String(),
									InsightResearchID:      insightResearchID.String(),
									PersonaDescription:     "Test persona",
									Goals:                  []string{"goal1"},
									FrustrationsPainPoints: []string{"fructuation1"},
									ProductUsageBehaviors:  []string{"behavior1"},
								},
							},
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroups(args.ctx, mock.MatchedBy(func(req access.StartInterviewGroupsRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case interview group client http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetPersonaResponse{
								Persona: access.Persona{
									PersonaID:              personaID.String(),
									InsightResearchID:      insightResearchID.String(),
									PersonaDescription:     "Test persona",
									Goals:                  []string{"goal1"},
									FrustrationsPainPoints: []string{"fructuation1"},
									ProductUsageBehaviors:  []string{"behavior1"},
								},
							},
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroups(args.ctx, mock.MatchedBy(func(req access.StartInterviewGroupsRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						},
					}, nil)
			},
			args: args{
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case research client update stage error",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetPersonaResponse{
								Persona: access.Persona{
									PersonaID:              personaID.String(),
									InsightResearchID:      insightResearchID.String(),
									PersonaDescription:     "Test persona",
									Goals:                  []string{"goal1"},
									FrustrationsPainPoints: []string{"fructuation1"},
									ProductUsageBehaviors:  []string{"behavior1"},
								},
							},
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroups(args.ctx, mock.MatchedBy(func(req access.StartInterviewGroupsRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PROCESSING_INTERVIEW",
					}).
					Return(httpclient.Response[app.Response[access.UpdateResearchStageResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case research client update stage http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetPersonaResponse{
								Persona: access.Persona{
									PersonaID:              personaID.String(),
									InsightResearchID:      insightResearchID.String(),
									PersonaDescription:     "Test persona",
									Goals:                  []string{"goal1"},
									FrustrationsPainPoints: []string{"fructuation1"},
									ProductUsageBehaviors:  []string{"behavior1"},
								},
							},
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					StartInterviewGroups(args.ctx, mock.MatchedBy(func(req access.StartInterviewGroupsRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PROCESSING_INTERVIEW",
					}).
					Return(httpclient.Response[app.Response[access.UpdateResearchStageResponse]]{
						Code: http.StatusNotFound,
						Response: app.Response[access.UpdateResearchStageResponse]{
							Code:    app.CodeNotFound,
							Message: app.MessageNotFound,
						},
					}, nil)
			},
			args: args{
				req: insightflow.StartInterviewRequest{
					InsightResearchID: insightResearchID.String(),
					PersonaList: []insightflow.PersonaList{
						{
							PersonaID:  personaID.String(),
							UserAmount: 5,
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				Message: app.MessageNotFound,
				data: wrapper.ResponseOption[insightflow.StartInterviewResponse]{
					HTTPStatus: http.StatusNotFound,
					Code:       app.CodeNotFound,
					Message:    app.MessageNotFound,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/interview/start", &payload)
			req.Header.Set("Content-Type", "application/json")

			// Set auth claims in context (skip for auth claims error test)
			if !tt.args.skipAuthClaims {
				claims := &token.Claims{
					Sub:            uuid.New().String(),
					OrganizationID: organizationID.String(),
				}
				ctx.Set("auth_claims", claims)
			}
			ctx.Request = req

			m := mockArgs{
				researchClient:       access_mocks.NewResearchClientMock(t),
				personaClient:        access_mocks.NewPersonaClientMock(t),
				interviewGroupClient: access_mocks.NewInterviewGroupClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := insightflow.NewHandler(insightflow.HandlerConfig{
				ResearchClient:       m.researchClient,
				PersonaClient:        m.personaClient,
				InterviewGroupClient: m.interviewGroupClient,
			})

			// Act
			h.StartInterview(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.StartInterviewResponse]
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
