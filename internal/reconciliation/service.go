package reconciliation

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/coinservices"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
)

type Service struct {
	db         *sql.DB
	btcClient  *coinservices.BtcClient
	ethClient  *coinservices.EthClient
	mfdService coinservices.MfdService
	walletSvc  *wallet.Service
}

func NewService(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, walletSvc *wallet.Service) *Service {
	return &Service{
		db:         db,
		btcClient:  btcClient,
		ethClient:  ethClient,
		mfdService: mfdService,
		walletSvc:  walletSvc,
	}
}

type ReconciliationRun struct {
	ID           int64
	Status       string
	StartedAt    time.Time
	CompletedAt  *time.Time
	DurationMs   *int64
	TotalChecks  int
	PassedChecks int
	FailedChecks int
	ErrorMessage *string
}

type ReconciliationIssue struct {
	ID            int64
	RunID         int64
	Severity      string
	Category      string
	AccountID     *int64
	ExpectedValue *string
	ActualValue   *string
	Difference    *string
	Description   string
	DetectedAt    time.Time
}

func (s *Service) RunReconciliation(ctx context.Context) (*ReconciliationRun, error) {
	startTime := time.Now()

	var runID int64
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO reconciliation_runs (status, started_at, total_checks, passed_checks, failed_checks)
		 VALUES ('running', $1, 0, 0, 0)
		 RETURNING id`,
		startTime).Scan(&runID)
	if err != nil {
		return nil, fmt.Errorf("create reconciliation run: %w", err)
	}

	log.Printf("Starting reconciliation run #%d", runID)

	totalChecks := 0
	passedChecks := 0
	failedChecks := 0

	log.Println("  Checking double-entry balance...")
	passed, err := s.checkDoubleEntryBalance(ctx, runID)
	totalChecks++
	if err != nil {
		log.Printf("    Error: %v", err)
	} else if passed {
		passedChecks++
		log.Println("    ✓ Passed")
	} else {
		failedChecks++
		log.Println("    ✗ Failed")
	}

	log.Println("  Checking account balance integrity...")
	passed, err = s.checkAccountBalances(ctx, runID)
	totalChecks++
	if err != nil {
		log.Printf("    Error: %v", err)
	} else if passed {
		passedChecks++
		log.Println("    ✓ Passed")
	} else {
		failedChecks++
		log.Println("    ✗ Failed")
	}

	log.Println("  Checking blockchain synchronization...")
	passed, err = s.checkBlockchainSync(ctx, runID)
	totalChecks++
	if err != nil {
		log.Printf("    Error: %v", err)
	} else if passed {
		passedChecks++
		log.Println("    ✓ Passed")
	} else {
		failedChecks++
		log.Println("    ✗ Failed")
	}

	log.Println("  Checking user vs system balance totals...")
	passed, err = s.checkUserSystemBalance(ctx, runID)
	totalChecks++
	if err != nil {
		log.Printf("    Error: %v", err)
	} else if passed {
		passedChecks++
		log.Println("    ✓ Passed")
	} else {
		failedChecks++
		log.Println("    ✗ Failed")
	}

	log.Println("  Checking for negative balances...")
	passed, err = s.checkNegativeBalances(ctx, runID)
	totalChecks++
	if err != nil {
		log.Printf("    Error: %v", err)
	} else if passed {
		passedChecks++
		log.Println("    ✓ Passed")
	} else {
		failedChecks++
		log.Println("    ✗ Failed")
	}

	completedAt := time.Now()
	durationMs := completedAt.Sub(startTime).Milliseconds()

	_, err = s.db.ExecContext(ctx,
		`UPDATE reconciliation_runs 
		 SET status = 'completed', completed_at = $1, duration_ms = $2, 
		     total_checks = $3, passed_checks = $4, failed_checks = $5
		 WHERE id = $6`,
		completedAt, durationMs, totalChecks, passedChecks, failedChecks, runID)
	if err != nil {
		return nil, fmt.Errorf("update reconciliation run: %w", err)
	}

	log.Printf("Reconciliation run #%d completed: %d/%d checks passed in %dms",
		runID, passedChecks, totalChecks, durationMs)

	return s.GetRun(ctx, runID)
}

func (s *Service) checkDoubleEntryBalance(ctx context.Context, runID int64) (bool, error) {
	query := `
		SELECT t.id, SUM(e.change::numeric) as total
		FROM ledger_transactions t
		JOIN ledger_entries e ON e.txn_id = t.id
		GROUP BY t.id
		HAVING SUM(e.change::numeric) != 0
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	allPassed := true
	for rows.Next() {
		var txnID int64
		var total string
		if err := rows.Scan(&txnID, &total); err != nil {
			return false, err
		}

		allPassed = false
		s.recordIssue(ctx, runID, ReconciliationIssue{
			Severity:      "critical",
			Category:      "double_entry_violation",
			ExpectedValue: strPtr("0"),
			ActualValue:   &total,
			Description:   fmt.Sprintf("Transaction %d does not balance (sum: %s)", txnID, total),
		})
	}

	return allPassed, rows.Err()
}

