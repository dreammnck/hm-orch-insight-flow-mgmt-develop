package reportflow

import "hm-orch-insight-flow-mgmt-develop/app/reportflow/access"

type HandlerConfig struct {
	ReportClient           access.ReportClient
	ResearchClient         access.ResearchClient
	InterviewSessionClient access.InterviewSessionlient
}
type handler struct {
	reportClient           access.ReportClient
	researchClient         access.ResearchClient
	interviewSessionClient access.InterviewSessionlient
}

func NewHandler(cfg HandlerConfig) *handler {
	return &handler{
		reportClient:           cfg.ReportClient,
		researchClient:         cfg.ResearchClient,
		interviewSessionClient: cfg.InterviewSessionClient,
	}
}
