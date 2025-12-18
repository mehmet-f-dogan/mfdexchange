package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/mehmetfdogan/mfdexchange/internal/reconciliation"
)

type ReconciliationHandler struct {
	reconSvc *reconciliation.Service
}

func NewReconciliationHandler(reconSvc *reconciliation.Service) *ReconciliationHandler {
	return &ReconciliationHandler{
		reconSvc: reconSvc,
	}
}

func (h *ReconciliationHandler) RunReconciliation(c *fiber.Ctx) error {
	run, err := h.reconSvc.RunReconciliation(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "reconciliation failed: " + err.Error(),
		})
	}

	return c.JSON(run)
}

func (h *ReconciliationHandler) GetRecentRuns(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if limit > 100 {
		limit = 100
	}

	runs, err := h.reconSvc.GetLatestRuns(c.Context(), limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch runs",
		})
	}

	return c.JSON(fiber.Map{
		"runs": runs,
	})
}

func (h *ReconciliationHandler) GetRun(c *fiber.Ctx) error {
	runID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid run id",
		})
	}

	run, err := h.reconSvc.GetRun(c.Context(), runID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "run not found",
		})
	}

	return c.JSON(run)
}

func (h *ReconciliationHandler) GetIssues(c *fiber.Ctx) error {
	runID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid run id",
		})
	}

	issues, err := h.reconSvc.GetIssues(c.Context(), runID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch issues",
		})
	}

	return c.JSON(fiber.Map{
		"issues": issues,
	})
}
