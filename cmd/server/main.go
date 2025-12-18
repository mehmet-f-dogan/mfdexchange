package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/mehmetfdogan/mfdexchange/hooks"
	"github.com/mehmetfdogan/mfdexchange/internal/api/handlers"
	"github.com/mehmetfdogan/mfdexchange/internal/api/middleware"
	"github.com/mehmetfdogan/mfdexchange/internal/auth"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/coinservices"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/deposit"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/transfer"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/withdrawal"
	"github.com/mehmetfdogan/mfdexchange/internal/config"
	"github.com/mehmetfdogan/mfdexchange/internal/ledger"
	"github.com/mehmetfdogan/mfdexchange/internal/reconciliation"
	"github.com/mehmetfdogan/mfdexchange/store"
	"github.com/mehmetfdogan/mfdexchange/user"

	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		fx.Provide(newConfigService),

		fx.Provide(newBtcClient),
		fx.Provide(newEthClient),
		fx.Provide(newMfdService),

		fx.Provide(newDB),
		fx.Provide(newLedgerRepo),

		fx.Provide(newAuthService),
		fx.Provide(newUserService),
		fx.Provide(newWalletService),
		fx.Provide(newReconciliationService),
		fx.Provide(newDepositMonitor),
		fx.Provide(newTransferService),
		fx.Provide(newWithdrawalService),

		fx.Provide(newAuthHandler),
		fx.Provide(newLedgerHandler),
		fx.Provide(newBcHandler),
		fx.Provide(newReconHandler),

		fx.Provide(middleware.NewRoleLimitMiddleware),
		fx.Provide(middleware.NewRoleResolveMiddleware),

		fx.Provide(newServer),

		fx.StartTimeout(5*time.Minute),
		fx.StopTimeout(30*time.Second),

		fx.Invoke(registerHooks),
		fx.Invoke(registerHandlersAndListen),
		fx.Invoke(registerWorkers),
	)
	app.Run()
}

func registerHooks(lc fx.Lifecycle, walletService *wallet.Service, userService user.Service, repo *ledger.Repo) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return hooks.OnStart(ctx, walletService, userService, repo)
		},
		OnStop: func(ctx context.Context) error {
			return hooks.OnStop(ctx)
		},
	})
}

func newConfigService() (config.Service, error) {
	configService, err := config.NewConfigService()
	if err != nil {
		return nil, err
	}

	if err = loadDemoValues(configService); err != nil {
		return nil, err
	}

	return configService, nil
}

func loadDemoValues(cfg config.Service) error {
	values := map[string]string{
		// Vault
		"VAULT_ADDR":  "http://vault:8200",
		"VAULT_TOKEN": "root",

		// Database
		"DSN": "postgres://postgres:postgres@server-db:5432/mfdexchange?sslmode=disable",

		// Kratos
		"KRATOS_PUBLIC": "http://kratos:4433",
		"KRATOS_ADMIN":  "http://kratos:4434",

		// Faucets
		"ETH_FAUCET_ADDRESS": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
		"ETH_FAUCET_PK":      "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",

		// Bitcoin
		"BTC_HOST": "btc-regtest:18443",
		"BTC_USER": "admin",
		"BTC_PASS": "pass",

		// Ethereum
		"ETH_RPC_URL": "http://eth-dev:8545",

		// MFDCoin
		"MFD_URL": "http://mfdcoin:6942",
	}

	port, ok := os.LookupEnv("SERVER_PORT")
	if !ok {
		port = "*8080"
	}
	values["SERVER_PORT"] = port

	for k, v := range values {
		err := cfg.Set(k, v)
		if err != nil {
			return err
		}
	}

	return nil
}

func newLedgerRepo(db *sql.DB) *ledger.Repo {
	return ledger.NewRepo(db)
}

func newDepositMonitor(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, walletSvc *wallet.Service, ledgerRepo *ledger.Repo) *deposit.Monitor {
	return deposit.NewMonitor(db, btcClient, ethClient, mfdService, walletSvc, ledgerRepo)
}

func newWithdrawalService(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, walletSvc *wallet.Service, ledgerRepo *ledger.Repo, configSvc config.Service) *withdrawal.Service {
	return withdrawal.NewService(db, btcClient, ethClient, mfdService, walletSvc, ledgerRepo, configSvc)
}

