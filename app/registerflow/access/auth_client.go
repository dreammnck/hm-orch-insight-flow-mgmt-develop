package access

import (
	"context"
	"fmt"
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"github.com/google/uuid"
)

type AuthClient interface {
	ResolveIdentity(ctx context.Context, req ResolveIdentityRequest) (httpclient.Response[app.Response[ResolveIdentityResponse]], error)
	IssueToken(ctx context.Context, req IssueTokenRequest) (httpclient.Response[app.Response[IssueTokenResponse]], error)
}

type authClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAuthClient(baseURL string, httpClient *http.Client) AuthClient {
	return &authClient{
		baseURL:    baseURL,
		httpClient: httpClient,
	}
}

// ResolveIdentityRequest represents the request to resolve identity
type ResolveIdentityRequest struct {
	GoogleAccessToken string `json:"googleAccessToken"`
}

// ResolveIdentityResponse represents the response from resolving identity
type ResolveIdentityResponse struct {
	IsMember       bool      `json:"isMember"`
	MemberID       uuid.UUID `json:"memberId,omitempty"`
	Username       string    `json:"username,omitempty"`
	Email          string    `json:"email"`
	HashedEmail    string    `json:"hashedEmail,omitempty"`
	Status         string    `json:"status,omitempty"`
	OrganizationID uuid.UUID `json:"organizationID,omitempty"`
	Role           string    `json:"role,omitempty"`
	ProfileImage   string    `json:"profileImage,omitempty"`
}

func (c *authClient) ResolveIdentity(ctx context.Context, req ResolveIdentityRequest) (httpclient.Response[app.Response[ResolveIdentityResponse]], error) {
	url := fmt.Sprintf("%s/api/v1/platform/auth/resolve-identity", c.baseURL)
	return httpclient.Post[ResolveIdentityRequest, app.Response[ResolveIdentityResponse]](ctx, c.httpClient, url, req)
}

// IssueTokenRequest represents the request to issue a token
type IssueTokenRequest struct {
	MemberID       uuid.UUID `json:"memberId"`
	OrganizationID uuid.UUID `json:"organizationId"`
	MemberRole     string    `json:"memberRole"`
}

// IssueTokenResponse represents the response from issuing a token
type IssueTokenResponse struct {
	AccessToken string `json:"accessToken"`
}

func (c *authClient) IssueToken(ctx context.Context, req IssueTokenRequest) (httpclient.Response[app.Response[IssueTokenResponse]], error) {
	url := fmt.Sprintf("%s/api/v1/platform/auth/issue-token", c.baseURL)
	return httpclient.Post[IssueTokenRequest, app.Response[IssueTokenResponse]](ctx, c.httpClient, url, req)
}
