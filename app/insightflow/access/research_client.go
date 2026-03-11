package access

import (
	"context"
	"net/http"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"github.com/google/uuid"
)

type ResearchClient interface {
	CreateResearch(ctx context.Context, req CreateResearchRequest) (httpclient.Response[app.Response[CreateResearchResponse]], error)
	GetResearch(ctx context.Context, req GetResearchRequest) (httpclient.Response[app.Response[GetResearchResponse]], error)
	ListResearch(ctx context.Context, req ListResearchRequest) (httpclient.Response[app.Response[ListResearchResponse]], error)
	UpdateResearchStage(ctx context.Context, req UpdateResearchStageRequest) (httpclient.Response[app.Response[UpdateResearchStageResponse]], error)
	SaveAsset(ctx context.Context, req SaveAssetRequest) (httpclient.Response[app.Response[SaveAssetResponse]], error)
	ResolveNext(ctx context.Context, req ResolveNextRequest) (httpclient.Response[app.Response[ResolveNextResponse]], error)
	GetResearchStatus(ctx context.Context, req GetResearchStatusRequest) (httpclient.Response[app.Response[GetResearchStatusResponse]], error)
	SuggestObjective(ctx context.Context, req SuggestObjectiveRequest) (httpclient.Response[app.Response[SuggestObjectiveResponse]], error)
}

type researchClient struct {
	baseURL string
	client  *http.Client
}

func NewResearchClient(baseURL string, client *http.Client) ResearchClient {
	return &researchClient{
		baseURL: baseURL,
		client:  client,
	}
}

type (
	CreateResearchRequest struct {
		OrganizationID     uuid.UUID     `json:"organizationId"`
		ResearchName       string        `json:"researchName"`
		ProductDescription string        `json:"productDescription"`
		ProductObjective   string        `json:"productObjective"`
		Industry           string        `json:"industry"`
		Flows              []FlowRequest `json:"flows"`
		SampleType         string        `json:"sampleType"`
	}

	FlowRequest struct {
		FlowKey string        `json:"flowKey"`
		OrderNo int           `json:"orderNo"`
		Steps   []StepRequest `json:"steps"`
	}

	StepRequest struct {
		StepKey string `json:"stepKey"`
		OrderNo int    `json:"orderNo"`
	}

	CreateResearchResponse struct {
		InsightResearchID uuid.UUID      `json:"insightResearchId"`
		Flows             []FlowResponse `json:"flows"`
	}

	FlowResponse struct {
		FlowID  uuid.UUID      `json:"flowId"`
		FlowKey string         `json:"flowKey"`
		OrderNo int            `json:"orderNo"`
		Steps   []StepResponse `json:"steps"`
	}

	StepResponse struct {
		StepID  uuid.UUID `json:"stepId"`
		StepKey string    `json:"stepKey"`
		OrderNo int       `json:"orderNo"`
		Status  string    `json:"status"`
	}
)

