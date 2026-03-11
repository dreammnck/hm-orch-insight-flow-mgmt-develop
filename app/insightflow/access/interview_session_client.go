package access

import (
	"context"
	"net/http"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
)

type InterviewSessionClient interface {
	SaveInterviewSessions(ctx context.Context, req SaveInterviewSessionsRequest) (httpclient.Response[app.Response[SaveInterviewSessionsResponse]], error)
	BulkCreateInterviewSessions(ctx context.Context, req BulkCreateInterviewSessionsRequest) (httpclient.Response[app.Response[BulkCreateInterviewSessionsResponse]], error)
	StartInterviewSessionComment(ctx context.Context, req StartInterviewSessionCommentRequest) (httpclient.Response[app.Response[StartInterviewSessionCommentResponse]], error)
	StartInterviewSessionCompare(ctx context.Context, req StartInterviewSessionCompareRequest) (httpclient.Response[app.Response[StartInterviewSessionCompareResponse]], error)
	EvaluateCompletedInterviewSession(ctx context.Context, req EvaluateCompletedInterviewSessionRequest) (httpclient.Response[app.Response[EvaluateCompletedInterviewSessionResponse]], error)
	ListInterviewSessions(ctx context.Context, req ListInterviewSessionsRequest) (httpclient.Response[app.Response[ListInterviewSessionsResponse]], error)
}

type interviewSessionClient struct {
	baseURL string
	client  *http.Client
}

func NewInterviewSessionClient(baseURL string, client *http.Client) InterviewSessionClient {
	return &interviewSessionClient{
		baseURL: baseURL,
		client:  client,
	}
}

type (
	SaveInterviewSessionsRequest struct {
		InterviewSessionID string                     `json:"interviewSessionID" binding:"required,uuid"`
		InterviewGroupID   string                     `json:"interviewGroupID" binding:"required,uuid"`
		PersonaID          string                     `json:"personaID" binding:"required,uuid"`
		InsightResearchID  string                     `json:"insightResearchID" binding:"required,uuid"`
		Output             SaveInterviewSessionDetail `json:"output" binding:"required"`
	}

	SaveInterviewSessionDetail struct {
		Mode     string     `json:"mode"`
		Decision Decision   `json:"decision"`
		Evidence []Evidence `json:"evidence"`
		Summary  Summary    `json:"summary"`
		Note     string     `json:"note"`
	}
	Decision struct {
		Winner     string  `json:"winner"`
		Status     string  `json:"status"`
		Confidence float64 `json:"confidence"`
	}

	Evidence struct {
		Id              string `json:"id"`
		ImageIndex      int    `json:"imageIndex"`
		Flow            string `json:"flow"`
		Area            string `json:"area"`
		PersonaReaction string `json:"personaReaction"`
		Observation     string `json:"observation"`
		Impact          Impact `json:"impact"`
		Tradeoff        string `json:"tradeoff"`
	}

	Impact struct {
		GoalSupport string `json:"goalSupport"`
		Severity    string `json:"severity"`
	}

	Summary struct {
		AlignWithProductObjective string   `json:"alignWithProductObjective"`
		OverallRisk               string   `json:"overallRisk"`
		TopReasons                []string `json:"topReasons"`
	}

	SaveInterviewSessionsResponse struct{}
)