func newTransferService(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, walletSvc *wallet.Service, ledgerRepo *ledger.Repo, configSvc config.Service) *transfer.Service {
	return transfer.NewService(db, btcClient, ethClient, mfdService, walletSvc, ledgerRepo, configSvc)
}

func newLedgerHandler(repo *ledger.Repo) *handlers.LedgerHandler {
	return handlers.NewLedgerHandler(repo)
}

func newAuthHandler(authService auth.Service, userService user.Service, walletService *wallet.Service, repo *ledger.Repo) *handlers.AuthHandler {
	return handlers.NewAuthHandler(authService, userService, walletService, repo)
}

func newAuthService(cfg config.Service) (auth.Service, error) {
	return auth.NewAuthService(cfg)
}

func newUserService(db *sql.DB) (user.Service, error) {
	return user.NewService(user.NewRepo(db)), nil
}

func newBtcClient(cfg config.Service) (*coinservices.BtcClient, error) {
	host, ok := cfg.GetOrDefault("BTC_HOST", "")
	if !ok {
		return nil, fmt.Errorf("couldn't load BTC_HOST")
	}

	user, ok := cfg.GetOrDefault("BTC_USER", "")
	if !ok {
		return nil, fmt.Errorf("couldn't load BTC_USER")
	}

	pass, ok := cfg.GetOrDefault("BTC_PASS", "")
	if !ok {
		return nil, fmt.Errorf("couldn't load BTC_PASS")
	}

	return coinservices.NewBtcClient(host, user, pass)
}

func newEthClient(cfg config.Service) (*coinservices.EthClient, error) {
	ethRpcUrl, ok := cfg.GetOrDefault("ETH_RPC_URL", "")
	if !ok {
		return nil, fmt.Errorf("couldn't load BTC_HOST")
	}

	ethPk, ok := cfg.GetOrDefault("ETH_FAUCET_PK", "")
	if !ok {
		return nil, fmt.Errorf("couldn't load BTC_HOST")
	}

	return coinservices.NewEthClient(ethRpcUrl, ethPk)
}

func newMfdService(cfg config.Service) (coinservices.MfdService, error) {
	return coinservices.NewService(cfg)
}

func newWalletService(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, configSvc config.Service) *wallet.Service {
	return wallet.NewService(db, btcClient, ethClient, mfdService, configSvc)
}

func newReconciliationService(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, walletSvc *wallet.Service) *reconciliation.Service {
	return reconciliation.NewService(db, btcClient, ethClient, mfdService, walletSvc)
}

func newDB(cfg config.Service) (*sql.DB, error) {
	return store.NewDB(cfg)
}

func newBcHandler(walletSvc *wallet.Service, withdrawalSvc *withdrawal.Service, transferSvc *transfer.Service) *handlers.BlockchainHandler {
	return handlers.NewBlockchainHandler(walletSvc, withdrawalSvc, transferSvc)
}

func newReconHandler(svc *reconciliation.Service) *handlers.ReconciliationHandler {
	return handlers.NewReconciliationHandler(svc)
}

