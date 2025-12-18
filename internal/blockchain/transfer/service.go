package transfer

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/coinservices"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/mfd"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
	"github.com/mehmetfdogan/mfdexchange/internal/config"
	"github.com/mehmetfdogan/mfdexchange/internal/ledger"
)

type Service struct {
	db         *sql.DB
	btcClient  *coinservices.BtcClient
	ethClient  *coinservices.EthClient
	mfdService coinservices.MfdService
	walletSvc  *wallet.Service
	ledgerRepo *ledger.Repo
	configSvc  config.Service
}

func NewService(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, walletSvc *wallet.Service, ledgerRepo *ledger.Repo, configSvc config.Service) *Service {
	return &Service{
		db:         db,
		btcClient:  btcClient,
		ethClient:  ethClient,
		mfdService: mfdService,
		walletSvc:  walletSvc,
		ledgerRepo: ledgerRepo,
		configSvc:  configSvc,
	}
}

func (s *Service) TransferToCold(ctx context.Context, asset string, amount *big.Int) (int64, error) {
	return s.transfer(ctx, asset, "hot", "cold", amount)
}

func (s *Service) TransferToHot(ctx context.Context, asset string, amount *big.Int) (int64, error) {
	return s.transfer(ctx, asset, "cold", "hot", amount)
}

func (s *Service) transfer(ctx context.Context, asset, fromWallet, toWallet string, amount *big.Int) (int64, error) {
	from, err := s.walletSvc.GetSystemWalletAddress(ctx, asset, fromWallet)
	if err != nil {
		return 0, fmt.Errorf("get %s wallet: %w", fromWallet, err)
	}

	to, err := s.walletSvc.GetSystemWalletAddress(ctx, asset, toWallet)
	if err != nil {
		return 0, fmt.Errorf("get %s wallet: %w", toWallet, err)
	}

	var transferID int64
	err = s.db.QueryRowContext(ctx,
		`INSERT INTO wallet_transfers (asset, from_wallet, to_wallet, amount, status)
		 VALUES ($1, $2, $3, $4, 'pending')
		 RETURNING id`,
		asset, fromWallet, toWallet, amount.String()).Scan(&transferID)
	if err != nil {
		return 0, err
	}

	var txHash string
	switch asset {
	case "SAT":
		txHash, err = s.btcClient.Transfer(from, to, amount)
	case "WEI":
		txHash, err = s.ethClient.Transfer(ctx, from, to, amount)
	case "MFD":
		txHash, err = s.mfdService.SendDefaultTransaction(ctx, mfd.Transaction{
			From:   from,
			To:     to,
			Amount: amount.Int64(),
			Meta:   nil,
		})
	default:
		return 0, fmt.Errorf("unsupported asset: %s", asset)
	}

	if err != nil {
		s.db.ExecContext(ctx,
			`UPDATE wallet_transfers SET status = 'failed' WHERE id = $1`,
			transferID)
		return 0, fmt.Errorf("send transaction: %w", err)
	}

	_, err = s.db.ExecContext(ctx,
		`UPDATE wallet_transfers SET tx_hash = $1, status = 'broadcast' WHERE id = $2`,
		txHash, transferID)
	if err != nil {
		return 0, err
	}

	log.Printf("Wallet transfer initiated: id=%d %s->%s %s amount=%s tx=%s",
		transferID, fromWallet, toWallet, asset, amount.String(), txHash)

	return transferID, nil
}