func (s *Service) checkAccountBalances(ctx context.Context, runID int64) (bool, error) {
	query := `
		SELECT 
			a.id,
			a.balance::text as stored_balance,
			COALESCE(SUM(e.change), 0)::text as calculated_balance
		FROM ledger_accounts a
		LEFT JOIN ledger_entries e ON e.account_id = a.id
		GROUP BY a.id, a.balance
		HAVING a.balance != COALESCE(SUM(e.change), 0)
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	allPassed := true
	for rows.Next() {
		var accountID int64
		var stored, calculated string
		if err := rows.Scan(&accountID, &stored, &calculated); err != nil {
			return false, err
		}

		allPassed = false

		storedBig := new(big.Int)
		storedBig.SetString(stored, 10)
		calcBig := new(big.Int)
		calcBig.SetString(calculated, 10)
		diff := new(big.Int).Sub(storedBig, calcBig)

		s.recordIssue(ctx, runID, ReconciliationIssue{
			Severity:      "critical",
			Category:      "balance_mismatch",
			AccountID:     &accountID,
			ExpectedValue: &calculated,
			ActualValue:   &stored,
			Difference:    strPtr(diff.String()),
			Description:   fmt.Sprintf("Account %d balance mismatch: stored=%s, calculated=%s, diff=%s", accountID, stored, calculated, diff.String()),
		})
	}

	return allPassed, rows.Err()
}

func (s *Service) checkBlockchainSync(ctx context.Context, runID int64) (bool, error) {
	allPassed := true

	for _, asset := range []string{"SAT", "WEI", "MFD"} {
		dbBalance, err := s.walletSvc.GetSystemWalletBalanceDB(ctx, asset, "hot")
		if err != nil {
			return false, err
		}
		chainBalance, err := s.walletSvc.GetSystemWalletBalanceLive(ctx, asset, "hot")
		if err != nil {
			log.Printf("Warning: Could not get %s blockchain balance: %v", asset, err)
		} else {
			if chainBalance.Cmp(dbBalance) != 0 {
				allPassed = false
				diff := new(big.Int).Sub(chainBalance, dbBalance)
				s.recordIssue(ctx, runID, ReconciliationIssue{
					Severity:      "warning",
					Category:      "blockchain_mismatch",
					ExpectedValue: strPtr(chainBalance.String()),
					ActualValue:   strPtr(dbBalance.String()),
					Difference:    strPtr(diff.String()),
					Description:   fmt.Sprintf("%s hot wallet blockchain mismatch: chain=%s, ledger=%s, diff=%s", asset, chainBalance.String(), dbBalance.String(), diff.String()),
				})
			}
		}
	}
	return allPassed, nil
}

func (s *Service) checkUserSystemBalance(ctx context.Context, runID int64) (bool, error) {
	allPassed := true

	for _, asset := range []string{"SAT", "WEI", "MFD"} {
		var userTotal string
		err := s.db.QueryRowContext(ctx,
			`SELECT COALESCE(SUM(balance), 0)::text
			 FROM ledger_accounts
			 WHERE asset = $1 AND type = 'user'`,
			asset).Scan(&userTotal)
		if err != nil {
			return false, err
		}

		var hotWalletBalance string
		err = s.db.QueryRowContext(ctx,
			`SELECT balance::text
			 FROM ledger_accounts
			 WHERE asset = $1 AND type = 'hot_wallet' AND user_id IS NULL`,
			asset).Scan(&hotWalletBalance)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return false, err
		}

		userTotalBig := new(big.Int)
		userTotalBig.SetString(userTotal, 10)
		hotWalletBig := new(big.Int)
		hotWalletBig.SetString(hotWalletBalance, 10)

		diff := new(big.Int).Sub(hotWalletBig, userTotalBig)
		if diff.Sign() < 0 {
			allPassed = false
			s.recordIssue(ctx, runID, ReconciliationIssue{
				Severity:    "warning",
				Category:    "balance_mismatch",
				Description: fmt.Sprintf("%s: Hot wallet balance (%s) is less than sum of user balances (%s). Difference: %s", asset, hotWalletBalance, userTotal, diff.String()),
			})
		}
	}

	return allPassed, nil
}

func (s *Service) checkNegativeBalances(ctx context.Context, runID int64) (bool, error) {
	query := `
		SELECT id, user_id, asset, type, balance::text
		FROM ledger_accounts
		WHERE balance < 0 AND type = 'user'
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	allPassed := true
	for rows.Next() {
		var accountID int64
		var userID sql.NullInt64
		var asset, accType, balance string
		if err := rows.Scan(&accountID, &userID, &asset, &accType, &balance); err != nil {
			return false, err
		}

		allPassed = false
		s.recordIssue(ctx, runID, ReconciliationIssue{
			Severity:    "critical",
			Category:    "balance_mismatch",
			AccountID:   &accountID,
			ActualValue: &balance,
			Description: fmt.Sprintf("Account %d (user=%d, asset=%s) has negative balance: %s", accountID, userID.Int64, asset, balance),
		})
	}

	return allPassed, rows.Err()
}

