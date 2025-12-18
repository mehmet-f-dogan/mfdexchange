package deposit

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/coinservices"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
	"github.com/mehmetfdogan/mfdexchange/internal/ledger"
)

const (
	BTCRequiredConfirmations = 6
	ETHRequiredConfirmations = 12
	MFDRequiredConfirmations = 1
)

type Monitor struct {
	db         *sql.DB
	btcClient  *coinservices.BtcClient
	ethClient  *coinservices.EthClient
	mfdService coinservices.MfdService
	walletSvc  *wallet.Service
	ledgerRepo *ledger.Repo
}

func NewMonitor(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, walletSvc *wallet.Service, ledgerRepo *ledger.Repo) *Monitor {
	return &Monitor{
		db:         db,
		btcClient:  btcClient,
		ethClient:  ethClient,
		mfdService: mfdService,
		walletSvc:  walletSvc,
		ledgerRepo: ledgerRepo,
	}
}

func (m *Monitor) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("Deposit monitor started")

	for {
		select {
		case <-ctx.Done():
			log.Println("Deposit monitor stopped")
			return
		case <-ticker.C:
			if err := m.checkDeposits(ctx); err != nil {
				log.Printf("Error checking deposits: %v", err)
			}
		}
	}
}

func (m *Monitor) checkDeposits(ctx context.Context) error {
	if err := m.checkBTCDeposits(ctx); err != nil {
		log.Printf("BTC deposit check error: %v", err)
	}

	if err := m.checkETHDeposits(ctx); err != nil {
		log.Printf("ETH deposit check error: %v", err)
	}

	if err := m.checkMFDDeposits(ctx); err != nil {
		log.Printf("MFD deposit check error: %v", err)
	}

	if err := m.updateConfirmations(ctx); err != nil {
		log.Printf("Update confirmations error: %v", err)
	}

	return nil
}

func (m *Monitor) checkBTCDeposits(ctx context.Context) error {
	txs, err := m.btcClient.ListTransactions(100)
	if err != nil {
		return err
	}

	for _, tx := range txs {
		if tx.Category != "receive" {
			continue
		}

		exists, err := m.depositExists(ctx, tx.TxID, "SAT")
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		userID, err := m.walletSvc.GetUserByAddress(ctx, tx.Address, "SAT")
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return err
		}

		amt := tx.Amount * 1e8

		amtBi := big.NewInt(int64(amt))

		if err := m.recordDeposit(ctx, userID, "SAT", tx.Address, tx.TxID, amtBi, int(tx.Confirmations)); err != nil {
			log.Printf("Failed to record SAT deposit: %v", err)
		}
	}

	return nil
}

func (m *Monitor) checkETHDeposits(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx,
		`SELECT user_id, address FROM deposit_addresses WHERE asset = 'WEI'`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var addresses []struct {
		UserID  int64
		Address string
	}
	for rows.Next() {
		var a struct {
			UserID  int64
			Address string
		}
		if err := rows.Scan(&a.UserID, &a.Address); err != nil {
			return err
		}
		addresses = append(addresses, a)
	}

	currentBlock, err := m.ethClient.GetBlockNumber(ctx)
	if err != nil {
		return err
	}

	for _, addr := range addresses {
		txs, confs, err := m.ethClient.GetTransactionsByAddress(ctx, addr.Address, 0, currentBlock)
		if err != nil {
			log.Printf("Error getting WEI txs for %s: %v", addr.Address, err)
			continue
		}

		for idx, tx := range txs {
			if tx.To().Hex() != addr.Address {
				continue
			}

			exists, err := m.depositExists(ctx, tx.Hash().Hex(), "WEI")
			if err != nil {
				log.Printf("Error checking deposit existence: %v", err)
				continue
			}
			if exists {
				continue
			}

			if err := m.recordDeposit(ctx, addr.UserID, "WEI", addr.Address, tx.Hash().Hex(), tx.Value(), confs[idx]); err != nil {
				log.Printf("Failed to record WEI deposit: %v", err)
			}
		}
	}

	return nil
}

func (m *Monitor) checkMFDDeposits(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx,
		`SELECT user_id, address FROM deposit_addresses WHERE asset = 'MFD'`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var addresses []struct {
		UserID  int64
		Address string
	}
	for rows.Next() {
		var a struct {
			UserID  int64
			Address string
		}
		if err := rows.Scan(&a.UserID, &a.Address); err != nil {
			return err
		}
		addresses = append(addresses, a)
	}

	chain, err := m.mfdService.GetChain(ctx)
	if err != nil {
		return err
	}

	for _, addr := range addresses {
		for _, block := range chain {
			for _, tx := range block.Transactions {
				if tx.To != addr.Address {
					continue
				}
				hash := tx.Hash
				exists, err := m.depositExists(ctx, hash, "MFD")
				if err != nil {
					log.Printf("Error checking deposit existence: %v", err)
					continue
				}
				if exists {
					continue
				}
				confirmations, err := m.mfdService.GetConfirmations(ctx, hash)
				if err != nil {
					continue
				}
				if err := m.recordDeposit(ctx, addr.UserID, "MFD", addr.Address, hash, big.NewInt(tx.Amount), confirmations); err != nil {
					log.Printf("Failed to record MFD deposit: %v", err)
				}
			}
		}
	}

	return nil
}