func (s *Service) MonitorTransfers(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, asset, from_wallet, to_wallet, amount, tx_hash, confirmations
		 FROM wallet_transfers
		 WHERE status = 'broadcast'`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var asset, fromWallet, toWallet, amountStr, txHash string
		var confirmations int
		if err := rows.Scan(&id, &asset, &fromWallet, &toWallet, &amountStr, &txHash, &confirmations); err != nil {
			log.Printf("Error scanning transfer: %v", err)
			continue
		}

		var currentConfs int
		switch asset {
		case "SAT":
			currentConfs, err = s.btcClient.GetConfirmations(txHash)
		case "WEI":
			currentConfs, err = s.ethClient.GetConfirmations(ctx, txHash)
		case "MFD":
			currentConfs, err = s.mfdService.GetConfirmations(ctx, txHash)
		}

		if err != nil {
			log.Printf("Error getting confirmations for %s: %v", txHash, err)
			continue
		}

		requiredConfs := 6
		switch asset {
		case "WEI":
			requiredConfs = 12
		case "MFD":
			requiredConfs = 1
		}

		if currentConfs != confirmations {
			_, err := s.db.ExecContext(ctx,
				`UPDATE wallet_transfers SET confirmations = $1 WHERE id = $2`,
				currentConfs, id)
			if err != nil {
				log.Printf("Error updating confirmations: %v", err)
				continue
			}

			if currentConfs >= requiredConfs {
				amount := new(big.Int)
				amount.SetString(amountStr, 10)

				if err := s.updateLedger(ctx, id, asset, fromWallet, toWallet, amount, txHash); err != nil {
					log.Printf("Error updating ledger for transfer %d: %v", id, err)
				}
			}
		}
	}

	return nil
}

func (s *Service) updateLedger(ctx context.Context, transferID int64, asset, fromWallet, toWallet string, amount *big.Int, txHash string) error {

	fromAcc, err := s.ledgerRepo.GetSystemAccount(ctx, asset, s.accountType(fromWallet))
	if err != nil {
		return err
	}

	toAcc, err := s.ledgerRepo.GetSystemAccount(ctx, asset, s.accountType(toWallet))
	if err != nil {
		return err
	}

	meta := map[string]interface{}{
		"transfer_id": transferID,
		"tx_hash":     txHash,
		"type":        "wallet_transfer",
	}

	neg := new(big.Int).Neg(amount)
	input := &ledger.TxnInput{
		Type:           "wallet_transfer",
		IdempotencyKey: fmt.Sprintf("wallet-transfer-%d", transferID),
		Entries: []ledger.Entry{
			{AccountID: fromAcc.ID, Amount: neg, Meta: meta},
			{AccountID: toAcc.ID, Amount: amount, Meta: meta},
		},
	}

	result, err := s.ledgerRepo.Transact(ctx, input)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx,
		`UPDATE wallet_transfers
				 SET status = 'confirmed', ledger_txn_id = $1, confirmed_at = now()
				 WHERE id = $2`,
		result.TxnID, transferID)
	if err != nil {
		return err
	}

	log.Printf("Wallet transfer confirmed: id=%d ledger_txn=%d", transferID, result.TxnID)

	return nil
}

func (s *Service) accountType(walletType string) string {
	if walletType == "hot" {
		return ledger.AccountTypeHotWallet
	}
	return ledger.AccountTypeColdStorage
}

func (s *Service) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("Wallet transfer monitor started")

	for {
		select {
		case <-ctx.Done():
			log.Println("Wallet transfer monitor stopped")
			return
		case <-ticker.C:
			if err := s.MonitorTransfers(ctx); err != nil {
				log.Printf("Error monitoring transfers: %v", err)
			}
		}
	}
}

func (s *Service) GetTransferStatus(ctx context.Context, transferID int64) (*TransferStatus, error) {
	status := &TransferStatus{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, asset, from_wallet, to_wallet, amount, tx_hash, status, confirmations, initiated_at, confirmed_at
		 FROM wallet_transfers
		 WHERE id = $1`,
		transferID).Scan(
		&status.ID, &status.Asset, &status.FromWallet, &status.ToWallet,
		&status.Amount, &status.TxHash, &status.Status, &status.Confirmations,
		&status.InitiatedAt, &status.ConfirmedAt)
	if err != nil {
		return nil, err
	}
	return status, nil
}

type TransferStatus struct {
	ID            int64
	Asset         string
	FromWallet    string
	ToWallet      string
	Amount        string
	TxHash        sql.NullString
	Status        string
	Confirmations int
	InitiatedAt   time.Time
	ConfirmedAt   sql.NullTime
}
