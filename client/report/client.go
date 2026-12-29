package report

import "github.com/ephmrl-team/bloom-root/client/core"

type ReportClient struct {
	runtime *core.Runtime
}

func NewReportClient(runtime *core.Runtime) *ReportClient {
	return &ReportClient{runtime: runtime}
}
