package insightflow

import (
	"net/http"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/appcontext"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type (
	GetResearchRequest struct {
		InsightResearchID uuid.UUID `json:"insightResearchId" binding:"required,uuid"`
	}

	GetResearchResponse struct {
		InsightResearchID  uuid.UUID                `json:"insightResearchId"`
		OrganizationID     uuid.UUID                `json:"organizationId"`
		ResearchName       string                   `json:"researchName"`
		ProductDescription string                   `json:"productDescription"`
		ProductObjective   string                   `json:"productObjective"`
		Status             string                   `json:"status"`
		PersonaList        []PersonaSummary         `json:"personaList"`
		ReportDetail       ReportDetail             `json:"reportDetail"`
		Flows              []FlowDetail             `json:"flows"`
		InterviewSessions  []InterviewSessionDetail `json:"interviewSessions"`
		SuggestionDocument SuggestionDocument       `json:"sugestionDocument"`
	}

	FlowDetail struct {
		FlowID  string       `json:"flowId"`
		FlowKey string       `json:"flowKey"`
		OrderNo int          `json:"orderNo"`
		Steps   []StepDetail `json:"steps"`
	}

	StepDetail struct {
		StepID   string `json:"stepId"`
		StepKey  string `json:"stepKey"`
		OrderNo  int    `json:"orderNo"`
		ImageUrl string `json:"imageUrl"`
	}

	ReportDetail struct {
		InsightReportId string       `json:"insightReportId"`
		KeyInsights     []KeyInsight `json:"keyInsights"`
	}

	KeyInsight struct {
		PersonaId         string           `json:"personaId"`
		Summary           string           `json:"summary"`
		Statement         string           `json:"statement"`
		StrategicTension  StrategicTension `json:"strategicTension"`
		ShortTermPlanning TermPlaning      `json:"shortTermPlanning"`
		MidTermPlanning   TermPlaning      `json:"midTermPlanning"`
		LongTermPlanning  TermPlaning      `json:"longTermPlanning"`
	}

	SuggestionDocument struct {
		SuggestionId string       `json:"suggestionId"`
		Suggestions  []Suggestion `json:"suggestions"`
		Trends       []Trend      `json:"trends"`
	}

	Trend struct {
		RelatedTrend string `json:"relatedTrend"`
		Reference    string `json:"reference"`
	}

	Suggestion struct {
		PersonaId        string   `json:"personaId"`
		DesignSuggestion []string `json:"designSuggestion"`
		Images           []string `json:"images"`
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

	InterviewSessionDetail struct {
		InterviewSessionID string  `json:"interviewSessionId"`
		InterviewGroupID   string  `json:"interviewGroupId"`
		PersonaID          string  `json:"personaId"`
		Status             string  `json:"status"`
		SampleProfile      Persona `json:"sampleProfile"`
		Result             any     `json:"result"`
	}
)

func (h *handler) GetResearch(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetResearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	claims, err := appcontext.GetAuthClaims(c)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	researchInfoResp, err := h.researchClient.GetResearch(ctx, access.GetResearchRequest{
		InsightResearchID: req.InsightResearchID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	if researchInfoResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: researchInfoResp.Code,
			Code:       researchInfoResp.Response.Code,
			Message:    researchInfoResp.Response.Message,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	if researchInfoResp.Response.Data.OrganizationID != uuid.MustParse(claims.OrganizationID) {
		wrapper.Respond(c, wrapper.ResponseOption[CreateResearchResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeForbidden,
			Message:    app.MessageForbidden,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	personaListResp, err := h.personaClient.ListPersonas(ctx, access.ListPersonasRequest{
		InsightResearchID: req.InsightResearchID,
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID.String(),
		})
		return
	}

	var personaList []PersonaSummary
	if personaListResp.Response.Data != nil {
		personaList = lo.Map(personaListResp.Response.Data.Personas, func(p access.Persona, _ int) PersonaSummary {
			return PersonaSummary{
				PersonaID:              p.PersonaID,
				PersonaName:            p.PersonaName,
				PersonaDescription:     p.PersonaDescription,
				AgeRange:               p.AgeRange,
				ImageUrl:               h.GetImageUrl(p.ImageKey),
				Goals:                  p.Goals,
				FrustrationsPainPoints: p.FrustrationsPainPoints,
				ProductUsageBehaviors:  p.ProductUsageBehaviors,
			}
		})
	}

	var reportDetail ReportDetail
	if researchInfoResp.Response.Data.Status == "INTERVIEW_COMPLETED" {
		reportDetailResp, err := h.reportClient.GetReportByInsightResearchId(ctx, access.GetReportRequest{
			InsightResearchId: req.InsightResearchID.String(),
		})
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				Err:        err,

				TraceID: req.InsightResearchID.String(),
			})
			return
		}

		if reportDetailResp.Code == 200 {
			reportDetail = ReportDetail{
				InsightReportId: reportDetailResp.Response.Data.InsightReport.InsightReportId,
				KeyInsights: lo.Map(reportDetailResp.Response.Data.InsightReport.KeyInsights, func(k access.KeyInsight, _ int) KeyInsight {
					return KeyInsight{
						PersonaId: k.PersonaId,
						Summary:   k.Summary,
						Statement: k.Statement,
						StrategicTension: StrategicTension{
							GrowthGoal: k.StrategicTension.GrowthGoal,
							CoreValue:  k.StrategicTension.CoreValue,
							Resolution: k.StrategicTension.Resolution,
						},
						ShortTermPlanning: TermPlaning{
							TimeFrame:           k.ShortTermPlanning.TimeFrame,
							Focus:               k.ShortTermPlanning.Focus,
							FromInsightToAction: k.ShortTermPlanning.FromInsightToAction,
							Suggestion:          k.ShortTermPlanning.Suggestion,
							Metric:              k.ShortTermPlanning.Metric,
							Limitation:          k.ShortTermPlanning.Limitation,
							Ref:                 k.ShortTermPlanning.Ref,
						},
						MidTermPlanning: TermPlaning{
							TimeFrame:           k.MidTermPlanning.TimeFrame,
							Focus:               k.MidTermPlanning.Focus,
							FromInsightToAction: k.MidTermPlanning.FromInsightToAction,
							Suggestion:          k.MidTermPlanning.Suggestion,
							Metric:              k.MidTermPlanning.Metric,
							Limitation:          k.MidTermPlanning.Limitation,
							Ref:                 k.MidTermPlanning.Ref,
						},
						LongTermPlanning: TermPlaning{
							TimeFrame:           k.LongTermPlanning.TimeFrame,
							Focus:               k.LongTermPlanning.Focus,
							FromInsightToAction: k.LongTermPlanning.FromInsightToAction,
							Suggestion:          k.LongTermPlanning.Suggestion,
							Metric:              k.LongTermPlanning.Metric,
							Limitation:          k.LongTermPlanning.Limitation,
							Ref:                 k.LongTermPlanning.Ref,
						},
					}
				}),
			}
		}
	}

	var interviewSessions []InterviewSessionDetail
	if researchInfoResp.Response.Data.Status == "INTERVIEW_COMPLETED" {
		interviewSessionsResp, err := h.interviewSessionClient.ListInterviewSessions(ctx, access.ListInterviewSessionsRequest{
			InsightResearchID: req.InsightResearchID.String(),
		})
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				Err:        err,
			})
			return
		}

		if interviewSessionsResp.Response.Data != nil {
			interviewSessions = lo.Map(interviewSessionsResp.Response.Data.InterviewSessions, func(s access.InterviewSessionDetail, _ int) InterviewSessionDetail {
				return InterviewSessionDetail{
					InterviewSessionID: s.InterviewSessionID,
					InterviewGroupID:   s.InterviewGroupID,
					PersonaID:          s.PersonaID,
					Status:             s.Status,
					SampleProfile: Persona{
						PersonaName:    s.SampleProfile.PersonaName,
						Age:            s.SampleProfile.Age,
						Gender:         s.SampleProfile.Gender,
						Occupation:     s.SampleProfile.Occupation,
						EducationLevel: s.SampleProfile.EducationLevel,
						SalaryRange:    s.SampleProfile.SalaryRange,
						ImageUrl:       h.GetImageUrl(s.SampleProfile.ImageKey),
						PersonalityProfile: PersonalityProfile{
							BigFiveScores: BigFiveScores{
								Openness:          s.SampleProfile.PersonalityProfile.BigFiveScores.Openness,
								Conscientiousness: s.SampleProfile.PersonalityProfile.BigFiveScores.Conscientiousness,
								Extraversion:      s.SampleProfile.PersonalityProfile.BigFiveScores.Extraversion,
								Agreeableness:     s.SampleProfile.PersonalityProfile.BigFiveScores.Agreeableness,
								Neuroticism:       s.SampleProfile.PersonalityProfile.BigFiveScores.Neuroticism,
							},
							PersonalityExplanation: s.SampleProfile.PersonalityProfile.PersonalityExplanation,
						},
						PersonaSummary:         s.SampleProfile.PersonaSummary,
						Goals:                  s.SampleProfile.Goals,
						FrustrationsPainPoints: s.SampleProfile.FrustrationsPainPoints,
						Behaviors:              s.SampleProfile.Behaviors,
					},
					Result: s.Result,
				}
			})
		}
	}

	var suggestionDocument SuggestionDocument
	if researchInfoResp.Response.Data.Status == "INTERVIEW_COMPLETED" {
		suggestionResp, err := h.reportClient.GetSuggestionByInsightResearchId(ctx, access.GetSuggestionRequest{InsightResearchId: req.InsightResearchID})
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
				HTTPStatus: http.StatusInternalServerError,
				Code:       app.CodeInternalError,
				Message:    app.MessageInternalError,
				Err:        err,
			})
			return
		}

		if suggestionResp.Response.Data != nil {
			suggestionDocument.SuggestionId = suggestionResp.Response.Data.SuggestionDocument.SuggestionId
			suggestionDocument.Trends = lo.Map(suggestionResp.Response.Data.SuggestionDocument.Trends, func(val access.Trend, _ int) Trend {
				return Trend{
					RelatedTrend: val.RelatedTrend,
					Reference:    val.Reference,
				}
			})
			suggestionDocument.Suggestions = lo.Map(suggestionResp.Response.Data.SuggestionDocument.Suggestions, func(val access.Suggestion, _ int) Suggestion {
				return Suggestion{
					PersonaId:        val.PersonaId,
					DesignSuggestion: val.DesignSuggestion,
					Images: lo.Map(val.Images, func(val string, _ int) string {
						return h.GetImageUrl(val)
					}),
				}
			})
		}

	}

	wrapper.Respond(c, wrapper.ResponseOption[GetResearchResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &GetResearchResponse{
			InsightResearchID:  req.InsightResearchID,
			OrganizationID:     researchInfoResp.Response.Data.OrganizationID,
			ResearchName:       researchInfoResp.Response.Data.ResearchName,
			ProductDescription: researchInfoResp.Response.Data.ProductDescription,
			ProductObjective:   researchInfoResp.Response.Data.ProductObjective,
			Status:             researchInfoResp.Response.Data.Status,
			PersonaList:        personaList,
			ReportDetail:       reportDetail,
			SuggestionDocument: suggestionDocument,
			InterviewSessions:  interviewSessions,
			Flows: lo.Map(researchInfoResp.Response.Data.Flows, func(f access.FlowDetail, _ int) FlowDetail {
				return FlowDetail{
					FlowID:  f.FlowID,
					FlowKey: f.FlowKey,
					OrderNo: f.OrderNo,
					Steps: lo.Map(f.Steps, func(s access.StepDetail, _ int) StepDetail {
						return StepDetail{
							StepID:   s.StepID,
							StepKey:  s.StepKey,
							OrderNo:  s.OrderNo,
							ImageUrl: h.GetImageUrl(s.ObjectKey),
						}
					}),
				}
			}),
		},

		TraceID: req.InsightResearchID.String(),
	})
}