func (c *interviewSessionClient) SaveInterviewSessions(ctx context.Context, req SaveInterviewSessionsRequest) (httpclient.Response[app.Response[SaveInterviewSessionsResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-session/save"
	return httpclient.Post[SaveInterviewSessionsRequest, app.Response[SaveInterviewSessionsResponse]](ctx, c.client, url, req)
}

type (
	BulkCreateInterviewSessionsRequest struct {
		InterviewGroupID  string `json:"interviewGroupID" binding:"required"`
		PersonaID         string `json:"personaID" binding:"required"`
		InsightResearchID string `json:"insightResearchID" binding:"required"`
		Output            Output `json:"output" binding:"required"`
	}

	Output struct {
		Personas []InterviewSessionPersona `json:"personas" binding:"required"`
	}

	InterviewSessionPersona struct {
		PersonaName            string             `json:"personaName"`
		Age                    int                `json:"age"`
		Gender                 string             `json:"gender"`
		Occupation             string             `json:"occupation"`
		EducationLevel         string             `json:"educationLevel"`
		SalaryRange            string             `json:"salaryRange"`
		PersonalityProfile     PersonalityProfile `json:"personalityProfile"`
		PersonaSummary         string             `json:"personaSummary"`
		Goals                  []string           `json:"goals"`
		FrustrationsPainPoints []string           `json:"frustrationsPainPoints"`
		Behaviors              []string           `json:"behaviors"`
		ImageKey               string             `json:"imageKey"`
	}

	PersonalityProfile struct {
		BigFiveScores          BigFiveScores `json:"bigFiveScores"`
		PersonalityExplanation string        `json:"personalityExplanation"`
	}
	BigFiveScores struct {
		Openness          int `json:"openness"`
		Conscientiousness int `json:"conscientiousness"`
		Extraversion      int `json:"extraversion"`
		Agreeableness     int `json:"agreeableness"`
		Neuroticism       int `json:"neuroticism"`
	}
	BulkCreateInterviewSessionsResponse struct {
		SessionIDs []string `json:"sessionIDs"`
	}
)

func (c *interviewSessionClient) BulkCreateInterviewSessions(ctx context.Context, req BulkCreateInterviewSessionsRequest) (httpclient.Response[app.Response[BulkCreateInterviewSessionsResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-session/create"
	return httpclient.Post[BulkCreateInterviewSessionsRequest, app.Response[BulkCreateInterviewSessionsResponse]](ctx, c.client, url, req)
}

type (
	StartInterviewSessionCommentRequest struct {
		InsightResearchID  string   `json:"insightResearchID" binding:"required"`
		InterviewSessionID string   `json:"interviewSessionID" binding:"required"`
		InterviewGroupID   string   `json:"interviewGroupID" binding:"required"`
		PersonaID          string   `json:"personaID" binding:"required"`
		ProductDescription string   `json:"productDescription" binding:"required"`
		ProductObjective   string   `json:"productObjective" binding:"required"`
		Goals              []string `json:"goals" binding:"required"`
		Frustrations       []string `json:"frustrations" binding:"required"`
		Behaviors          []string `json:"behaviors" binding:"required"`
		Flows              []string `json:"flows" binding:"required"`
		SessionID          string   `json:"sessionId" binding:"required"`
	}

	StartInterviewSessionCommentResponse struct{}
)

func (c *interviewSessionClient) StartInterviewSessionComment(ctx context.Context, req StartInterviewSessionCommentRequest) (httpclient.Response[app.Response[StartInterviewSessionCommentResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-session/start-comment"
	return httpclient.Post[StartInterviewSessionCommentRequest, app.Response[StartInterviewSessionCommentResponse]](ctx, c.client, url, req)
}

type (
	StartInterviewSessionCompareRequest struct {
		InsightResearchID  string   `json:"insightResearchID" binding:"required"`
		InterviewSessionID string   `json:"interviewSessionID" binding:"required"`
		InterviewGroupID   string   `json:"interviewGroupID" binding:"required"`
		PersonaID          string   `json:"personaID" binding:"required"`
		ProductDescription string   `json:"productDescription" binding:"required"`
		ProductObjective   string   `json:"productObjective" binding:"required"`
		Goals              []string `json:"goals" binding:"required"`
		Frustrations       []string `json:"frustrations" binding:"required"`
		Behaviors          []string `json:"behaviors" binding:"required"`
		UiA                []string `json:"uiA" binding:"required"`
		UiB                []string `json:"uiB" binding:"required"`
	}

	StartInterviewSessionCompareResponse struct{}
)

func (c *interviewSessionClient) StartInterviewSessionCompare(ctx context.Context, req StartInterviewSessionCompareRequest) (httpclient.Response[app.Response[StartInterviewSessionCompareResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-session/start-compare"
	return httpclient.Post[StartInterviewSessionCompareRequest, app.Response[StartInterviewSessionCompareResponse]](ctx, c.client, url, req)
}

type (
	EvaluateCompletedInterviewSessionRequest struct {
		InsightResearchID string `json:"insightResearchID" binding:"required,uuid"`
	}

	EvaluateCompletedInterviewSessionResponse struct {
		IsCompleted bool `json:"isCompleted"`
	}
)

func (c *interviewSessionClient) EvaluateCompletedInterviewSession(ctx context.Context, req EvaluateCompletedInterviewSessionRequest) (httpclient.Response[app.Response[EvaluateCompletedInterviewSessionResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-session/evaluate-completed"
	return httpclient.Post[EvaluateCompletedInterviewSessionRequest, app.Response[EvaluateCompletedInterviewSessionResponse]](ctx, c.client, url, req)
}

type (
	ListInterviewSessionsRequest struct {
		InsightResearchID string `json:"insightResearchId" binding:"required,uuid"`
	}

	ListInterviewSessionsResponse struct {
		InterviewSessions []InterviewSessionDetail `json:"interviewSessions"`
	}

	InterviewSessionDetail struct {
		InterviewSessionID string                  `json:"interviewSessionId"`
		InterviewGroupID   string                  `json:"interviewGroupId"`
		PersonaID          string                  `json:"personaId"`
		InsightResearchID  string                  `json:"insightResearchId"`
		Status             string                  `json:"status"`
		SampleProfile      InterviewSessionPersona `json:"sampleProfile"`
		Result             any                     `json:"result"`
		CreatedAt          time.Time               `json:"createdAt"`
		UpdatedAt          time.Time               `json:"updatedAt"`
	}
)

func (c *interviewSessionClient) ListInterviewSessions(ctx context.Context, req ListInterviewSessionsRequest) (httpclient.Response[app.Response[ListInterviewSessionsResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-session/list"
	return httpclient.Post[ListInterviewSessionsRequest, app.Response[ListInterviewSessionsResponse]](ctx, c.client, url, req)
}
