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

func TestCreateInterviewSession(t *testing.T) {

	r := require.New(t)

	interviewGroupID := uuid.New().String()
	personaID := uuid.New().String()
	insightResearchID := uuid.New().String()
	sessionID1 := uuid.New().String()
	sessionID2 := uuid.New().String()

	type mockArgs struct {
		researchClient         *access_mocks.ResearchClientMock
		interviewSessionClient *access_mocks.InterviewSessionClientMock
		interviewGroupClient   *access_mocks.InterviewGroupClientMock
	}

	type args struct {
		ctx context.Context
		req insightflow.CreateInterviewSessionRequest
	}

	type want struct {
		err     bool
		code    app.Code
		Message app.Message
		data    wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]
	}

	tests := []struct {
		name    string
		prepare func(m mockArgs, args args)
		args    args
		want    want
	}{
		{
			name: "success, case COMMENT sample type with single persona",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
											{StepID: uuid.New().String(), StepKey: "step2", OrderNo: 2, ObjectKey: "objectKey2"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID &&
							req.PersonaID == personaID &&
							req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionComment(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCommentRequest) bool {
						return req.InterviewSessionID == sessionID1 &&
							req.InterviewGroupID == interviewGroupID &&
							req.PersonaID == personaID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCommentResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCommentResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					UpdateInterviewGroup(args.ctx, mock.MatchedBy(func(req access.UpdateInterviewGroupRequest) bool {
						return req.InterviewGroupID == interviewGroupID &&
							req.PersonaID.String() == personaID &&
							req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						PersonaGenerationRationale: insightflow.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "Test rationale",
							KeyDifferentiationLogic:  []string{"logic1"},
							ResearchGroundingSummary: []string{"summary1"},
						},
						Personas: []insightflow.Persona{
							{
								PersonaName: "Test Persona",
								Age:         30,
								PersonalityProfile: insightflow.PersonalityProfile{
									BigFiveScores: insightflow.BigFiveScores{
										Openness:          80,
										Conscientiousness: 70,
										Extraversion:      60,
										Agreeableness:     50,
										Neuroticism:       40,
									},
									PersonalityExplanation: "Test explanation",
								},
								PersonaSummary:         "Test summary",
								Goals:                  []string{"goal1", "goal2"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "success, case COMMENT sample type with multiple personas",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return len(req.Output.Personas) == 2
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1, sessionID2},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionComment(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCommentRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCommentResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCommentResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionComment(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCommentRequest) bool {
						return req.InterviewSessionID == sessionID2
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCommentResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCommentResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					UpdateInterviewGroup(args.ctx, mock.MatchedBy(func(req access.UpdateInterviewGroupRequest) bool {
						return req.InterviewGroupID == interviewGroupID &&
							req.PersonaID.String() == personaID &&
							req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						PersonaGenerationRationale: insightflow.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "Test rationale",
							KeyDifferentiationLogic:  []string{"logic1"},
							ResearchGroundingSummary: []string{"summary1"},
						},
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Persona 1",
								Age:                    25,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
							{
								PersonaName:            "Persona 2",
								Age:                    35,
								Goals:                  []string{"goal2"},
								FrustrationsPainPoints: []string{"frustration2"},
								Behaviors:              []string{"behavior2"},
							},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "success, case COMPARE sample type with single persona",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMPARE",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKeyA1"},
											{StepID: uuid.New().String(), StepKey: "step2", OrderNo: 2, ObjectKey: "objectKeyA2"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID &&
							req.PersonaID == personaID &&
							req.InsightResearchID == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCompareRequest) bool {
						return req.InterviewSessionID == sessionID1 &&
							req.InterviewGroupID == interviewGroupID &&
							req.PersonaID == personaID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCompareResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCompareResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					UpdateInterviewGroup(args.ctx, mock.MatchedBy(func(req access.UpdateInterviewGroupRequest) bool {
						return req.InterviewGroupID == interviewGroupID &&
							req.PersonaID.String() == personaID &&
							req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						PersonaGenerationRationale: insightflow.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "Test rationale",
							KeyDifferentiationLogic:  []string{"logic1"},
							ResearchGroundingSummary: []string{"summary1"},
						},
						Personas: []insightflow.Persona{
							{
								PersonaName: "Test Persona",
								Age:         30,
								PersonalityProfile: insightflow.PersonalityProfile{
									BigFiveScores: insightflow.BigFiveScores{
										Openness:          80,
										Conscientiousness: 70,
										Extraversion:      60,
										Agreeableness:     50,
										Neuroticism:       40,
									},
									PersonalityExplanation: "Test explanation",
								},
								PersonaSummary:         "Test summary",
								Goals:                  []string{"goal1", "goal2"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "success, case COMPARE sample type with multiple personas",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMPARE",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return len(req.Output.Personas) == 2
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1, sessionID2},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCompareRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCompareResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCompareResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCompareRequest) bool {
						return req.InterviewSessionID == sessionID2
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCompareResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCompareResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					UpdateInterviewGroup(args.ctx, mock.MatchedBy(func(req access.UpdateInterviewGroupRequest) bool {
						return req.InterviewGroupID == interviewGroupID &&
							req.PersonaID.String() == personaID &&
							req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewGroupsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						PersonaGenerationRationale: insightflow.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "Test rationale",
							KeyDifferentiationLogic:  []string{"logic1"},
							ResearchGroundingSummary: []string{"summary1"},
						},
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Persona 1",
								Age:                    25,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
							{
								PersonaName:            "Persona 2",
								Age:                    35,
								Goals:                  []string{"goal2"},
								FrustrationsPainPoints: []string{"frustration2"},
								Behaviors:              []string{"behavior2"},
							},
						},
					},
				},
			},
			want: want{
				err:     false,
				code:    app.CodeSuccess,
				Message: app.MessageSuccess,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusOK,
					Code:       app.CodeSuccess,
					Message:    app.MessageSuccess,
				},
			},
		},
		{
			name: "fail, case unknown sample type (default case - no session start)",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "UNKNOWN",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows:              []access.FlowDetail{},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{
								PersonaName: "Test Persona",
								Age:         30,
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing interview group id",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					// missing InterviewGroupID
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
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
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID: interviewGroupID,
					// missing PersonaID
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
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
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID: interviewGroupID,
					PersonaID:        personaID,
					// missing InsightResearchID
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case invalid request body - missing output",
			prepare: func(m mockArgs, args args) {
				// no client call
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					// missing Output
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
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
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case research client http error code >= 400 (not found)",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusNotFound,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeNotFound,
							Message: app.MessageNotFound,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeNotFound,
				Message: app.MessageNotFound,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusNotFound,
					Code:       app.CodeNotFound,
					Message:    app.MessageNotFound,
				},
			},
		},
		{
			name: "fail, case research client http error code >= 400 (bad request)",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case bulk create interview sessions client error",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows:              []access.FlowDetail{},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},

		{
			name: "fail, case bulk create interview sessions client http error code >= 400 (bad request)",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows:              []access.FlowDetail{},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						}}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{PersonaName: "Test"},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case start interview session comment client error",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionComment(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCommentRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCommentResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Test Persona",
								Age:                    30,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case start interview session comment http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionComment(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCommentRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCommentResponse]]{
						Code: http.StatusBadRequest,
						Response: app.Response[access.StartInterviewSessionCommentResponse]{
							Code:    app.CodeBadRequest,
							Message: app.MessageBadRequest,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Test Persona",
								Age:                    30,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusBadRequest,
					Code:       app.CodeBadRequest,
					Message:    app.MessageBadRequest,
				},
			},
		},
		{
			name: "fail, case start interview session compare client error",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMPARE",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCompareRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCompareResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Test Persona",
								Age:                    30,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case start interview session compare http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMPARE",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionCompare(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCompareRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCompareResponse]]{
						Code: http.StatusInternalServerError,
						Response: app.Response[access.StartInterviewSessionCompareResponse]{
							Code:    app.CodeInternalError,
							Message: app.MessageInternalError,
						},
					}, nil)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Test Persona",
								Age:                    30,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case update interview group client error",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionComment(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCommentRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCommentResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCommentResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					UpdateInterviewGroup(args.ctx, mock.MatchedBy(func(req access.UpdateInterviewGroupRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewGroupsResponse]]{}, assert.AnError)
			},
			args: args{
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						PersonaGenerationRationale: insightflow.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "Test rationale",
							KeyDifferentiationLogic:  []string{"logic1"},
							ResearchGroundingSummary: []string{"summary1"},
						},
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Test Persona",
								Age:                    30,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeInternalError,
				Message: app.MessageInternalError,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
					HTTPStatus: http.StatusInternalServerError,
					Code:       app.CodeInternalError,
					Message:    app.MessageInternalError,
				},
			},
		},
		{
			name: "fail, case update interview group http error code >= 400",
			prepare: func(m mockArgs, args args) {
				m.researchClient.
					EXPECT().
					GetResearch(args.ctx, mock.MatchedBy(func(req access.GetResearchRequest) bool {
						return req.InsightResearchID.String() == insightResearchID
					})).
					Return(httpclient.Response[app.Response[access.GetResearchResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.GetResearchResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.GetResearchResponse{
								SampleType:         "COMMENT",
								ProductDescription: "Test product",
								ProductObjective:   "Test objective",
								Flows: []access.FlowDetail{
									{
										FlowID:  uuid.New().String(),
										FlowKey: "flow1",
										OrderNo: 1,
										Steps: []access.StepDetail{
											{StepID: uuid.New().String(), StepKey: "step1", OrderNo: 1, ObjectKey: "objectKey1"},
										},
									},
								},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					BulkCreateInterviewSessions(args.ctx, mock.MatchedBy(func(req access.BulkCreateInterviewSessionsRequest) bool {
						return req.InterviewGroupID == interviewGroupID
					})).
					Return(httpclient.Response[app.Response[access.BulkCreateInterviewSessionsResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.BulkCreateInterviewSessionsResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
							Data: &access.BulkCreateInterviewSessionsResponse{
								SessionIDs: []string{sessionID1},
							},
						},
					}, nil)

				m.interviewSessionClient.
					EXPECT().
					StartInterviewSessionComment(args.ctx, mock.MatchedBy(func(req access.StartInterviewSessionCommentRequest) bool {
						return req.InterviewSessionID == sessionID1
					})).
					Return(httpclient.Response[app.Response[access.StartInterviewSessionCommentResponse]]{
						Code: http.StatusOK,
						Response: app.Response[access.StartInterviewSessionCommentResponse]{
							Code:    app.CodeSuccess,
							Message: app.MessageSuccess,
						},
					}, nil)

				m.interviewGroupClient.
					EXPECT().
					UpdateInterviewGroup(args.ctx, mock.MatchedBy(func(req access.UpdateInterviewGroupRequest) bool {
						return req.InterviewGroupID == interviewGroupID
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
				req: insightflow.CreateInterviewSessionRequest{
					InterviewGroupID:  interviewGroupID,
					PersonaID:         personaID,
					InsightResearchID: insightResearchID,
					Output: insightflow.Output{
						PersonaGenerationRationale: insightflow.PersonaGenerationRationale{
							WhyThisPersonaSetExists:  "Test rationale",
							KeyDifferentiationLogic:  []string{"logic1"},
							ResearchGroundingSummary: []string{"summary1"},
						},
						Personas: []insightflow.Persona{
							{
								PersonaName:            "Test Persona",
								Age:                    30,
								Goals:                  []string{"goal1"},
								FrustrationsPainPoints: []string{"frustration1"},
								Behaviors:              []string{"behavior1"},
							},
						},
					},
				},
			},
			want: want{
				err:     true,
				code:    app.CodeBadRequest,
				Message: app.MessageBadRequest,
				data: wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]{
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

			req := httptest.NewRequest(http.MethodPost, "http://0.0.0.0/api/v1/insight/create-interview-session", &payload)
			req.Header.Set("Content-Type", "application/json")

			ctx.Request = req

			m := mockArgs{
				researchClient:         access_mocks.NewResearchClientMock(t),
				interviewSessionClient: access_mocks.NewInterviewSessionClientMock(t),
				interviewGroupClient:   access_mocks.NewInterviewGroupClientMock(t),
			}

			if tt.prepare != nil {
				tt.args.ctx = ctx.Request.Context()
				tt.prepare(m, tt.args)
			}

			h := insightflow.NewHandler(insightflow.HandlerConfig{
				ResearchClient:         m.researchClient,
				InterviewSessionClient: m.interviewSessionClient,
				InterviewGroupClient:   m.interviewGroupClient,
			})

			// Act
			h.CreateInterviewSession(ctx)

			// Assert
			var resp wrapper.ResponseOption[insightflow.CreateInterviewSessionResponse]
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
