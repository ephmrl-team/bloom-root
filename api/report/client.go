package report

import "github.com/ephmrl-team/bloom-root/api"

type ReportClient struct {
	client *api.Client
}

func NewReportClient(client *api.Client) *ReportClient {
	return &ReportClient{client: client}
}