func (m *Monitor) depositExists(ctx context.Context, txHash, asset string) (bool, error) {
	var exists bool
	err := m.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM deposits WHERE tx_hash = $1 AND asset = $2)`,
		txHash, asset).Scan(&exists)
	return exists, err
}

func (m *Monitor) recordDeposit(ctx context.Context, userID int64, asset, address, txHash string, amount *big.Int, confirmations int) error {
	requiredConfs := BTCRequiredConfirmations
	switch asset {
	case "ETH":
		requiredConfs = ETHRequiredConfirmations
	case "MFD":
		requiredConfs = MFDRequiredConfirmations
	}

	status := "pending"
	if confirmations >= requiredConfs {
		status = "confirmed"
	}

	_, err := m.db.ExecContext(ctx,
		`INSERT INTO deposits (user_id, asset, address, tx_hash, amount, confirmations, required_confirmations, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		userID, asset, address, txHash, amount.String(), confirmations, requiredConfs, status)

	if err != nil {
		return err
	}

	log.Printf("Recorded deposit: user=%d asset=%s amount=%s tx=%s confs=%d",
		userID, asset, amount.String(), txHash, confirmations)

	if status == "confirmed" {
		return m.processDeposit(ctx, txHash, asset)
	}

	return nil
}

func (m *Monitor) updateConfirmations(ctx context.Context) error {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, asset, tx_hash, confirmations, required_confirmations, status 
		 FROM deposits 
		 WHERE status IN ('pending', 'confirmed')`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var deposits []struct {
		ID            int64
		Asset         string
		TxHash        string
		Confirmations int
		RequiredConfs int
		Status        string
	}
	for rows.Next() {
		var d struct {
			ID            int64
			Asset         string
			TxHash        string
			Confirmations int
			RequiredConfs int
			Status        string
		}
		if err := rows.Scan(&d.ID, &d.Asset, &d.TxHash, &d.Confirmations, &d.RequiredConfs, &d.Status); err != nil {
			return err
		}
		deposits = append(deposits, d)
	}

	for _, dep := range deposits {
		var currentConfs int
		var err error

		switch dep.Asset {
		case "SAT":
			currentConfs, err = m.btcClient.GetConfirmations(dep.TxHash)
		case "WEI":
			currentConfs, err = m.ethClient.GetConfirmations(ctx, dep.TxHash)
		case "MFD":
			currentConfs, err = m.mfdService.GetConfirmations(ctx, dep.TxHash)
		}

		if err != nil {
			log.Printf("Error getting confirmations for %s: %v", dep.TxHash, err)
			continue
		}

		if currentConfs != dep.Confirmations {
			_, err := m.db.ExecContext(ctx,
				`UPDATE deposits SET confirmations = $1 WHERE id = $2`,
				currentConfs, dep.ID)
			if err != nil {
				log.Printf("Error updating confirmations: %v", err)
				continue
			}

			if dep.Status == "pending" && currentConfs >= dep.RequiredConfs {
				_, err := m.db.ExecContext(ctx,
					`UPDATE deposits SET status = 'confirmed', confirmed_at = now() WHERE id = $1`,
					dep.ID)
				if err != nil {
					log.Printf("Error updating deposit status: %v", err)
					continue
				}

				if err := m.processDeposit(ctx, dep.TxHash, dep.Asset); err != nil {
					log.Printf("Error processing deposit %s: %v", dep.TxHash, err)
				}
			}
		}
	}

	return nil
}

func (m *Monitor) processDeposit(ctx context.Context, txHash, asset string) error {
	var userID int64
	var amount, address string
	err := m.db.QueryRowContext(ctx,
		`SELECT user_id, amount, address FROM deposits WHERE tx_hash = $1 AND asset = $2`,
		txHash, asset).Scan(&userID, &amount, &address)
	if err != nil {
		return err
	}

	amountBig := new(big.Int)
	amountBig.SetString(amount, 10)

	userAcc, err := m.ledgerRepo.GetUserAccount(ctx, userID, asset)
	if err != nil {
		return fmt.Errorf("get user account: %w", err)
	}

	hotWallet, err := m.ledgerRepo.GetSystemAccount(ctx, asset, ledger.AccountTypeHotWallet)
	if err != nil {
		return fmt.Errorf("get hot wallet: %w", err)
	}

	meta := map[string]interface{}{
		"tx_hash": txHash,
		"address": address,
		"type":    "deposit",
	}

	result, err := m.ledgerRepo.DepositCredit(ctx, fmt.Sprintf("deposit-%s", txHash), userAcc.ID, hotWallet.ID, amountBig, meta)
	if err != nil {
		return fmt.Errorf("credit ledger: %w", err)
	}

	_, err = m.db.ExecContext(ctx,
		`UPDATE deposits 
		 SET status = 'credited', ledger_txn_id = $1, credited_at = now() 
		 WHERE tx_hash = $2 AND asset = $3`,
		result.TxnID, txHash, asset)
	if err != nil {
		return err
	}

	log.Printf("Processed deposit: user=%d asset=%s amount=%s tx=%s",
		userID, asset, amount, txHash)

	return nil
}
