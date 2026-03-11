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

func TestSavePersona(t *testing.T) {

	r := require.New(t)

	organizationID := uuid.New()
	insightResearchID := uuid.New()

	type mockArgs struct {
		researchClient *access_mocks.ResearchClientMock
		personaClient  *access_mocks.PersonaClientMock
	}

	type args struct {
		ctx context.Context
		req insightflow.SavePersonaRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.SavePersonaResponse]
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
					BulkCreatePersonas(args.ctx, mock.MatchedBy(func(req access.BulkCreatePersonasRequest) bool {
						return req.InsightResearchID == insightResearchID &&
							len(req.Personas) == 1 &&
							req.Personas[0].PersonaDescription == "Test persona"
					})).
					Return(httpclient.Response[app.Response[access.BulkCreatePersonasResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreatePersonasResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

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
								InsightResearchID: insightResearchID,
								OrganizationID:    organizationID,
							},
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PERSONA_GENERATED",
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
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Test Persona",
							AgeRange:               "25-35",
							PersonaDescription:     "Test persona",
							Goals:                  []string{"Goal 1", "Goal 2"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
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
					BulkCreatePersonas(args.ctx, mock.MatchedBy(func(req access.BulkCreatePersonasRequest) bool {
						return req.InsightResearchID == insightResearchID &&
							len(req.Personas) == 2
					})).
					Return(httpclient.Response[app.Response[access.BulkCreatePersonasResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreatePersonasResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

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
								InsightResearchID: insightResearchID,
								OrganizationID:    organizationID,
							},
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PERSONA_GENERATED",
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
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Persona 1",
							AgeRange:               "25-35",
							PersonaDescription:     "Persona 1",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
						{
							ImageKey:               "image-key-2",
							PersonaName:            "Persona 2",
							AgeRange:               "35-45",
							PersonaDescription:     "Persona 2",
							Goals:                  []string{"Goal 2"},
							FrustrationsPainPoints: []string{"Frustration 2"},
							ProductUsageBehaviors:  []string{"Behavior 2"},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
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
				req: insightflow.SavePersonaRequest{
					// missing InsightResearchID
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Test Persona",
							AgeRange:               "25-35",
							PersonaDescription:     "Test persona",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing personas",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					// missing Personas
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case persona client error",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					BulkCreatePersonas(args.ctx, mock.MatchedBy(func(req access.BulkCreatePersonasRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreatePersonasResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Test Persona",
							AgeRange:               "25-35",
							PersonaDescription:     "Test persona",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case persona client http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					BulkCreatePersonas(args.ctx, mock.MatchedBy(func(req access.BulkCreatePersonasRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreatePersonasResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.BulkCreatePersonasResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						},
					}, nil)
			},
			args: args{
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Test Persona",
							AgeRange:               "25-35",
							PersonaDescription:     "Test persona",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case research client error",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					BulkCreatePersonas(args.ctx, mock.MatchedBy(func(req access.BulkCreatePersonasRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreatePersonasResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreatePersonasResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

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
								InsightResearchID: insightResearchID,
								OrganizationID:    organizationID,
							},
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PERSONA_GENERATED",
					}).
					Return(httpclient.Response[app.Response[access.UpdateResearchStageResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Test Persona",
							AgeRange:               "25-35",
							PersonaDescription:     "Test persona",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case research client http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					BulkCreatePersonas(args.ctx, mock.MatchedBy(func(req access.BulkCreatePersonasRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreatePersonasResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreatePersonasResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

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
								InsightResearchID: insightResearchID,
								OrganizationID:    organizationID,
							},
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PERSONA_GENERATED",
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
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Test Persona",
							AgeRange:               "25-35",
							PersonaDescription:     "Test persona",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "success, case without auth claims",
			prepare: func(m mockArgs, args args) {
				m.personaClient.
					EXPECT().
					BulkCreatePersonas(args.ctx, mock.MatchedBy(func(req access.BulkCreatePersonasRequest) bool {
						return req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreatePersonasResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreatePersonasResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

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
								InsightResearchID: insightResearchID,
								OrganizationID:    organizationID,
							},
						},
					}, nil)

				m.researchClient.
					EXPECT().
					UpdateResearchStage(args.ctx, access.UpdateResearchStageRequest{
						InsightResearchID: insightResearchID,
						OrganizationID:    organizationID,
						NewStage:          "PERSONA_GENERATED",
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
				req: insightflow.SavePersonaRequest{
					InsightResearchID: insightResearchID,
					Personas: []insightflow.PersonaRequest{
						{
							ImageKey:               "image-key-1",
							PersonaName:            "Test Persona",
							AgeRange:               "25-35",
							PersonaDescription:     "Test persona",
							Goals:                  []string{"Goal 1"},
							FrustrationsPainPoints: []string{"Frustration 1"},
							ProductUsageBehaviors:  []string{"Behavior 1"},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.SavePersonaResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight-flow/save-persona", &payload)
			req.Header.Set("Content-Type", "application/json")

			// Set auth claims in context (skip for no-auth test)
			if tt.name != "success, case without auth claims" {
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
			h.SavePersona(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.SavePersonaResponse]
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