func newServer(
	roleLimitMiddleware *middleware.RoleLimitMiddleware,
	roleResolveMiddleware *middleware.RoleResolveMiddleware,

	authHandler *handlers.AuthHandler,
	ledgerHandler *handlers.LedgerHandler,
	blockchainHandler *handlers.BlockchainHandler,
	reconHandler *handlers.ReconciliationHandler,

	withdrawalSvc *withdrawal.Service,
	walletSvc *wallet.Service,
	transferSvc *transfer.Service,
	reconciliationSvc *reconciliation.Service,
	userSvc user.Service,

	ledgerRepo *ledger.Repo,

	btcClient *coinservices.BtcClient,
	ethClient *coinservices.EthClient,
	mfdService coinservices.MfdService,

	db *sql.DB,

	depositMonitor *deposit.Monitor,
) *fiber.App {
	base := fiber.New()

	base.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "*",
		AllowMethods: "*",
	}))

	base.Use(roleResolveMiddleware.Resolve())

	base.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "healthy"})
	})

	api := base.Group("/api/v1")
	api.Post("/auth/register", func(c *fiber.Ctx) error {
		return authHandler.Register(c, func(c context.Context, u *user.User) error {
			return hooks.OnUserRegister(c, userSvc, walletSvc, ledgerRepo, u)
		})
	})
	api.Post("/auth/login", authHandler.Login)

	userOnly := api.Group("", roleLimitMiddleware.Limit([]user.Role{user.ADMIN, user.USER}))

	userOnly.Post("/auth/logout", authHandler.Logout)
	userOnly.Get("/auth/me", authHandler.Me)

	userOnly.Get("/ledger/balances", ledgerHandler.GetBalances)
	userOnly.Get("/ledger/balances/:asset", ledgerHandler.GetAssetBalance)
	userOnly.Get("/ledger/transactions", ledgerHandler.GetTransactionHistory)
	userOnly.Get("/ledger/transactions/:id", ledgerHandler.GetTransaction)
	userOnly.Post("/ledger/transfer", ledgerHandler.InternalTransfer)
	userOnly.Post("/ledger/swap", ledgerHandler.Swap)
	userOnly.Post("/ledger/swap/quote", ledgerHandler.SwapQuote)

	userOnly.Get("/wallet/address/:asset", blockchainHandler.GetDepositAddress)
	userOnly.Post("/wallet/withdraw", blockchainHandler.RequestWithdrawal)
	userOnly.Get("/wallet/withdrawal/:id", blockchainHandler.GetWithdrawalStatus)

	admin := api.Group("/admin", roleLimitMiddleware.Limit([]user.Role{user.ADMIN}))

	admin.Get("/system/balances", func(c *fiber.Ctx) error {
		balances := make(map[string]map[string]string)

		for _, asset := range ledger.SupportedAssets {
			balances[asset] = make(map[string]string)

			hotWallet, err := ledgerRepo.GetSystemAccount(c.Context(), asset, ledger.AccountTypeHotWallet)
			if err == nil {
				balances[asset]["hot_wallet"] = hotWallet.Balance.String()
			}

			feeAcc, err := ledgerRepo.GetSystemAccount(c.Context(), asset, ledger.AccountTypeFeeCollection)
			if err == nil {
				balances[asset]["fee_collection"] = feeAcc.Balance.String()
			}

			coldStorage, err := ledgerRepo.GetSystemAccount(c.Context(), asset, ledger.AccountTypeColdStorage)
			if err == nil {
				balances[asset]["cold_storage"] = coldStorage.Balance.String()
			}
		}

		return c.JSON(balances)
	})

	admin.Get("/system/status", func(c *fiber.Ctx) error {
		btcBalance, btcErr := btcClient.GetWalletBalance("hot")
		btcResp := fiber.Map{
			"connected": false,
			"balance":   "unknown",
			"network":   "regtest",
		}
		if btcErr == nil {
			btcResp["connected"] = true
			btcResp["balance"] = btcBalance.String()
		}

		ethBlock, ethErr := ethClient.GetBlockNumber(c.Context())
		ethResp := fiber.Map{
			"connected":    false,
			"block_number": -1,
			"network":      "dev",
		}
		if ethErr == nil {
			ethResp["connected"] = true
			ethResp["block_number"] = ethBlock
		}

		mfdChain, mfdErr := mfdService.GetChain(c.Context())
		mfdResp := fiber.Map{
			"connected":  false,
			"chain_size": -1,
			"network":    "dev",
		}
		if mfdErr == nil {
			mfdResp["connected"] = true
			mfdResp["chain_size"] = len(mfdChain)
		}

		return c.JSON(fiber.Map{
			"blockchain": fiber.Map{
				"sat": btcResp,
				"wei": ethResp,
				"mfd": mfdResp,
			},
			"services": fiber.Map{
				"deposit_monitor":         "running",
				"withdrawal_processor":    "running",
				"wallet_transfer_monitor": "running",
			},
		})
	})

	admin.Get("/deposits/pending", func(c *fiber.Ctx) error {
		rows, err := db.QueryContext(c.Context(),
			`SELECT id, user_id, asset, address, tx_hash, amount, confirmations, status, detected_at
			 FROM deposits 
			 WHERE status IN ('pending', 'confirmed')
			 ORDER BY detected_at DESC
			 LIMIT 50`)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var deposits []map[string]interface{}
		for rows.Next() {
			var id, userID int64
			var asset, address, txHash, amount, status string
			var confirmations int
			var detectedAt time.Time
			if err := rows.Scan(&id, &userID, &asset, &address, &txHash, &amount, &confirmations, &status, &detectedAt); err != nil {
				continue
			}
			deposits = append(deposits, map[string]interface{}{
				"id":            id,
				"user_id":       userID,
				"asset":         asset,
				"address":       address,
				"tx_hash":       txHash,
				"amount":        amount,
				"confirmations": confirmations,
				"status":        status,
				"detected_at":   detectedAt,
			})
		}

		return c.JSON(fiber.Map{"deposits": deposits})
	})

	admin.Get("/withdrawals/pending", func(c *fiber.Ctx) error {
		rows, err := db.QueryContext(c.Context(),
			`SELECT id, user_id, asset, to_address, amount, fee, tx_hash, status, confirmations, requested_at
			 FROM withdrawals 
			 WHERE status IN ('pending', 'processing', 'broadcast')
			 ORDER BY requested_at DESC
			 LIMIT 50`)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var withdrawals []map[string]interface{}
		for rows.Next() {
			var id, userID int64
			var asset, toAddress, amount, fee, status string
			var txHash *string
			var confirmations int
			var requestedAt time.Time
			if err := rows.Scan(&id, &userID, &asset, &toAddress, &amount, &fee, &txHash, &status, &confirmations, &requestedAt); err != nil {
				continue
			}
			withdrawals = append(withdrawals, map[string]interface{}{
				"id":            id,
				"user_id":       userID,
				"asset":         asset,
				"to_address":    toAddress,
				"amount":        amount,
				"fee":           fee,
				"tx_hash":       txHash,
				"status":        status,
				"confirmations": confirmations,
				"requested_at":  requestedAt,
			})
		}

		return c.JSON(fiber.Map{"withdrawals": withdrawals})
	})

	admin.Post("/reconciliation/run", reconHandler.RunReconciliation)
	admin.Get("/reconciliation/runs", reconHandler.GetRecentRuns)
	admin.Get("/reconciliation/runs/:id", reconHandler.GetRun)
	admin.Get("/reconciliation/runs/:id/issues", reconHandler.GetIssues)

	admin.Get("/wallet/system/:asset", blockchainHandler.GetSystemWallets)
	admin.Post("/wallet/transfer/cold", blockchainHandler.TransferToCold)
	admin.Post("/wallet/transfer/hot", blockchainHandler.TransferToHot)
	admin.Get("/wallet/transfer/:id", blockchainHandler.GetTransferStatus)
	admin.Post("/wallet/sync/:asset/:type", blockchainHandler.SyncWalletBalance)

	return base
}

