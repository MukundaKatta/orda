package handlers

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/ports"
)

type StatisticsHandler struct {
	statisticsService ports.IStatisticsService
}

var _ ports.IStatisticsHandlers = (*StatisticsHandler)(nil)

func NewStatisticsHandler(statisticsService ports.IStatisticsService) *StatisticsHandler {
	return &StatisticsHandler{
		statisticsService: statisticsService,
	}
}

func (h *StatisticsHandler) GetTransactionCntDates(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	current := time.Now().Year()
	year := c.QueryInt("year", current)
	if year > time.Now().Year() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "failed to get transaction days",
			"error":   "year cannot be in the future",
		})
	}
	transactionDays, err := h.statisticsService.GetTransactionCntDates(c.Context(), tenantID, year)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"message": "failed to get transaction days",
			"error":   err,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": transactionDays,
		"year": year,
	})
}

func (h *StatisticsHandler) GetTransactionDates(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)

	const layout = time.RFC3339

	fromDateString := c.Query("from")
	toDateString := c.Query("to")

	var transactionDays []*time.Time
	var err error

	if fromDateString == "" && toDateString == "" {
		transactionDays, err = h.statisticsService.GetTransactionDates(c.Context(), tenantID, nil, nil)
	} else {
		fromDate, err := time.Parse(layout, fromDateString)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": fmt.Sprintf("cannot parse 'from' date: '%s'", fromDateString),
			})
		}

		toDate, err := time.Parse(layout, toDateString)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": fmt.Sprintf("cannot parse 'to' date: '%s'", toDateString),
			})
		}

		if fromDate.After(toDate) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": fmt.Sprintf("invalid date range: '%s' to '%s', 'from' must be before 'to'", fromDateString, toDateString),
			})
		}
		transactionDays, err = h.statisticsService.GetTransactionDates(c.Context(), tenantID, &fromDate, &toDate)
	}

	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"message": "failed to get transaction days",
			"error":   err,
		})
	}

	return c.Status(fiber.StatusOK).JSON(transactionDays)
}

func (h *StatisticsHandler) GetProductsForDateRange(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	const layout = time.RFC3339

	now := time.Now()
	fromDateString := c.Query("from", (now.AddDate(-1, 0, 0)).Format(layout))
	toDateString := c.Query("to", now.Format(layout))

	fromDate, err := time.Parse(layout, fromDateString)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("cannot parse 'from' date: '%s'", fromDateString),
		})
	}

	toDate, err := time.Parse(layout, toDateString)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("cannot parse 'to' date: '%s'", toDateString),
		})
	}

	if fromDate.After(toDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("invalid date range: '%s' to '%s', 'from' must be before 'to'", fromDateString, toDateString),
		})
	}

	x, err := h.statisticsService.GetProductsForDateRange(c.Context(), tenantID, fromDate, toDate)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"message": fmt.Sprintf("failed to get products for date range: '%s' to '%s'", fromDateString, toDateString),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": x,
		"from": fromDate,
		"to":   toDate,
	})
}

func (h *StatisticsHandler) GetProductQtyForDateRange(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Not implemented",
	})
}

func (h *StatisticsHandler) GetProductsQtyForDateRange(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	const layout = time.RFC3339

	ids := strings.Split(c.Query("ids"), ",")
	if c.Query("ids") == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "missing or empty 'ids' query parameter",
		})
	}

	now := time.Now()
	fromDateString := c.Query("from", (now.AddDate(-1, 0, 0)).Format(layout))
	toDateString := c.Query("to", now.Format(layout))

	fromDate, err := time.Parse(layout, fromDateString)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("cannot parse 'from' date: '%s'", fromDateString),
			"error":   err.Error(),
		})
	}

	toDate, err := time.Parse(layout, toDateString)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("cannot parse 'to' date: '%s'", toDateString),
			"error":   err.Error(),
		})
	}

	if fromDate.After(toDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("invalid date range: '%s' to '%s', 'from' must be before 'to'", fromDateString, toDateString),
		})
	}

	data, err := h.statisticsService.GetProductsQtyDatasets(c.Context(), tenantID, fromDate, toDate, ids...)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("failed to get product quantities for date range: '%s' to '%s'", fromDateString, toDateString),
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"dates":    data.Dates,
		"datasets": data.Datasets,
		"from":     fromDate,
		"to":       toDate,
	})

}

func (h *StatisticsHandler) GetPaymentOptionsForDateRange(c *fiber.Ctx) error {
	tenantID := c.Locals("tenant_id").(string)
	const layout = time.RFC3339

	now := time.Now()
	fromDateString := c.Query("from", (now.AddDate(-1, 0, 0)).Format(layout))
	toDateString := c.Query("to", now.Format(layout))

	fromDate, err := time.Parse(layout, fromDateString)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("cannot parse 'from' date: '%s'", fromDateString),
		})
	}

	toDate, err := time.Parse(layout, toDateString)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("cannot parse 'to' date: '%s'", toDateString),
		})
	}

	if fromDate.After(toDate) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("invalid date range: '%s' to '%s', 'from' must be before 'to'", fromDateString, toDateString),
		})
	}

	x, err := h.statisticsService.GetPaymentOptionsForDateRange(c.Context(), tenantID, fromDate, toDate)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": fmt.Sprintf("failed to get payments options for date range: '%s' to '%s'", fromDateString, toDateString),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": x,
		"from": fromDate,
		"to":   toDate,
	})
}
