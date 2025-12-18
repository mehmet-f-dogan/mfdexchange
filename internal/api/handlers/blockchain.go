package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/transfer"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/withdrawal"
	"github.com/mehmetfdogan/mfdexchange/util"
)

type BlockchainHandler struct {
	walletSvc     *wallet.Service
	withdrawalSvc *withdrawal.Service
	transferSvc   *transfer.Service
}

func NewBlockchainHandler(walletSvc *wallet.Service, withdrawalSvc *withdrawal.Service, transferSvc *transfer.Service) *BlockchainHandler {
	return &BlockchainHandler{
		walletSvc:     walletSvc,
		withdrawalSvc: withdrawalSvc,
		transferSvc:   transferSvc,
	}
}

func (h *BlockchainHandler) GetDepositAddress(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	asset := c.Params("asset")

	if !isValidAsset(asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	address, _, err := h.walletSvc.GenerateDepositAddress(c.Context(), userID, asset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to generate address",
		})
	}

	return c.JSON(fiber.Map{
		"asset":   asset,
		"address": address,
	})
}

func (h *BlockchainHandler) RequestWithdrawal(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)

	var req struct {
		Asset     string `json:"asset"`
		ToAddress string `json:"to_address"`
		Amount    string `json:"amount"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if !isValidAsset(req.Asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	amount, err := util.StringToBigInt(req.Amount)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	withdrawalID, err := h.withdrawalSvc.RequestWithdrawal(
		c.Context(),
		userID,
		req.Asset,
		req.ToAddress,
		amount,
	)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"withdrawal_id": withdrawalID,
		"status":        "pending",
	})
}

func (h *BlockchainHandler) GetWithdrawalStatus(c *fiber.Ctx) error {
	withdrawalID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid withdrawal id",
		})
	}

	status, err := h.withdrawalSvc.GetWithdrawalStatus(c.Context(), withdrawalID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "withdrawal not found",
		})
	}

	return c.JSON(status)
}

func (h *BlockchainHandler) GetSystemWallets(c *fiber.Ctx) error {
	asset := c.Params("asset")

	if !isValidAsset(asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	hotWalletAddr, err := h.walletSvc.GetSystemWalletAddress(c.Context(), asset, "hot")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get hot wallet",
		})
	}

	hotWalletBalance, err := h.walletSvc.GetSystemWalletBalanceDB(c.Context(), asset, "hot")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get hot wallet",
		})
	}

	coldWalletAddr, err := h.walletSvc.GetSystemWalletAddress(c.Context(), asset, "cold")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get cold wallet",
		})
	}

	coldWalletBalance, err := h.walletSvc.GetSystemWalletBalanceDB(c.Context(), asset, "cold")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get hot wallet",
		})
	}

	return c.JSON(fiber.Map{
		"asset": asset,
		"hot": fiber.Map{
			"address": hotWalletAddr,
			"balance": hotWalletBalance,
		},
		"cold": fiber.Map{
			"address": coldWalletAddr,
			"balance": coldWalletBalance,
		},
	})
}

func (h *BlockchainHandler) TransferToCold(c *fiber.Ctx) error {
	var req struct {
		Asset  string `json:"asset"`
		Amount string `json:"amount"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if !isValidAsset(req.Asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	amountInt, err := util.StringToBigInt(req.Amount)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	transferID, err := h.transferSvc.TransferToCold(
		c.Context(),
		req.Asset,
		amountInt,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"transfer_id": transferID,
		"status":      "pending",
	})
}

func (h *BlockchainHandler) TransferToHot(c *fiber.Ctx) error {
	var req struct {
		Asset  string `json:"asset"`
		Amount string `json:"amount"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if !isValidAsset(req.Asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	amountInt, err := util.StringToBigInt(req.Amount)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	transferID, err := h.transferSvc.TransferToHot(
		c.Context(),
		req.Asset,
		amountInt,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"transfer_id": transferID,
		"status":      "pending",
	})
}

func (h *BlockchainHandler) GetTransferStatus(c *fiber.Ctx) error {
	transferID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid transfer id",
		})
	}

	status, err := h.transferSvc.GetTransferStatus(c.Context(), transferID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "transfer not found",
		})
	}

	return c.JSON(status)
}

func (h *BlockchainHandler) SyncWalletBalance(c *fiber.Ctx) error {
	asset := c.Params("asset")
	walletType := c.Params("type")

	if !isValidAsset(asset) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid asset",
		})
	}

	if walletType != "hot" && walletType != "cold" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid wallet type (must be 'hot' or 'cold')",
		})
	}

	walletAddr, err := h.walletSvc.GetSystemWalletAddress(c.Context(), asset, walletType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get wallet",
		})
	}

	h.walletSvc.UpdateWalletBalances(c.Context())
	walletBalance, err := h.walletSvc.GetSystemWalletBalanceDB(c.Context(), asset, walletType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to get wallet",
		})
	}

	return c.JSON(fiber.Map{
		"asset":   asset,
		"type":    walletType,
		"address": walletAddr,
		"balance": walletBalance,
	})
}

func isValidAsset(asset string) bool {
	return asset == "SAT" || asset == "WEI" || asset == "MFD"
}
