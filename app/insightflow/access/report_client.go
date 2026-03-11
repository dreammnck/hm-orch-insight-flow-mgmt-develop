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
	GetReportByInsightResearchId(ctx context.Context, req GetReportRequest) (httpclient.Response[app.Response[GetReportResponse]], error)
	GetSuggestionByInsightResearchId(ctx context.Context, req GetSuggestionRequest) (httpclient.Response[app.Response[GetSuggestionResponse]], error)
}

func NewReportClient(baseURL string, client *http.Client) ReportClient {
	return &reportClient{
		baseURL: baseURL,
		client:  client,
	}
}

type GetReportRequest struct {
	InsightResearchId string `json:"insightResearchId"`
}

type GetReportResponse struct {
	InsightReport GetReportResponseData `json:"insightReport"`
}

type GetReportResponseData struct {
	InsightResearchId string       `json:"insightResearchId"`
	InsightReportId   string       `json:"insightReportId"`
	KeyInsights       []KeyInsight `json:"keyInsights"`
	CreatedAt         time.Time    `json:"createdAt"`
	UpdatedAt         time.Time    `json:"updatedAt"`
	DeletedAt         time.Time    `json:"deletedAt"`
}

type KeyInsight struct {
	PersonaId         string           `json:"personaId"`
	Summary           string           `json:"summary"`
	Statement         string           `json:"statement"`
	StrategicTension  StrategicTension `json:"strategicTension"`
	ShortTermPlanning TermPlaning      `json:"shortTermPlanning"`
	MidTermPlanning   TermPlaning      `json:"midTermPlanning"`
	LongTermPlanning  TermPlaning      `json:"longTermPlanning"`
}

type StrategicTension struct {
	GrowthGoal string `json:"growthGoal"`
	CoreValue  string `json:"coreValue"`
	Resolution string `json:"resolution"`
}

type TermPlaning struct {
	TimeFrame           string   `json:"timeFrame"`
	Focus               string   `json:"focus"`
	FromInsightToAction string   `json:"fromInsightToAction"`
	Suggestion          []string `json:"suggestion"`
	Metric              []string `json:"metric"`
	Limitation          []string `json:"limitation"`
	Ref                 []string `json:"ref"`
}

type GetSuggestionRequest struct {
	InsightResearchId uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
}

type GetSuggestionResponse struct {
	SuggestionDocument SuggestionDocument `json:"suggestionDocument"`
}

type SuggestionDocument struct {
	InsightResearchId string       `json:"insightResearchId"`
	SuggestionId      string       `json:"suggestionId"`
	Suggestions       []Suggestion `json:"suggestions"`
	Trends            []Trend      `json:"trends"`
	CreatedAt         time.Time    `json:"createdAt"`
	UpdatedAt         time.Time    `json:"updatedAt"`
	DeletedAt         time.Time    `json:"deletedAt"`
}

type Trend struct {
	RelatedTrend string `json:"relatedTrend"`
	Reference    string `json:"reference"`
}

type Suggestion struct {
	PersonaId        string   `json:"personaId"`
	DesignSuggestion []string `json:"designSuggestion"`
	Images           []string `json:"images"`
}

func (h *reportClient) GetReportByInsightResearchId(ctx context.Context, req GetReportRequest) (httpclient.Response[app.Response[GetReportResponse]], error) {
	url := h.baseURL + "/api/v1/insight/report/detail"
	return httpclient.Post[GetReportRequest, app.Response[GetReportResponse]](ctx, h.client, url, req)
}

func (h *reportClient) GetSuggestionByInsightResearchId(ctx context.Context, req GetSuggestionRequest) (httpclient.Response[app.Response[GetSuggestionResponse]], error) {
	url := h.baseURL + "/api/v1/suggestion/detail"
	return httpclient.Post[GetSuggestionRequest, app.Response[GetSuggestionResponse]](ctx, h.client, url, req)
}
