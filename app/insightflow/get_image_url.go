package insightflow

import "fmt"

func (h *handler) GetImageUrl(key string) string {
	return fmt.Sprintf("%s/%s/%s", h.cfg.Storage.BaseUrl, h.cfg.Storage.Bucket, key)
}