func (s *Service) recordIssue(ctx context.Context, runID int64, issue ReconciliationIssue) {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO reconciliation_issues 
		 (run_id, severity, category, account_id, expected_value, actual_value, difference, description)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		runID, issue.Severity, issue.Category, issue.AccountID,
		issue.ExpectedValue, issue.ActualValue, issue.Difference, issue.Description)
	if err != nil {
		log.Printf("Failed to record reconciliation issue: %v", err)
	}
}

func (s *Service) GetRun(ctx context.Context, runID int64) (*ReconciliationRun, error) {
	run := &ReconciliationRun{}
	var completedAt sql.NullTime
	var durationMs sql.NullInt64
	var errorMessage sql.NullString

	err := s.db.QueryRowContext(ctx,
		`SELECT id, status, started_at, completed_at, duration_ms, total_checks, passed_checks, failed_checks, error_message
		 FROM reconciliation_runs
		 WHERE id = $1`,
		runID).Scan(&run.ID, &run.Status, &run.StartedAt, &completedAt, &durationMs,
		&run.TotalChecks, &run.PassedChecks, &run.FailedChecks, &errorMessage)
	if err != nil {
		return nil, err
	}

	if completedAt.Valid {
		run.CompletedAt = &completedAt.Time
	}
	if durationMs.Valid {
		run.DurationMs = &durationMs.Int64
	}
	if errorMessage.Valid {
		run.ErrorMessage = &errorMessage.String
	}

	return run, nil
}

func (s *Service) GetLatestRuns(ctx context.Context, limit int) ([]*ReconciliationRun, error) {
	query := `
		SELECT id, status, started_at, completed_at, duration_ms, total_checks, passed_checks, failed_checks, error_message
		FROM reconciliation_runs
		ORDER BY started_at DESC
		LIMIT $1
	`

	rows, err := s.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []*ReconciliationRun
	for rows.Next() {
		run := &ReconciliationRun{}
		var completedAt sql.NullTime
		var durationMs sql.NullInt64
		var errorMessage sql.NullString

		if err := rows.Scan(&run.ID, &run.Status, &run.StartedAt, &completedAt, &durationMs,
			&run.TotalChecks, &run.PassedChecks, &run.FailedChecks, &errorMessage); err != nil {
			return nil, err
		}

		if completedAt.Valid {
			run.CompletedAt = &completedAt.Time
		}
		if durationMs.Valid {
			run.DurationMs = &durationMs.Int64
		}
		if errorMessage.Valid {
			run.ErrorMessage = &errorMessage.String
		}

		runs = append(runs, run)
	}

	return runs, rows.Err()
}

func (s *Service) GetIssues(ctx context.Context, runID int64) ([]*ReconciliationIssue, error) {
	query := `
		SELECT id, run_id, severity, category, account_id, expected_value, actual_value, difference, description, detected_at
		FROM reconciliation_issues
		WHERE run_id = $1
		ORDER BY severity DESC, detected_at DESC
	`

	rows, err := s.db.QueryContext(ctx, query, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var issues []*ReconciliationIssue
	for rows.Next() {
		issue := &ReconciliationIssue{}
		var accountID sql.NullInt64
		var expectedValue, actualValue, difference sql.NullString

		if err := rows.Scan(&issue.ID, &issue.RunID, &issue.Severity, &issue.Category,
			&accountID, &expectedValue, &actualValue, &difference, &issue.Description, &issue.DetectedAt); err != nil {
			return nil, err
		}

		if accountID.Valid {
			issue.AccountID = &accountID.Int64
		}
		if expectedValue.Valid {
			issue.ExpectedValue = &expectedValue.String
		}
		if actualValue.Valid {
			issue.ActualValue = &actualValue.String
		}
		if difference.Valid {
			issue.Difference = &difference.String
		}

		issues = append(issues, issue)
	}

	return issues, rows.Err()
}

func (s *Service) StartAutoReconciliation(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Auto-reconciliation started (interval: %v)", interval)

	if _, err := s.RunReconciliation(ctx); err != nil {
		log.Printf("Initial reconciliation failed: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("Auto-reconciliation stopped")
			return
		case <-ticker.C:
			if _, err := s.RunReconciliation(ctx); err != nil {
				log.Printf("Auto-reconciliation failed: %v", err)
			}
		}
	}
}

func strPtr(s string) *string {
	return &s
}
