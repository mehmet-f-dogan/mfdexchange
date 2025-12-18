package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"

	"github.com/mehmetfdogan/mfdexchange/util"
)

type Engine struct {
	db *sql.DB
}

func NewEngine(db *sql.DB) *Engine { return &Engine{db: db} }

type Entry struct {
	AccountID int64
	Amount    *big.Int
	Meta      map[string]interface{}
}

type TxnInput struct {
	Type           string
	IdempotencyKey string
	Entries        []Entry
}

type TxnResult struct {
	TxnID         int64
	AlreadyExists bool
}

func (e *Engine) Transact(ctx context.Context, in *TxnInput) (*TxnResult, error) {
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	var existingID int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM ledger_transactions WHERE idempotency_key = $1", in.IdempotencyKey).Scan(&existingID)
	if err == nil {
		_ = tx.Rollback()
		return &TxnResult{AlreadyExists: true, TxnID: existingID}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		_ = tx.Rollback()
		return nil, err
	}

	var txnID int64
	err = tx.QueryRowContext(ctx, "INSERT INTO ledger_transactions (idempotency_key, type) VALUES ($1, $2) RETURNING id", in.IdempotencyKey, in.Type).Scan(&txnID)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	for _, ent := range in.Entries {
		_, err = tx.ExecContext(ctx, "INSERT INTO ledger_entries (txn_id, account_id, change, meta) VALUES ($1, $2, $3, $4)",
			txnID, ent.AccountID, ent.Amount.String(), util.ToJSON(ent.Meta))
		if err != nil {
			_ = tx.Rollback()
			return nil, fmt.Errorf("insert entry: %w", err)
		}
		_, err = tx.ExecContext(ctx, "UPDATE ledger_accounts SET balance = balance + $1 WHERE id = $2", ent.Amount.String(), ent.AccountID)
		if err != nil {
			_ = tx.Rollback()
			return nil, fmt.Errorf("update balance: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &TxnResult{TxnID: txnID}, nil
}
