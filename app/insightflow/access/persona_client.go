package access

import (
	"context"
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"github.com/google/uuid"
)

type PersonaClient interface {
	ListPersonas(ctx context.Context, req ListPersonasRequest) (httpclient.Response[app.Response[ListPersonasResponse]], error)
	GetPersona(ctx context.Context, req GetPersonaRequest) (httpclient.Response[app.Response[GetPersonaResponse]], error)
	BulkCreatePersonas(ctx context.Context, req BulkCreatePersonasRequest) (httpclient.Response[app.Response[BulkCreatePersonasResponse]], error)
	GeneratePersonas(ctx context.Context, req GeneratePersonasRequest) (httpclient.Response[app.Response[GeneratePersonasResponse]], error)
}

type personaClient struct {
	baseURL string
	client  *http.Client
}

func NewPersonaClient(baseURL string, client *http.Client) PersonaClient {
	return &personaClient{
		baseURL: baseURL,
		client:  client,
	}
}

type (
	ListPersonasRequest struct {
		InsightResearchID uuid.UUID `json:"insightResearchId"`
	}

	ListPersonasResponse struct {
		Personas []Persona `json:"personas"`
	}

	Persona struct {
		PersonaID              string   `json:"personaId"`
		InsightResearchID      string   `json:"insightResearchId"`
		ImageKey               string   `json:"imageKey"`
		PersonaName            string   `json:"personaName"`
		AgeRange               string   `json:"ageRange"`
		PersonaDescription     string   `json:"personaDescription"`
		Goals                  []string `json:"goals"`
		FrustrationsPainPoints []string `json:"frustrationsPainPoints"`
		ProductUsageBehaviors  []string `json:"productUsageBehaviors"`
	}
)

func (c *personaClient) ListPersonas(ctx context.Context, req ListPersonasRequest) (httpclient.Response[app.Response[ListPersonasResponse]], error) {
	url := c.baseURL + "/api/v1/insight/persona/list"
	return httpclient.Post[ListPersonasRequest, app.Response[ListPersonasResponse]](ctx, c.client, url, req)
}

type (
	GetPersonaRequest struct {
		PersonaID         uuid.UUID `json:"personaId"`
		InsightResearchID uuid.UUID `json:"insightResearchId"`
	}

	GetPersonaResponse struct {
		Persona Persona `json:"persona"`
	}
)

func (c *personaClient) GetPersona(ctx context.Context, req GetPersonaRequest) (httpclient.Response[app.Response[GetPersonaResponse]], error) {
	url := c.baseURL + "/api/v1/insight/persona/detail"
	return httpclient.Post[GetPersonaRequest, app.Response[GetPersonaResponse]](ctx, c.client, url, req)
}

type (
	BulkCreatePersonasRequest struct {
		InsightResearchID uuid.UUID      `json:"insightResearchId"`
		Personas          []PersonaValue `json:"personas"`
	}

	PersonaValue struct {
		ImageKey               string   `json:"imageKey"`
		PersonaName            string   `json:"personaName"`
		AgeRange               string   `json:"ageRange"`
		PersonaDescription     string   `json:"personaDescription"`
		Goals                  []string `json:"goals"`
		FrustrationsPainPoints []string `json:"frustrationsPainPoints"`
		ProductUsageBehaviors  []string `json:"productUsageBehaviors"`
	}

	BulkCreatePersonasResponse struct{}
)

func (c *personaClient) BulkCreatePersonas(ctx context.Context, req BulkCreatePersonasRequest) (httpclient.Response[app.Response[BulkCreatePersonasResponse]], error) {
	url := c.baseURL + "/api/v1/insight/persona/save-persona"
	return httpclient.Post[BulkCreatePersonasRequest, app.Response[BulkCreatePersonasResponse]](ctx, c.client, url, req)
}

type (
	GeneratePersonasRequest struct {
		InsightResearchID uuid.UUID `json:"insightResearchId"`
		OrganizationID    uuid.UUID `json:"organizationId"`
	}

	GeneratePersonasResponse struct{}
)

func (c *personaClient) GeneratePersonas(ctx context.Context, req GeneratePersonasRequest) (httpclient.Response[app.Response[GeneratePersonasResponse]], error) {
	url := c.baseURL + "/api/v1/insight/persona/generate-persona"
	return httpclient.Post[GeneratePersonasRequest, app.Response[GeneratePersonasResponse]](ctx, c.client, url, req)
}
