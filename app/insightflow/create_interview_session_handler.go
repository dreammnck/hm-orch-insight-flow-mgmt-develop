package insightflow

import (
	"net/http"
	"net/url"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateInterviewSessionRequest struct {
	InterviewGroupID  string `json:"interviewGroupID" binding:"required"`
	PersonaID         string `json:"personaID" binding:"required"`
	InsightResearchID string `json:"insightResearchID" binding:"required"`
	Output            Output `json:"output" binding:"required"`
}

type Output struct {
	PersonaGenerationRationale PersonaGenerationRationale `json:"personaGenerationRationale" binding:"required"`
	Personas                   []Persona                  `json:"personas" binding:"required"`
}

type PersonaGenerationRationale struct {
	WhyThisPersonaSetExists  string   `json:"whyThisPersonaSetExists"`
	KeyDifferentiationLogic  []string `json:"keyDifferentiationLogic"`
	ResearchGroundingSummary []string `json:"researchGroundingSummary"`
}

type Persona struct {
	PersonaName            string             `json:"personaName"`
	Age                    int                `json:"age"`
	Gender                 string             `json:"gender"`
	Occupation             string             `json:"occupation"`
	EducationLevel         string             `json:"educationLevel"`
	SalaryRange            string             `json:"salaryRange"`
	PersonalityProfile     PersonalityProfile `json:"personalityProfile"`
	PersonaSummary         string             `json:"personaSummary"`
	Goals                  []string           `json:"goals"`
	FrustrationsPainPoints []string           `json:"frustrationsPainPoints"`
	Behaviors              []string           `json:"behaviors"`
	ImageKey               string             `json:"imageKey"`
	ImageUrl               string             `json:"imageUrl"`
}

type PersonalityProfile struct {
	BigFiveScores          BigFiveScores `json:"bigFiveScores"`
	PersonalityExplanation string        `json:"personalityExplanation"`
}

type BigFiveScores struct {
	Openness          int `json:"openness"`
	Conscientiousness int `json:"conscientiousness"`
	Extraversion      int `json:"extraversion"`
	Agreeableness     int `json:"agreeableness"`
	Neuroticism       int `json:"neuroticism"`
}

type CreateInterviewSessionResponse struct {
}

func (h *handler) CreateInterviewSession(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateInterviewSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	researchInfo, err := h.researchClient.GetResearch(ctx, access.GetResearchRequest{
		InsightResearchID: uuid.MustParse(req.InsightResearchID),
	})
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID,
		})
		return
	}

	if researchInfo.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: researchInfo.Code,
			Code:       researchInfo.Response.Code,
			Message:    researchInfo.Response.Message,

			TraceID: req.InsightResearchID,
		})
		return
	}

	personas := []access.InterviewSessionPersona{}
	for _, p := range req.Output.Personas {
		personas = append(personas, access.InterviewSessionPersona{
			PersonaName:    p.PersonaName,
			Age:            p.Age,
			Gender:         p.Gender,
			Occupation:     p.Occupation,
			EducationLevel: p.EducationLevel,
			SalaryRange:    p.SalaryRange,
			PersonalityProfile: access.PersonalityProfile{
				BigFiveScores: access.BigFiveScores{
					Openness:          p.PersonalityProfile.BigFiveScores.Openness,
					Conscientiousness: p.PersonalityProfile.BigFiveScores.Conscientiousness,
					Extraversion:      p.PersonalityProfile.BigFiveScores.Extraversion,
					Agreeableness:     p.PersonalityProfile.BigFiveScores.Agreeableness,
					Neuroticism:       p.PersonalityProfile.BigFiveScores.Neuroticism,
				},
				PersonalityExplanation: p.PersonalityProfile.PersonalityExplanation,
			},
			PersonaSummary:         p.PersonaSummary,
			Goals:                  p.Goals,
			FrustrationsPainPoints: p.FrustrationsPainPoints,
			Behaviors:              p.Behaviors,
			ImageKey:               p.ImageKey,
		})
	}

	bulkCreateInterviewSessions := access.BulkCreateInterviewSessionsRequest{
		InterviewGroupID:  req.InterviewGroupID,
		PersonaID:         req.PersonaID,
		InsightResearchID: req.InsightResearchID,
		Output: access.Output{
			Personas: personas,
		},
	}

	bulkCreateInterviewSessionsResp, err := h.interviewSessionClient.BulkCreateInterviewSessions(ctx, bulkCreateInterviewSessions)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID,
		})
		return
	}

	if bulkCreateInterviewSessionsResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: bulkCreateInterviewSessionsResp.Code,
			Code:       bulkCreateInterviewSessionsResp.Response.Code,
			Message:    bulkCreateInterviewSessionsResp.Response.Message,

			TraceID: req.InsightResearchID,
		})
		return
	}

	switch researchInfo.Response.Data.SampleType {
	case "COMMENT":
		{
			var objectKeyList []string
			for _, s := range researchInfo.Response.Data.Flows[0].Steps {
				objectKeyList = append(objectKeyList, url.QueryEscape(s.ObjectKey))
			}

			for i, p := range req.Output.Personas {
				startCommentReq := access.StartInterviewSessionCommentRequest{
					InsightResearchID:  req.InsightResearchID,
					InterviewSessionID: bulkCreateInterviewSessionsResp.Response.Data.SessionIDs[i],
					InterviewGroupID:   req.InterviewGroupID,
					PersonaID:          req.PersonaID,
					ProductDescription: researchInfo.Response.Data.ProductDescription,
					ProductObjective:   researchInfo.Response.Data.ProductObjective,
					Goals:              p.Goals,
					Frustrations:       p.FrustrationsPainPoints,
					Behaviors:          p.Behaviors,
					Flows:              objectKeyList,
					SessionID:          bulkCreateInterviewSessionsResp.Response.Data.SessionIDs[i],
				}

				startCommentResp, err := h.interviewSessionClient.StartInterviewSessionComment(ctx, startCommentReq)
				if err != nil {
					wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
						HTTPStatus: http.StatusInternalServerError,
						Code:       app.CodeInternalError,
						Message:    app.MessageInternalError,
						Err:        err,

						TraceID: req.InsightResearchID,
					})
					return
				}

				if startCommentResp.Code >= 400 {
					wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
						HTTPStatus: startCommentResp.Code,
						Code:       startCommentResp.Response.Code,
						Message:    startCommentResp.Response.Message,

						TraceID: req.InsightResearchID,
					})
					return
				}

			}

		}

	case "COMPARE":
		{
			var objectKeyListA []string
			var objectKeyListB []string
			for _, s := range researchInfo.Response.Data.Flows[0].Steps {
				objectKeyListA = append(objectKeyListA, url.QueryEscape(s.ObjectKey))
			}
			for _, s := range researchInfo.Response.Data.Flows[0].Steps {
				objectKeyListB = append(objectKeyListB, url.QueryEscape(s.ObjectKey))
			}

			for i, p := range req.Output.Personas {
				startCompareReq := access.StartInterviewSessionCompareRequest{
					InsightResearchID:  req.InsightResearchID,
					InterviewSessionID: bulkCreateInterviewSessionsResp.Response.Data.SessionIDs[i],
					InterviewGroupID:   req.InterviewGroupID,
					PersonaID:          req.PersonaID,
					ProductDescription: researchInfo.Response.Data.ProductDescription,
					ProductObjective:   researchInfo.Response.Data.ProductObjective,
					Goals:              p.Goals,
					Frustrations:       p.FrustrationsPainPoints,
					Behaviors:          p.Behaviors,
					UiA:                objectKeyListA,
					UiB:                objectKeyListB,
				}

				startCompareResp, err := h.interviewSessionClient.StartInterviewSessionCompare(ctx, startCompareReq)
				if err != nil {
					wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
						HTTPStatus: http.StatusInternalServerError,
						Code:       app.CodeInternalError,
						Message:    app.MessageInternalError,
						Err:        err,

						TraceID: req.InsightResearchID,
					})
					return
				}

				if startCompareResp.Code >= 400 {
					wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
						HTTPStatus: startCompareResp.Code,
						Code:       startCompareResp.Response.Code,
						Message:    startCompareResp.Response.Message,

						TraceID: req.InsightResearchID,
					})
					return
				}
			}

		}

	default:
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,

			TraceID: req.InsightResearchID,
		})
		return

	}

	updateInterviewGroupReq := access.UpdateInterviewGroupRequest{
		InterviewGroupID:  req.InterviewGroupID,
		PersonaID:         uuid.MustParse(req.PersonaID),
		InsightResearchID: uuid.MustParse(req.InsightResearchID),
		Output: access.UpdateInterviewGroupDetail{
			PersonaGenerationRationale: access.PersonaGenerationRationale{
				WhyThisPersonaSetExists:  req.Output.PersonaGenerationRationale.WhyThisPersonaSetExists,
				KeyDifferentiationLogic:  req.Output.PersonaGenerationRationale.KeyDifferentiationLogic,
				ResearchGroundingSummary: req.Output.PersonaGenerationRationale.ResearchGroundingSummary,
			},
		},
	}
	updateInterviewGroupResp, err := h.interviewGroupClient.UpdateInterviewGroup(ctx, updateInterviewGroupReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,

			TraceID: req.InsightResearchID,
		})
		return
	}

	if updateInterviewGroupResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
			HTTPStatus: updateInterviewGroupResp.Code,
			Code:       updateInterviewGroupResp.Response.Code,
			Message:    updateInterviewGroupResp.Response.Message,

			TraceID: req.InsightResearchID,
		})
		return
	}

	wrapper.Respond(c, wrapper.ResponseOption[CreateInterviewSessionResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data:       nil,

		TraceID: req.InsightResearchID,
	})
}
