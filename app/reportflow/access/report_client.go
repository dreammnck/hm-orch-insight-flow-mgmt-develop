package access

import (
	"context"
	"net/http"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"github.com/google/uuid"
)

type reportClient struct {
	baseURL string
	client  *http.Client
}

type ReportClient interface {
	CreateReport(ctx context.Context, req CreateReportRequest) (httpclient.Response[app.Response[CreateReportResponse]], error)
	GetReportByInsightResearchId(ctx context.Context, req GetReportRequest) (httpclient.Response[app.Response[GetReportResponse]], error)
	SaveSuggestion(ctx context.Context, req SaveSuggestionRequest) (httpclient.Response[any], error)
	StartSuggestionWorkflow(ctx context.Context, req StartSuggestionWorkflowRequest) (httpclient.Response[any], error)
}

func NewReportClient(baseURL string, client *http.Client) ReportClient {
	return &reportClient{
		baseURL: baseURL,
		client:  client,
	}
}

type (
	CreateReportRequest struct {
		InsightResearchId uuid.UUID    `json:"insightResearchId"`
		KeyInsights       []KeyInsight `json:"keyInsights"`
	}

	CreateReportResponse struct{}
	KeyInsight           struct {
		PersonaId         uuid.UUID        `json:"personaId"`
		Summary           string           `json:"summary"`
		Statement         string           `json:"statement"`
		StrategicTension  StrategicTension `json:"strategicTension"`
		ShortTermPlanning TermPlaning      `json:"shortTermPlanning"`
		MidTermPlanning   TermPlaning      `json:"midTermPlanning"`
		LongTermPlanning  TermPlaning      `json:"longTermPlanning"`
	}

	GetReportRequest struct {
		InsightResearchId uuid.UUID `json:"insightResearchId"`
	}

	GetReportResponse struct {
		InsightReport InsightReport `json:"insightReport"`
	}

	InsightReport struct {
		InsightResearchId string     `json:"insightResearchId"`
		PersonaId         string     `json:"personaId"`
		InsightReportId   string     `json:"insightReportId"`
		KeyInsight        KeyInsight `json:"keyInsight"`
		CreatedAt         time.Time  `json:"createdAt"`
		UpdatedAt         time.Time  `json:"updatedAt"`
		DeletedAt         time.Time  `json:"deletedAt"`
	}

	StrategicTension struct {
		GrowthGoal string `json:"growthGoal"`
		CoreValue  string `json:"coreValue"`
		Resolution string `json:"resolution"`
	}

	TermPlaning struct {
		TimeFrame           string   `json:"timeFrame"`
		Focus               string   `json:"focus"`
		FromInsightToAction string   `json:"fromInsightToAction"`
		Suggestion          []string `json:"suggestion"`
		Metric              []string `json:"metric"`
		Limitation          []string `json:"limitation"`
		Ref                 []string `json:"ref"`
	}

	SaveSuggestionRequest struct {
		InsightResearchId uuid.UUID    `json:"insightResearchId"`
		Suggestions       []Suggestion `json:"suggestions"`
		Trends            []Trend      `json:"trends"`
	}

	Suggestion struct {
		PersonaId         string   `json:"personaId"`
		DesignSuggestions []string `json:"designSuggestion"`
		Images            []string `json:"images"`
		Trends            []Trend  `json:"trends" binding:"required"`
	}

	StartSuggestionWorkflowRequest struct {
		InsightResearchId  uuid.UUID                `json:"insightResearchId"`
		ProductDescription string                   `json:"productDescription"`
		ProductObjective   string                   `json:"productObjective"`
		InterviewSessions  []InterviewSessionDetail `json:"interviewSessions"`
		RefImages          []string                 `json:"refImages"`
	}

	Trend struct {
		RelatedTrend string `json:"relatedTrend"`
		Reference    string `json:"reference"`
	}

	StartSuggestionWorkflowResponse struct{}
)

func (h *reportClient) CreateReport(ctx context.Context, req CreateReportRequest) (httpclient.Response[app.Response[CreateReportResponse]], error) {

	url := h.baseURL + "/api/v1/insight/report/save"
	return httpclient.Post[CreateReportRequest, app.Response[CreateReportResponse]](ctx, h.client, url, req)
}

func (h *reportClient) GetReportByInsightResearchId(ctx context.Context, req GetReportRequest) (httpclient.Response[app.Response[GetReportResponse]], error) {
	url := h.baseURL + "/api/v1/insight/report/detail"
	return httpclient.Post[GetReportRequest, app.Response[GetReportResponse]](ctx, h.client, url, req)
}

func (h *reportClient) SaveSuggestion(ctx context.Context, req SaveSuggestionRequest) (httpclient.Response[any], error) {
	url := h.baseURL + "/api/v1/suggestion/save"
	return httpclient.Post[SaveSuggestionRequest, any](ctx, h.client, url, req)
}

func (h *reportClient) StartSuggestionWorkflow(ctx context.Context, req StartSuggestionWorkflowRequest) (httpclient.Response[any], error) {

	url := h.baseURL + "/api/v1/suggestion/start"
	return httpclient.Post[StartSuggestionWorkflowRequest, any](ctx, h.client, url, req)
}
