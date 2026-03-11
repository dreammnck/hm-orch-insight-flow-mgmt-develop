package insightflow

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"gitdev.devops.krungthai.com/starwolf/backend/common/app"
	"gitdev.devops.krungthai.com/starwolf/backend/common/wrapper"
	"hm-orch-insight-flow-mgmt-develop/app/insightflow/access"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SaveResearchStepResponse struct {
	Result     string `json:"result"`
	NextStepID string `json:"nextStepId,omitempty"`
}

func (h *handler) SaveResearchStep(c *gin.Context) {
	ctx := c.Request.Context()

	stepIDParam := c.Param("stepId")
	stepID, err := uuid.Parse(stepIDParam)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
		})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusBadRequest,
			Code:       app.CodeBadRequest,
			Message:    app.MessageBadRequest,
			Err:        err,
			TraceID:    stepID.String(),
		})
		return
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}
	defer src.Close()

	// Generate object key with timestamp
	timestamp := time.Now().Unix()
	ext := filepath.Ext(file.Filename)
	objectKey := fmt.Sprintf("step/%s/%d%s", stepID.String(), timestamp, ext)

	// Upload to GCS
	bucket := h.storageClient.Inner().Bucket(h.cfg.Storage.Bucket)
	obj := bucket.Object(objectKey)
	writer := obj.NewWriter(ctx)
	writer.ContentType = file.Header.Get("Content-Type")

	if _, err := io.Copy(writer, src); err != nil {
		writer.Close()
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    "failed to upload file",
			Err:        err,
		})
		return
	}

	if err := writer.Close(); err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    "failed to finalize upload",
			Err:        err,
		})
		return
	}

	// Call SaveAsset API
	saveAssetReq := access.SaveAssetRequest{
		StepID:    stepID.String(),
		ObjectKey: objectKey,
		MimeType:  file.Header.Get("Content-Type"),
		FileSize:  int(file.Size),
	}

	saveAssetResp, err := h.researchClient.SaveAsset(ctx, saveAssetReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if saveAssetResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: saveAssetResp.Code,
			Code:       saveAssetResp.Response.Code,
			Message:    saveAssetResp.Response.Message,
		})
		return
	}

	if saveAssetResp.Response.Data == nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	// Call ResolveNext API
	resolveNextReq := access.ResolveNextRequest{
		StepID:     saveAssetResp.Response.Data.StepID,
		FlowID:     saveAssetResp.Response.Data.FlowID,
		ResearchID: saveAssetResp.Response.Data.ResearchID,
		OrderNo:    saveAssetResp.Response.Data.OrderNo,
	}

	resolveNextResp, err := h.researchClient.ResolveNext(ctx, resolveNextReq)
	if err != nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
			Err:        err,
		})
		return
	}

	if resolveNextResp.Code >= 400 {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: resolveNextResp.Code,
			Code:       resolveNextResp.Response.Code,
			Message:    resolveNextResp.Response.Message,
		})
		return
	}

	if resolveNextResp.Response.Data == nil {
		wrapper.Respond(c, wrapper.ResponseOption[any]{
			HTTPStatus: http.StatusInternalServerError,
			Code:       app.CodeInternalError,
			Message:    app.MessageInternalError,
		})
		return
	}

	// Return response
	wrapper.Respond(c, wrapper.ResponseOption[SaveResearchStepResponse]{
		HTTPStatus: http.StatusOK,
		Code:       app.CodeSuccess,
		Message:    app.MessageSuccess,
		Data: &SaveResearchStepResponse{
			Result:     resolveNextResp.Response.Data.Result,
			NextStepID: resolveNextResp.Response.Data.NextStepID,
		},
	})
}
