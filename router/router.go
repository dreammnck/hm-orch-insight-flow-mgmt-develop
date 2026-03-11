package router

import (
	"context"
	"net/http"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	cloudstorage "gitdev.devops.krungthai.com/starwolf/backend/common/cloud-storage"
	"gitdev.devops.krungthai.com/starwolf/backend/common/health"
	"gitdev.devops.krungthai.com/starwolf/backend/common/httpclient"
	"gitdev.devops.krungthai.com/starwolf/backend/common/middleware"
	"gitdev.devops.krungthai.com/starwolf/backend/common/token"

	"hm-orch-insight-flow-mgmt-develop/app/identityflow"
	identityaccess "hm-orch-insight-flow-mgmt-develop/app/identityflow/access"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow"
	insightaccess "hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"hm-orch-insight-flow-mgmt-develop/app/registerflow"
	registerflowaccess "hm-orch-insight-flow-mgmt-develop/app/registerflow/access"
	"hm-orch-insight-flow-mgmt-develop/app/reportflow"
	reportaccess "hm-orch-insight-flow-mgmt-develop/app/reportflow/access"
	"hm-orch-insight-flow-mgmt-develop/config"

	"github.com/gin-gonic/gin"
)

type routeDeps struct {
	cfg           config.Config
	httpClient    *http.Client
	jwtVerifier   token.JWTVerifier
	jwtParser     token.JWTParser
	storageClient *cloudstorage.Client
}

// New constructs a gin.Engine with routes and middleware configured.
func New(cfg config.Config, version, commit string, timeoutDuration time.Duration) (*gin.Engine, func()) {
	r := gin.New()
	r.Use(gin.Recovery())

	if config.IsLocalEnv() {
		r.Use(gin.Logger())
	}

	r.GET("/liveness", health.Liveness(version, commit))
	r.GET("/metrics", health.Metrics())
	r.GET("/readiness", health.Readiness())

	r.Use(
		middleware.SecurityHeaders(),
		middleware.AccessControl(cfg.AccessControl.AllowOrigin, allowedHeaders(cfg.Header.RefIDHeaderKey)),
		app.TraceContextTraceIDMiddleware(""),
		app.RefIDMiddleware(cfg.Header.RefIDHeaderKey),
		app.AutoLoggingMiddleware,
		middleware.Timeout(timeoutDuration),
		middleware.AccessLog(),
	)

	httpClient := httpclient.NewHTTPClient(app.ForwardRefIDOption)

	// Initialize GCS client
	storageClient, err := cloudstorage.NewClient(context.Background(), cloudstorage.Config{
		ProjectID:       cfg.GCP.ProjectID,
		CredentialsJSON: []byte(cfg.GCP.CredentialsJSON),
		ConnectTimeout:  30 * time.Second,
	})
	if err != nil {
		panic(err)
	}

	deps := routeDeps{
		cfg:           cfg,
		httpClient:    httpClient,
		jwtVerifier:   newJWTVerifier(cfg),
		jwtParser:     newJWTParser(cfg),
		storageClient: storageClient,
	}

	authGroup := r.Group("", middleware.Jwt(deps.jwtParser, deps.jwtVerifier))

	registerIdentityFlowRoutes(r, authGroup, deps)
	registerInsightFlowRoutes(authGroup, deps)
	registerInsightFlowInternalRoutes(r, deps)
	registerReportFlowRouter(r, deps)
	registerRegisterFlowRoutes(r, deps)

	return r, func() {
		if storageClient != nil {
			storageClient.Close()
		}
	}
}

func registerIdentityFlowRoutes(r *gin.Engine, authGroup *gin.RouterGroup, deps routeDeps) {
	authClient := identityaccess.NewAuthClient(deps.cfg.ServiceCoreAuth, deps.httpClient)
	memberClient := identityaccess.NewMemberClient(deps.cfg.ServiceCoreMember, deps.httpClient)
	organizationClient := identityaccess.NewOrganizationClient(deps.cfg.ServiceCoreOrganization, deps.httpClient)

	h := identityflow.NewHandler(identityflow.HandlerConfig{
		AuthClient:         authClient,
		MemberClient:       memberClient,
		OrganizationClient: organizationClient,
	})

	// Public routes (no auth required)
	identityFlowGroup := r.Group("/api/v1/identity-flow")
	{
		identityFlowGroup.POST("/auth", h.Authenticate)
	}

	// Protected routes (auth required)
	identityFlowAuthGroup := authGroup.Group("/api/v1/identity-flow")
	{
		identityFlowAuthGroup.POST("/get-organization", h.GetOrganization)
		identityFlowAuthGroup.POST("/get-member", h.GetMember)
	}
}

