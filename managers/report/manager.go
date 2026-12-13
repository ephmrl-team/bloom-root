package report

import "github.com/ephmrl-team/bloom-root/api/report"

type ReportManager struct {
	reportClient *report.ReportClient
}

func NewReportManager(reportClient *report.ReportClient) *ReportManager {
	return &ReportManager{reportClient: reportClient}
}
