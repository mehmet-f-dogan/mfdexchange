package withdrawal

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

const (
	BTCRequiredConfirmations = 6
	ETHRequiredConfirmations = 12
	MFDRequiredConfirmations = 1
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

func (s *Service) RequestWithdrawal(ctx context.Context, userID int64, asset, toAddress string, amount *big.Int) (int64, error) {
	userAcc, err := s.ledgerRepo.GetUserAccount(ctx, userID, asset)
	if err != nil {
		return 0, fmt.Errorf("get user account: %w", err)
	}

	if err := s.ledgerRepo.CheckBalance(ctx, userAcc.ID, amount); err != nil {
		return 0, err
	}

	requiredConfs := BTCRequiredConfirmations
	switch asset {
	case "WEI":
		requiredConfs = ETHRequiredConfirmations
	case "MFD":
		requiredConfs = MFDRequiredConfirmations
	}

	fee := new(big.Int).Mul(amount, big.NewInt(5))
	fee.Div(fee, big.NewInt(100))

	withdrawAmount := new(big.Int).Sub(amount, fee)
	var withdrawalID int64
	err = s.db.QueryRowContext(ctx,
		`INSERT INTO withdrawals (user_id, asset, to_address, amount, fee, status, required_confirmations)
		 VALUES ($1, $2, $3, $4, $5, 'pending', $6)
		 RETURNING id`,
		userID, asset, toAddress, withdrawAmount.String(), fee.String(), requiredConfs).Scan(&withdrawalID)
	if err != nil {
		return 0, err
	}

	hotWallet, err := s.ledgerRepo.GetSystemAccount(ctx, asset, ledger.AccountTypeHotWallet)
	if err != nil {
		return 0, fmt.Errorf("get hot wallet: %w", err)
	}

	meta := map[string]interface{}{
		"withdrawal_id": withdrawalID,
		"to_address":    toAddress,
	}

	result, err := s.ledgerRepo.WithdrawalDebitWithValidation(
		ctx,
		fmt.Sprintf("withdrawal-%d", withdrawalID),
		userAcc.ID,
		hotWallet.ID,
		hotWallet.ID,
		withdrawAmount,
		fee,
		meta,
	)
	if err != nil {
		s.db.ExecContext(ctx, `DELETE FROM withdrawals WHERE id = $1`, withdrawalID)
		return 0, fmt.Errorf("debit ledger: %w", err)
	}

	_, err = s.db.ExecContext(ctx,
		`UPDATE withdrawals SET ledger_txn_id = $1 WHERE id = $2`,
		result.TxnID, withdrawalID)
	if err != nil {
		return 0, err
	}

	log.Printf("Withdrawal requested: id=%d user=%d asset=%s amount=%s",
		withdrawalID, userID, asset, amount.String())

	return withdrawalID, nil
}

func (s *Service) ProcessPendingWithdrawals(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, asset, to_address, amount, fee
		 FROM withdrawals
		 WHERE status = 'pending'
		 ORDER BY requested_at ASC
		 LIMIT 10`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, userID int64
		var asset, toAddress, amountStr, feeStr string
		if err := rows.Scan(&id, &userID, &asset, &toAddress, &amountStr, &feeStr); err != nil {
			log.Printf("Error scanning withdrawal: %v", err)
			continue
		}

		amount := new(big.Int)
		amount.SetString(amountStr, 10)

		if err := s.processWithdrawal(ctx, id, asset, toAddress, amount); err != nil {
			log.Printf("Error processing withdrawal %d: %v", id, err)

			s.db.ExecContext(ctx,
				`UPDATE withdrawals SET status = 'failed', error_message = $1 WHERE id = $2`,
				err.Error(), id)
		}
	}

	return nil
}

func (s *Service) processWithdrawal(ctx context.Context, withdrawalID int64, asset, toAddress string, amount *big.Int) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE withdrawals SET status = 'processing' WHERE id = $1`,
		withdrawalID)
	if err != nil {
		return err
	}

	var txHash string
	switch asset {
	case "SAT":
		txHash, err = s.processBTCWithdrawal(toAddress, amount)
	case "WEI":
		txHash, err = s.processETHWithdrawal(ctx, toAddress, amount)
	case "MFD":
		txHash, err = s.processMFDWithdrawal(ctx, toAddress, amount)
	default:
		return fmt.Errorf("unsupported asset: %s", asset)
	}

	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx,
		`UPDATE withdrawals 
		 SET status = 'broadcast', tx_hash = $1, broadcast_at = now()
		 WHERE id = $2`,
		txHash, withdrawalID)
	if err != nil {
		return err
	}

	log.Printf("Withdrawal broadcast: id=%d tx=%s", withdrawalID, txHash)
	return nil
}

