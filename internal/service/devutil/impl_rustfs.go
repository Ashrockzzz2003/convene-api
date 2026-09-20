package devutil

import (
	"bytes"
	"context"

	devutilmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/devutil"
)

func (s *impl) GetRustFSPresignedPut(ctx context.Context, req devutilmodels.RustFSPresignedPutRequest) (devutilmodels.RustFSPresignedPutResponse, error) {
	result, err := s.store.GetStatusRepo().PresignRustFSPut(ctx, req.ObjectKey, req.ContentType)
	if err != nil {
		return devutilmodels.RustFSPresignedPutResponse{}, err
	}
	return devutilmodels.RustFSPresignedPutResponse{
		ExpiresAt: result.ExpiresAt,
		Headers:   result.Headers,
		Method:    result.Method,
		URL:       result.URL,
	}, nil
}

func (s *impl) UploadRustFSWithPresignedPut(ctx context.Context, req devutilmodels.RustFSUploadProbeRequest) (devutilmodels.RustFSUploadProbeResponse, error) {
	result, err := s.store.GetStatusRepo().UploadRustFSWithPresignedPut(ctx, req.ObjectKey, req.ContentType, bytes.NewBufferString(req.Content))
	if err != nil {
		return devutilmodels.RustFSUploadProbeResponse{}, err
	}
	return devutilmodels.RustFSUploadProbeResponse{
		ExpiresAt: result.ExpiresAt,
		Method:    result.Method,
		ObjectKey: req.ObjectKey,
		URL:       result.URL,
	}, nil
}
