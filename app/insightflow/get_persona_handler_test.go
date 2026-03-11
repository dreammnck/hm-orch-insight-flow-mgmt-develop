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
	"github.com/stretchr/testify/require"
)

func TestGetPersona(t *testing.T) {

	r := require.New(t)

	personaID := uuid.New()
	insightResearchID := uuid.New()

	type mockArgs struct {
		researchClient *access_mocks.ResearchClientMock
		personaClient  *access_mocks.PersonaClientMock
	}

	type args struct {
		ctx context.Context
		req insightflow.GetPersonaRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.GetPersonaResponse]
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
									PersonaDescription:     "Tech-savvy professional",
									Goals:                  []string{"Efficiency", "Innovation"},
									FrustrationsPainPoints: []string{"Slow processes", "Complex UI"},
									ProductUsageBehaviors:  []string{"Daily user", "Power features"},
								},
							},
						},
					}, nil)
			},
			args: args{
				req: insightflow.GetPersonaRequest{
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.GetPersonaResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing persona id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.GetPersonaRequest{
					// missing PersonaID
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.GetPersonaResponse]{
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
				req: insightflow.GetPersonaRequest{
					PersonaID: personaID,
					// missing InsightResearchID
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.GetPersonaResponse]{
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
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.GetPersonaRequest{
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.GetPersonaResponse]{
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
					GetPersona(args.ctx, access.GetPersonaRequest{
						PersonaID:         personaID,
						InsightResearchID: insightResearchID,
					}).
					Return(httpclient.Response[app.Response[access.GetPersonaResponse]]{
						Code: http.StatusNotFound,
						Response: app.Response[access.GetPersonaResponse]{
							Code:    app.CodeNotFound,
							Message: app.MessageNotFound,
						},
					}, nil)
			},
			args: args{
				req: insightflow.GetPersonaRequest{
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
				},
			},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				Message: app.MessageNotFound,
				data: wrapper.ResponseOption[insightflow.GetPersonaResponse]{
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/persona/detail", &payload)
			req.Header.Set("Content-Type", "application/json")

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
			h.GetPersona(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.GetPersonaResponse]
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
				r.Equal(personaID.String(), resp.Data.Persona.PersonaID)
			}
		})
	}
}
