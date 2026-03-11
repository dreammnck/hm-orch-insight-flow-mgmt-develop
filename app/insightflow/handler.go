package insightflow

import (
	cloudstorage "gitdev.devops.krungthai.com/starwolf/backend/common/cloud-storage"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"hm-orch-insight-flow-mgmt-develop/config"
)

type HandlerConfig struct {
	ResearchClient         access.ResearchClient
	PersonaClient          access.PersonaClient
	InterviewGroupClient   access.InterviewGroupClient
	InterviewSessionClient access.InterviewSessionClient
	ReportClient           access.ReportClient
	StorageClient          *cloudstorage.Client
	Cfg                    config.Config
}

type handler struct {
	researchClient         access.ResearchClient
	personaClient          access.PersonaClient
	interviewGroupClient   access.InterviewGroupClient
	interviewSessionClient access.InterviewSessionClient
	reportClient           access.ReportClient
	storageClient          *cloudstorage.Client
	cfg                    config.Config
}

func NewHandler(cfg HandlerConfig) *handler {
	return &handler{
		researchClient:         cfg.ResearchClient,
		personaClient:          cfg.PersonaClient,
		interviewGroupClient:   cfg.InterviewGroupClient,
		interviewSessionClient: cfg.InterviewSessionClient,
		reportClient:           cfg.ReportClient,
		storageClient:          cfg.StorageClient,
		cfg:                    cfg.Cfg,
	}
}