func registerWorkers(lc fx.Lifecycle, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, depositMonitor *deposit.Monitor, withdrawalSvc *withdrawal.Service, transferSvc *transfer.Service, reconciliationSvc *reconciliation.Service) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			workerCtx, cancel := context.WithCancel(context.Background())

			go depositMonitor.Start(workerCtx, 30*time.Second)
			go withdrawalSvc.Start(workerCtx, 15*time.Second)
			go transferSvc.Start(workerCtx, 30*time.Second)
			go reconciliationSvc.StartAutoReconciliation(workerCtx, 5*time.Minute)
			go coinservices.StartGeneratingBlocks(workerCtx, 15*time.Second, btcClient, ethClient, mfdService)

			lc.Append(fx.Hook{
				OnStop: func(ctx context.Context) error {
					cancel()
					return nil
				},
			})

			return nil
		},
	})
}

func registerHandlersAndListen(lc fx.Lifecycle, cfg config.Service, server *fiber.App) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				port, _ := cfg.GetOrDefault("SERVER_PORT", "8080")
				if err := server.Listen(":" + port); err != nil {
					log.Fatalf("server closed: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if err := server.Shutdown(); err != nil {
				log.Fatalf("server shutdown failed: %v", err)
				return err
			}

			return nil
		},
	})
}
