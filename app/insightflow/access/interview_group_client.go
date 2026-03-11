package access

import (
	"context"
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"github.com/google/uuid"
)

type InterviewGroupClient interface {
	StartInterviewGroups(ctx context.Context, req StartInterviewGroupsRequest) (httpclient.Response[app.Response[StartInterviewGroupsResponse]], error)
	UpdateInterviewGroup(ctx context.Context, req UpdateInterviewGroupRequest) (httpclient.Response[app.Response[StartInterviewGroupsResponse]], error)
}

type interviewGroupClient struct {
	baseURL string
	client  *http.Client
}

func NewInterviewGroupClient(baseURL string, client *http.Client) InterviewGroupClient {
	return &interviewGroupClient{
		baseURL: baseURL,
		client:  client,
	}
}

type (
	StartInterviewGroupsRequest struct {
		InsightResearchID    uuid.UUID              `json:"insightResearchID" binding:"required"`
		InterviewGroupDetail []InterviewGroupDetail `json:"personaList" binding:"required"`
	}

	InterviewGroupDetail struct {
		PersonaID          uuid.UUID `json:"personaID" binding:"required"`
		PersonaDescription string    `json:"personaDescription" binding:"required"`
		Goals              []string  `json:"goals" binding:"required"`
		Fructuations       []string  `json:"fructuations" binding:"required"`
		Behaviors          []string  `json:"behaviors" binding:"required"`
		UserAmount         int       `json:"userAmount" binding:"required"`
	}

	StartInterviewGroupsResponse struct{}
)

func (c *interviewGroupClient) StartInterviewGroups(ctx context.Context, req StartInterviewGroupsRequest) (httpclient.Response[app.Response[StartInterviewGroupsResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-group/start"
	return httpclient.Post[StartInterviewGroupsRequest, app.Response[StartInterviewGroupsResponse]](ctx, c.client, url, req)
}

type (
	UpdateInterviewGroupRequest struct {
		InterviewGroupID  string                     `json:"interview_group_id" binding:"required"`
		PersonaID         uuid.UUID                  `json:"persona_id" binding:"required"`
		InsightResearchID uuid.UUID                  `json:"insightResearchID" binding:"required"`
		Output            UpdateInterviewGroupDetail `json:"output" binding:"required"`
	}

	UpdateInterviewGroupDetail struct {
		PersonaGenerationRationale PersonaGenerationRationale `json:"personaGenerationRationale" binding:"required"`
	}

	PersonaGenerationRationale struct {
		WhyThisPersonaSetExists  string   `json:"whyThisPersonaSetExists"`
		KeyDifferentiationLogic  []string `json:"keyDifferentiationLogic"`
		ResearchGroundingSummary []string `json:"researchGroundingSummary"`
	}

	UpdateInterviewGroupResponse struct{}
)

func (c *interviewGroupClient) UpdateInterviewGroup(ctx context.Context, req UpdateInterviewGroupRequest) (httpclient.Response[app.Response[StartInterviewGroupsResponse]], error) {
	url := c.baseURL + "/api/v1/insight/interview-group/update"
	return httpclient.Post[UpdateInterviewGroupRequest, app.Response[StartInterviewGroupsResponse]](ctx, c.client, url, req)
}
