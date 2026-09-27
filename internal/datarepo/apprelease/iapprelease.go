package appreleaserepo

import (
	"context"
	"time"
)

type AppRelease struct {
	Platform                string
	LatestVersionCode       int32
	LatestVersionName       string
	MinSupportedVersionCode int32
	DownloadURL             string
	Message                 *string
	UpdatedAt               time.Time
}

type UpsertParams struct {
	Platform                string
	LatestVersionCode       int32
	LatestVersionName       string
	MinSupportedVersionCode int32
	DownloadURL             string
	Message                 *string
	UpdatedAt               time.Time
}

type DataRepo interface {
	GetByPlatform(ctx context.Context, platform string) (*AppRelease, error)
	Upsert(ctx context.Context, p UpsertParams) (*AppRelease, error)
}
