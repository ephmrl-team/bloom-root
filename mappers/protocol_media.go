package mappers

import (
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/protocol"
)

func MapMediaDownloadResultToProto(result *domain.MediaDownloadResult) *protocol.MediaDownloadResult {
	if result == nil {
		return nil
	}
	return &protocol.MediaDownloadResult{
		Path:   result.Path,
		Size:   result.Size,
		Cached: result.Cached,
	}
}

func MapMediaQuotaToProto(quota *domain.MediaQuota) *protocol.MediaQuota {
	if quota == nil {
		return nil
	}
	return &protocol.MediaQuota{
		Total: &protocol.MediaQuotaPeriod{
			Limit:     quota.Total.Limit,
			Used:      quota.Total.Used,
			Reserved:  quota.Total.Reserved,
			Remaining: quota.Total.Remaining,
		},
		Pending:     int64(quota.Pending),
		MaxFileSize: quota.MaxFileSize,
		MaxBlobSize: quota.MaxBlobSize,
		MaxPending:  int64(quota.MaxPending),
	}
}

func MapMediaFileListToProto(list *domain.MediaFileList) *protocol.MediaFileList {
	if list == nil {
		return nil
	}
	files := make([]*protocol.MediaFile, 0, len(list.Items))
	for index := range list.Items {
		item := &list.Items[index]
		files = append(files, &protocol.MediaFile{
			Id:          item.ID,
			Key:         item.Key,
			FileUrl:     item.FileURL,
			Size:        item.Size,
			Meta:        item.Meta,
			Attachment:  MapMediaAttachmentToProto(item.Attachment),
			CreatedAt:   MapTimeToProto(item.CreatedAt),
			ConfirmedAt: MapTimePtrToProto(item.ConfirmedAt),
		})
	}
	return &protocol.MediaFileList{
		Items:      files,
		NextCursor: list.NextCursor,
		HasMore:    list.HasMore,
	}
}

func MapProtoToMediaUploadInput(input *protocol.MediaUploadInput) *domain.MediaUploadInput {
	if input == nil {
		return nil
	}
	return &domain.MediaUploadInput{
		Path:          input.GetPath(),
		Name:          input.GetName(),
		MimeType:      input.GetMimeType(),
		Kind:          input.GetKind(),
		Width:         int(input.GetWidth()),
		Height:        int(input.GetHeight()),
		DurationMs:    input.GetDurationMs(),
		Thumbhash:     input.GetThumbhash(),
		ThumbnailData: input.GetThumbnailData(),
		Waveform:      input.GetWaveform(),
	}
}