func (s *Service) processBTCWithdrawal(toAddress string, amount *big.Int) (string, error) {
	txHash, err := s.btcClient.Withdraw(toAddress, amount)
	if err != nil {
		return "", fmt.Errorf("send btc: %w", err)
	}
	return txHash, nil
}

func (s *Service) processETHWithdrawal(ctx context.Context, toAddress string, amount *big.Int) (string, error) {
	txHash, err := s.ethClient.Withdraw(ctx, toAddress, amount)
	if err != nil {
		return "", fmt.Errorf("send eth: %w", err)
	}

	return txHash, nil
}

func (s *Service) processMFDWithdrawal(ctx context.Context, toAddress string, amount *big.Int) (string, error) {

	hotWallet, err := s.walletSvc.GetSystemWalletAddress(ctx, "MFD", "hot")
	if err != nil {
		return "", fmt.Errorf("get hot wallet: %w", err)
	}

	nonce, _ := s.mfdService.GetNonce(ctx, hotWallet)
	txHash, err := s.mfdService.SendDefaultTransaction(ctx, mfd.Transaction{
		From:      hotWallet,
		To:        toAddress,
		Amount:    amount.Int64(),
		Nonce:     nonce,
		Meta:      nil,
		Signature: "",
	})
	if err != nil {
		return "", fmt.Errorf("send mfd: %w", err)
	}

	return txHash, nil
}

func (s *Service) MonitorWithdrawals(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, asset, tx_hash, confirmations, required_confirmations
		 FROM withdrawals
		 WHERE status = 'broadcast'`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var asset, txHash string
		var confirmations, requiredConfs int
		if err := rows.Scan(&id, &asset, &txHash, &confirmations, &requiredConfs); err != nil {
			log.Printf("Error scanning withdrawal: %v", err)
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

		if currentConfs != confirmations {
			_, err := s.db.ExecContext(ctx,
				`UPDATE withdrawals SET confirmations = $1 WHERE id = $2`,
				currentConfs, id)
			if err != nil {
				log.Printf("Error updating confirmations: %v", err)
				continue
			}

			if currentConfs >= requiredConfs {
				_, err := s.db.ExecContext(ctx,
					`UPDATE withdrawals SET status = 'confirmed', confirmed_at = now() WHERE id = $1`,
					id)
				if err != nil {
					log.Printf("Error updating withdrawal status: %v", err)
				} else {
					log.Printf("Withdrawal confirmed: id=%d tx=%s", id, txHash)
				}
			}
		}
	}

	return nil
}

func (s *Service) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("Withdrawal processor started")

	for {
		select {
		case <-ctx.Done():
			log.Println("Withdrawal processor stopped")
			return
		case <-ticker.C:
			if err := s.ProcessPendingWithdrawals(ctx); err != nil {
				log.Printf("Error processing withdrawals: %v", err)
			}
			if err := s.MonitorWithdrawals(ctx); err != nil {
				log.Printf("Error monitoring withdrawals: %v", err)
			}
		}
	}
}

func (s *Service) GetWithdrawalStatus(ctx context.Context, withdrawalID int64) (*WithdrawalStatus, error) {
	status := &WithdrawalStatus{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, asset, to_address, amount, fee, tx_hash, status, confirmations, required_confirmations, error_message, requested_at, confirmed_at
		 FROM withdrawals
		 WHERE id = $1`,
		withdrawalID).Scan(
		&status.ID, &status.UserID, &status.Asset, &status.ToAddress,
		&status.Amount, &status.Fee, &status.TxHash, &status.Status,
		&status.Confirmations, &status.RequiredConfirmations, &status.ErrorMessage,
		&status.RequestedAt, &status.ConfirmedAt)
	if err != nil {
		return nil, err
	}
	return status, nil
}

type WithdrawalStatus struct {
	ID                    int64
	UserID                int64
	Asset                 string
	ToAddress             string
	Amount                string
	Fee                   string
	TxHash                sql.NullString
	Status                string
	Confirmations         int
	RequiredConfirmations int
	ErrorMessage          sql.NullString
	RequestedAt           time.Time
	ConfirmedAt           sql.NullTime
}
