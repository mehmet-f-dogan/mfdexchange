package ledger

import (
	"context"
	"database/sql"
	"math/big"
	"time"

	"github.com/mehmetfdogan/mfdexchange/util"
)

type Transaction struct {
	ID             int64         `json:"id"`
	IdempotencyKey string        `json:"idempotency_key"`
	Type           string        `json:"type"`
	CreatedAt      time.Time     `json:"created_at"`
	Entries        []EntryDetail `json:"entries"`
}

type EntryDetail struct {
	ID        int64                  `json:"id"`
	AccountID int64                  `json:"account_id"`
	Change    string                 `json:"change"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

type AccountBalance struct {
	Asset   string `json:"asset"`
	Balance string `json:"balance"`
}

func (r *Repo) GetUserTransactionHistory(ctx context.Context, userID int64, limit, offset int) ([]Transaction, error) {
	if limit <= 0 {
		limit = 50
	}

	query := `
		SELECT DISTINCT t.id, t.idempotency_key, t.type, t.created_at
		FROM ledger_transactions t
		JOIN ledger_entries e ON e.txn_id = t.id
		JOIN ledger_accounts a ON a.id = e.account_id
		WHERE a.user_id = $1
		ORDER BY t.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txns []Transaction
	for rows.Next() {
		var txn Transaction
		if err := rows.Scan(&txn.ID, &txn.IdempotencyKey, &txn.Type, &txn.CreatedAt); err != nil {
			return nil, err
		}

		entries, err := r.getTransactionEntries(ctx, txn.ID)
		if err != nil {
			return nil, err
		}
		txn.Entries = entries

		txns = append(txns, txn)
	}

	return txns, rows.Err()
}

func (r *Repo) GetTransactionByID(ctx context.Context, txnID int64) (*Transaction, error) {
	txn := &Transaction{}
	err := r.db.QueryRowContext(ctx,
		"SELECT id, idempotency_key, type, created_at FROM ledger_transactions WHERE id = $1",
		txnID).Scan(&txn.ID, &txn.IdempotencyKey, &txn.Type, &txn.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	entries, err := r.getTransactionEntries(ctx, txnID)
	if err != nil {
		return nil, err
	}
	txn.Entries = entries

	return txn, nil
}

func (r *Repo) getTransactionEntries(ctx context.Context, txnID int64) ([]EntryDetail, error) {
	query := `
		SELECT id, account_id, change, meta, created_at
		FROM ledger_entries
		WHERE txn_id = $1
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query, txnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []EntryDetail
	for rows.Next() {
		var e EntryDetail
		var metaJSON sql.NullString
		if err := rows.Scan(&e.ID, &e.AccountID, &e.Change, &metaJSON, &e.CreatedAt); err != nil {
			return nil, err
		}

		if metaJSON.Valid {
			e.Meta = util.FromJSON(metaJSON.String)
		}

		entries = append(entries, e)
	}

	return entries, rows.Err()
}

func (r *Repo) GetAccountHistory(ctx context.Context, accountID int64, limit, offset int) ([]EntryDetail, error) {
	if limit <= 0 {
		limit = 50
	}

	query := `
		SELECT id, account_id, change, meta, created_at
		FROM ledger_entries
		WHERE account_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []EntryDetail
	for rows.Next() {
		var e EntryDetail
		var metaJSON sql.NullString
		if err := rows.Scan(&e.ID, &e.AccountID, &e.Change, &metaJSON, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, rows.Err()
}

func (r *Repo) GetAllUserBalances(ctx context.Context, userID int64) ([]AccountBalance, error) {
	query := `
		SELECT asset, balance
		FROM ledger_accounts
		WHERE user_id = $1 AND type = $2
		ORDER BY asset
	`

	rows, err := r.db.QueryContext(ctx, query, userID, AccountTypeUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var balances []AccountBalance
	for rows.Next() {
		var ab AccountBalance
		if err := rows.Scan(&ab.Asset, &ab.Balance); err != nil {
			return nil, err
		}
		balances = append(balances, ab)
	}

	return balances, rows.Err()
}

func (r *Repo) VerifyAccountBalance(ctx context.Context, accountID int64) (bool, error) {
	storedBalance, err := r.GetBalance(ctx, accountID)
	if err != nil {
		return false, err
	}

	query := `
		SELECT COALESCE(SUM(change::numeric), 0)::text
		FROM ledger_entries
		WHERE account_id = $1
	`

	var sumStr string
	err = r.db.QueryRowContext(ctx, query, accountID).Scan(&sumStr)
	if err != nil {
		return false, err
	}

	calculatedBalance := new(big.Int)
	calculatedBalance.SetString(sumStr, 10)

	return storedBalance.Cmp(calculatedBalance) == 0, nil
}