func registerInsightFlowRoutes(authGroup *gin.RouterGroup, deps routeDeps) {
	researchClient := insightaccess.NewResearchClient(deps.cfg.ServiceCoreResearch, deps.httpClient)
	personaClient := insightaccess.NewPersonaClient(deps.cfg.ServiceCorePersona, deps.httpClient)
	interviewGroupClient := insightaccess.NewInterviewGroupClient(deps.cfg.ServiceCoreInterviewGroup, deps.httpClient)
	interviewSessionClient := insightaccess.NewInterviewSessionClient(deps.cfg.ServiceCoreInterviewSession, deps.httpClient)
	reportClient := insightaccess.NewReportClient(deps.cfg.ServiceCoreReport, deps.httpClient)
	h := insightflow.NewHandler(insightflow.HandlerConfig{
		ResearchClient:         researchClient,
		PersonaClient:          personaClient,
		InterviewGroupClient:   interviewGroupClient,
		InterviewSessionClient: interviewSessionClient,
		ReportClient:           reportClient,
		StorageClient:          deps.storageClient,
		Cfg:                    deps.cfg,
	})

	insightFlowGroup := authGroup.Group("/api/v1/insight-flow")
	{
		insightFlowGroup.POST("/create-research", h.CreateResearch)
		insightFlowGroup.POST("/submit-research", h.SubmitResearch)
		insightFlowGroup.POST("/get-research", h.GetResearch)
		insightFlowGroup.POST("/list-research", h.ListResearch)
		insightFlowGroup.POST("/generate-personas", h.GeneratePersonas)
		insightFlowGroup.POST("/list-persona", h.ListPersona)
		insightFlowGroup.POST("/get-persona", h.GetPersona)
		insightFlowGroup.POST("/start-interview", h.StartInterview)
		insightFlowGroup.POST("/step/:stepId", h.SaveResearchStep)
		insightFlowGroup.POST("/get-research-status", h.GetResearchStatus)
	}
}

func registerInsightFlowInternalRoutes(r *gin.Engine, deps routeDeps) {
	researchClient := insightaccess.NewResearchClient(deps.cfg.ServiceCoreResearch, deps.httpClient)
	personaClient := insightaccess.NewPersonaClient(deps.cfg.ServiceCorePersona, deps.httpClient)
	interviewGroupClient := insightaccess.NewInterviewGroupClient(deps.cfg.ServiceCoreInterviewGroup, deps.httpClient)
	interviewSessionClient := insightaccess.NewInterviewSessionClient(deps.cfg.ServiceCoreInterviewSession, deps.httpClient)
	reportClient := insightaccess.NewReportClient(deps.cfg.ServiceCoreReport, deps.httpClient)
	h := insightflow.NewHandler(insightflow.HandlerConfig{
		ResearchClient:         researchClient,
		PersonaClient:          personaClient,
		InterviewGroupClient:   interviewGroupClient,
		InterviewSessionClient: interviewSessionClient,
		ReportClient:           reportClient,
		StorageClient:          deps.storageClient,
		Cfg:                    deps.cfg,
	})

	{
		r.POST("/api/v1/insight-flow/save-persona", h.SavePersona)
		r.POST("/api/v1/insight-flow/create-interview-session", h.CreateInterviewSession)
		r.POST("/api/v1/insight-flow/evaluate-completion", h.EvaluateCompletion)
		r.POST("/api/v1/insight-flow/save-interview-session", h.SaveInterviewSession)
		r.POST("/api/v1/insight-flow/suggest-objective", h.SuggestObjective)

	}
}

func registerReportFlowRouter(r *gin.Engine, deps routeDeps) {
	reportClient := reportaccess.NewReportClient(deps.cfg.ServiceCoreReport, deps.httpClient)
	insightResearchClient := reportaccess.NewResearchClient(deps.cfg.ServiceCoreResearch, deps.httpClient)
	interviewSessionClient := reportaccess.NewInterviewSessionClient(deps.cfg.ServiceCoreInterviewSession, deps.httpClient)
	h := reportflow.NewHandler(reportflow.HandlerConfig{
		ReportClient:           reportClient,
		ResearchClient:         insightResearchClient,
		InterviewSessionClient: interviewSessionClient,
	})

	reportFlowGroup := r.Group("/api/v1/report-flow")
	{
		reportFlowGroup.POST("/save-report", h.SaveReportHandler)
		reportFlowGroup.POST("/save-suggestion", h.SaveSuggestionhandler)
	}
}

func registerRegisterFlowRoutes(r *gin.Engine, deps routeDeps) {
	authClient := registerflowaccess.NewAuthClient(deps.cfg.ServiceCoreAuth, deps.httpClient)
	memberClient := registerflowaccess.NewMemberClient(deps.cfg.ServiceCoreMember, deps.httpClient)
	organizationClient := registerflowaccess.NewOrganizationClient(deps.cfg.ServiceCoreOrganization, deps.httpClient)
	h := registerflow.NewHandler(registerflow.HandlerConfig{
		AuthClient:         authClient,
		MemberClient:       memberClient,
		OrganizationClient: organizationClient,
	})

	registerFlowGroup := r.Group("/api/v1/register-flow")
	{
		registerFlowGroup.POST("/register", h.Register)
	}
}

func newJWTVerifier(cfg config.Config) token.JWTVerifier {
	return token.MustNewJWTVerifier(token.JWTVerifierConfig{
		PublicKey: cfg.JWT.PublicKey,
		Alg:       string(token.ES256),
	})
}

func newJWTParser(cfg config.Config) token.JWTParser {
	return token.MustNewJWTParser(token.JWTParserConfig{
		Issuer:   cfg.JWT.Issuer,
		Audience: cfg.JWT.Audience,
	})
}

func allowedHeaders(refIDHeaderKey string) []string {
	return []string{
		"Content-Type",
		"Content-Length",
		"Accept-Encoding",
		"X-CSRF-Token",
		"Authorization",
		"accept",
		"origin",
		"Cache-Control",
		"X-Requested-With",
		refIDHeaderKey,
	}
}