func (c *researchClient) CreateResearch(ctx context.Context, req CreateResearchRequest) (httpclient.Response[app.Response[CreateResearchResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/create"
	return httpclient.Post[CreateResearchRequest, app.Response[CreateResearchResponse]](ctx, c.client, url, req)
}

type (
	GetResearchRequest struct {
		InsightResearchID uuid.UUID `json:"insightResearchId"`
	}

	GetResearchResponse struct {
		InsightResearchID  uuid.UUID    `json:"insightResearchId"`
		OrganizationID     uuid.UUID    `json:"organizationId"`
		ResearchName       string       `json:"researchName"`
		ProductDescription string       `json:"productDescription"`
		ProductObjective   string       `json:"productObjective"`
		Status             string       `json:"status"`
		SampleType         string       `json:"sampleType"`
		Flows              []FlowDetail `json:"flows"`
	}

	FlowDetail struct {
		FlowID  string       `json:"flowId"`
		FlowKey string       `json:"flowKey"`
		OrderNo int          `json:"orderNo"`
		Steps   []StepDetail `json:"steps"`
	}

	StepDetail struct {
		StepID    string `json:"stepId"`
		StepKey   string `json:"stepKey"`
		OrderNo   int    `json:"orderNo"`
		Status    string `json:"status"`
		ObjectKey string `json:"objectKey"`
	}
)

func (c *researchClient) GetResearch(ctx context.Context, req GetResearchRequest) (httpclient.Response[app.Response[GetResearchResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/get"
	return httpclient.Post[GetResearchRequest, app.Response[GetResearchResponse]](ctx, c.client, url, req)
}

type (
	ListResearchRequest struct {
		OrganizationID uuid.UUID `json:"organizationId"`
	}

	ListResearchResponse struct {
		Researches []ResearchSummary `json:"researches"`
	}

	ResearchSummary struct {
		InsightResearchID  string    `json:"insightResearchId"`
		OrganizationID     string    `json:"organizationId"`
		ResearchName       string    `json:"researchName"`
		ProductDescription string    `json:"productDescription"`
		ProductObjective   string    `json:"productObjective"`
		Status             string    `json:"status"`
		CreatedAt          time.Time `json:"createdAt"`
		UpdatedAt          time.Time `json:"updatedAt"`
	}
)

func (c *researchClient) ListResearch(ctx context.Context, req ListResearchRequest) (httpclient.Response[app.Response[ListResearchResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/list"
	return httpclient.Post[ListResearchRequest, app.Response[ListResearchResponse]](ctx, c.client, url, req)
}

type (
	UpdateResearchStageRequest struct {
		InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
		OrganizationID    uuid.UUID `json:"organizationId" binding:"required,uuid"`
		NewStage          string    `json:"newStage" binding:"required"`
	}

	UpdateResearchStageResponse struct{}
)

func (c *researchClient) UpdateResearchStage(ctx context.Context, req UpdateResearchStageRequest) (httpclient.Response[app.Response[UpdateResearchStageResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/save-stage"
	return httpclient.Post[UpdateResearchStageRequest, app.Response[UpdateResearchStageResponse]](ctx, c.client, url, req)
}

type (
	SaveAssetRequest struct {
		StepID    string `json:"stepId"`
		ObjectKey string `json:"objectKey"`
		MimeType  string `json:"mimeType"`
		FileSize  int    `json:"fileSize"`
	}

	SaveAssetResponse struct {
		StepID     string `json:"stepId"`
		FlowID     string `json:"flowId"`
		ResearchID string `json:"researchId"`
		OrderNo    int    `json:"orderNo"`
	}
)

func (c *researchClient) SaveAsset(ctx context.Context, req SaveAssetRequest) (httpclient.Response[app.Response[SaveAssetResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/save-step"
	return httpclient.Post[SaveAssetRequest, app.Response[SaveAssetResponse]](ctx, c.client, url, req)
}

type (
	ResolveNextRequest struct {
		StepID     string `json:"stepId"`
		FlowID     string `json:"flowId"`
		ResearchID string `json:"researchId"`
		OrderNo    int    `json:"orderNo"`
	}

	ResolveNextResponse struct {
		Result     string `json:"result"`
		NextStepID string `json:"nextStepId,omitempty"`
	}
)

func (c *researchClient) ResolveNext(ctx context.Context, req ResolveNextRequest) (httpclient.Response[app.Response[ResolveNextResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/resolve-next-step"
	return httpclient.Post[ResolveNextRequest, app.Response[ResolveNextResponse]](ctx, c.client, url, req)
}

type (
	GetResearchStatusRequest struct {
		InsightResearchID string `json:"insightResearchId" binding:"required,uuid"`
	}

	GetResearchStatusResponse struct {
		Stage  string `json:"stage"`
		Status string `json:"status"`
	}
)

func (c *researchClient) GetResearchStatus(ctx context.Context, req GetResearchStatusRequest) (httpclient.Response[app.Response[GetResearchStatusResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/status"
	return httpclient.Post[GetResearchStatusRequest, app.Response[GetResearchStatusResponse]](ctx, c.client, url, req)
}

type (
	SuggestObjectiveRequest struct {
		ProductPurpose string `json:"productPurpose" binding:"required"`
		PrimaryUser    string `json:"primaryUser" binding:"required"`
		PersonaHelp    string `json:"personaHelp" binding:"required"`
	}

	SuggestObjectiveResponse struct {
		SuggestedObjective string `json:"suggestedObjective"`
	}
)

func (c *researchClient) SuggestObjective(ctx context.Context, req SuggestObjectiveRequest) (httpclient.Response[app.Response[SuggestObjectiveResponse]], error) {
	url := c.baseURL + "/api/v1/insight/research/suggest-objective"
	return httpclient.Post[SuggestObjectiveRequest, app.Response[SuggestObjectiveResponse]](ctx, c.client, url, req)
}
