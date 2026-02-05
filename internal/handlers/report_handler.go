package handlers

import (
	"net/http"

	"go-assignment-test/internal/services"
	"go-assignment-test/utils"

	"github.com/gin-gonic/gin"
)

// ReportHandler handles HTTP requests for reports
type ReportHandler struct {
	reportService *services.ReportService
}

// NewReportHandler creates a new ReportHandler
func NewReportHandler(reportService *services.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

// GetDashboardReport handles GET /reports/dashboard
func (h *ReportHandler) GetDashboardReport(c *gin.Context) {
	ctx := c.Request.Context()

	report, err := h.reportService.GetDashboardReport(ctx)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate dashboard report")
		return
	}

	msg := "Dashboard report generated successfully"
	if report.CachedAt != nil {
		msg = "Dashboard report retrieved from cache"
	}

	utils.SuccessResponse(c, http.StatusOK, msg, report)
}

// InvalidateDashboardCache invalidates the dashboard cache
func (h *ReportHandler) InvalidateDashboardCache(c *gin.Context) {
	ctx := c.Request.Context()

	err := h.reportService.InvalidateDashboardCache(ctx)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to invalidate cache")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Dashboard cache invalidated", nil)
}

// GetCacheStatus handles GET /reports/cache-status
func (h *ReportHandler) GetCacheStatus(c *gin.Context) {
	ctx := c.Request.Context()

	status, err := h.reportService.GetCacheStatus(ctx)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get cache status")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cache status retrieved", status)
}
