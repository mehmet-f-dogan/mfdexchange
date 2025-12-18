package handlers

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/mehmetfdogan/mfdexchange/internal/api/middleware"
	"github.com/mehmetfdogan/mfdexchange/internal/ledger"
	"github.com/mehmetfdogan/mfdexchange/user"
	"github.com/mehmetfdogan/mfdexchange/util"
)

type LedgerHandler struct {
	repo *ledger.Repo
}

func NewLedgerHandler(repo *ledger.Repo) *LedgerHandler {
	return &LedgerHandler{repo}
}

func (h *LedgerHandler) GetBalances(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)

	balances, err := h.repo.GetAllUserBalances(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch balances",
		})
	}

	return c.JSON(fiber.Map{
		"balances": balances,
	})
}

func (h *LedgerHandler) GetAssetBalance(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	asset := c.Params("asset")

	if !ledger.IsValidAsset(asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	balance, err := h.repo.GetUserBalance(c.Context(), userID, asset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch balance",
		})
	}

	return c.JSON(fiber.Map{
		"asset":   asset,
		"balance": balance,
	})
}

func (h *LedgerHandler) GetTransactionHistory(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	if limit > 100 {
		limit = 100
	}

	txns, err := h.repo.GetUserTransactionHistory(c.Context(), userID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch transactions",
		})
	}

	return c.JSON(fiber.Map{
		"transactions": txns,
		"limit":        limit,
		"offset":       offset,
	})
}

func (h *LedgerHandler) GetTransaction(c *fiber.Ctx) error {
	txnID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid transaction id",
		})
	}

	txn, err := h.repo.GetTransactionByID(c.Context(), txnID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to fetch transaction",
		})
	}

	if txn == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "transaction not found",
		})
	}

	return c.JSON(txn)
}

func (h *LedgerHandler) InternalTransfer(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)

	var req struct {
		ToUserID       int64  `json:"to_user_id"`
		Asset          string `json:"asset"`
		Amount         string `json:"amount"`
		IdempotencyKey string `json:"idempotency_key"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	amount, err := util.StringToBigInt(req.Amount)
	if err != nil {
		return err
	}

	if !ledger.IsValidAsset(req.Asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	if amount.Sign() <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid amount",
		})
	}

	if req.IdempotencyKey == "" {
		req.IdempotencyKey = uuid.New().String()
	}

	fromAcc, err := h.repo.GetUserAccount(c.Context(), userID, req.Asset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get sender account",
		})
	}

	toAcc, err := h.repo.GetUserAccount(c.Context(), req.ToUserID, req.Asset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get recipient account",
		})
	}

	result, err := h.repo.InternalTransfer(c.Context(), req.IdempotencyKey, fromAcc.ID, toAcc.ID, amount)
	if err != nil {
		if err == ledger.ErrInsufficientBalance {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "insufficient balance",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "transfer failed",
		})
	}

	return c.JSON(fiber.Map{
		"transaction_id":  result.TxnID,
		"already_exists":  result.AlreadyExists,
		"idempotency_key": req.IdempotencyKey,
	})
}

func (h *LedgerHandler) Swap(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)

	var req struct {
		FromAsset      string `json:"from_asset"`
		ToAsset        string `json:"to_asset"`
		Amount         string `json:"amount"`
		IdempotencyKey string `json:"idempotency_key"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if !ledger.IsValidAsset(req.FromAsset) || !ledger.IsValidAsset(req.ToAsset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	if req.FromAsset == req.ToAsset {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot swap same asset",
		})
	}

	amount, err := util.StringToBigInt(req.Amount)
	if err != nil {
		return err
	}

	transferAmt, feeAmt, _, err := ledger.SwapCurrency(c.Context(), req.FromAsset, req.ToAsset, amount, 0.05)
	if err != nil {
		return err
	}

	if amount.Sign() <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid from_amount",
		})
	}

	if req.IdempotencyKey == "" {
		req.IdempotencyKey = uuid.New().String()
	}

	result, err := h.repo.Swap(c.Context(), req.IdempotencyKey, userID, req.FromAsset, req.ToAsset, amount, transferAmt, feeAmt)
	if err != nil {
		if err == ledger.ErrInsufficientBalance {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "insufficient balance",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("swap failed: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"transaction_id":  result.TxnID,
		"already_exists":  result.AlreadyExists,
		"idempotency_key": req.IdempotencyKey,
	})
}

func (h *LedgerHandler) SwapQuote(c *fiber.Ctx) error {
	var req struct {
		FromAsset string `json:"from_asset"`
		ToAsset   string `json:"to_asset"`
		Amount    string `json:"amount"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if !ledger.IsValidAsset(req.FromAsset) || !ledger.IsValidAsset(req.ToAsset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	if req.FromAsset == req.ToAsset {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot swap same asset",
		})
	}

	amount, err := util.StringToBigInt(req.Amount)
	if err != nil {
		return err
	}

	transferAmt, feeAmt, convRate, err := ledger.SwapCurrency(c.Context(), req.FromAsset, req.ToAsset, amount, 0.05)
	if err != nil {
		return err
	}

	if amount.Sign() <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid from_amount",
		})
	}

	return c.JSON(fiber.Map{
		"from_amount": amount.String(),
		"to_amount":   transferAmt.String(),
		"fee":         feeAmt.String(),
		"rate":        convRate.String(),
	})
}

func getUserIDFromContext(c *fiber.Ctx) int64 {
	user := c.Locals(middleware.UserDataContextKey).(*user.User)
	return user.ID
}
