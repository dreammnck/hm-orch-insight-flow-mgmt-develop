package access

import (
	"context"
	"net/http"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
)

type interviewSessionClient struct {
	baseURL string
	client  *http.Client
}

type InterviewSessionlient interface {
	ListByInsightResearchId(ctx context.Context, req ListInterviewSessionsRequest) (httpclient.Response[app.Response[ListInterviewSessionsResponse]], error)
}

func NewInterviewSessionClient(baseURL string, client *http.Client) *interviewSessionClient {
	return &interviewSessionClient{
		baseURL: baseURL,
		client:  client,
	}
}

var _ InterviewSessionlient = (*interviewSessionClient)(nil)

type (
	ListInterviewSessionsRequest struct {
		InsightResearchID string `json:"insightResearchId" binding:"required,uuid"`
	}

	ListInterviewSessionsResponse struct {
		InterviewSessions []InterviewSessionDetail `json:"interviewSessions"`
	}

	InterviewSessionDetail struct {
		InterviewSessionID string    `json:"interviewSessionId"`
		InterviewGroupID   string    `json:"interviewGroupId"`
		PersonaID          string    `json:"personaId"`
		InsightResearchID  string    `json:"insightResearchId"`
		Status             string    `json:"status"`
		SampleProfile      Persona   `json:"sampleProfile"`
		Result             any       `json:"result"`
		CreatedAt          time.Time `json:"createdAt"`
		UpdatedAt          time.Time `json:"updatedAt"`
	}
)

type Persona struct {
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

type PersonalityProfile struct {
	BigFiveScores          BigFiveScores `json:"bigFiveScores"`
	PersonalityExplanation string        `json:"personalityExplanation"`
}

type BigFiveScores struct {
	Openness          int `json:"openness"`
	Conscientiousness int `json:"conscientiousness"`
	Extraversion      int `json:"extraversion"`
	Agreeableness     int `json:"agreeableness"`
	Neuroticism       int `json:"neuroticism"`
}

func (h *interviewSessionClient) ListByInsightResearchId(ctx context.Context, req ListInterviewSessionsRequest) (httpclient.Response[app.Response[ListInterviewSessionsResponse]], error) {

	url := h.baseURL + "/api/v1/insight/interview-session/list"
	return httpclient.Post[ListInterviewSessionsRequest, app.Response[ListInterviewSessionsResponse]](ctx, h.client, url, req)
}
