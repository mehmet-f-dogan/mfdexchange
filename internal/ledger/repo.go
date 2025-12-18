package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"sync"
)

type Repo struct {
	db           *sql.DB
	engine       *Engine
	systemUserId int64
	once         sync.Once
}

type Account struct {
	ID      int64
	UserID  sql.NullInt64
	Asset   string
	Type    string
	Balance *big.Int
}

func (r *Repo) SetSystemUserId(systemId int64) {
	r.once.Do(func() {
		r.systemUserId = systemId
	})
}

func (r *Repo) GetSystemAccount(ctx context.Context, asset, accountType string) (*Account, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, asset, type, balance 
		 FROM ledger_accounts 
		 WHERE user_id=$1 AND asset=$2 AND type=$3`,
		r.systemUserId, asset, accountType)

	acc := &Account{}
	var balanceStr string
	if err := row.Scan(&acc.ID, &acc.UserID, &acc.Asset, &acc.Type, &balanceStr); err != nil {
		return nil, err
	}
	acc.Balance = big.NewInt(0)
	acc.Balance, _ = acc.Balance.SetString(balanceStr, 10)
	return acc, nil
}

func (r *Repo) Transact(ctx context.Context, input *TxnInput) (*TxnResult, error) {
	if input == nil {
		return nil, errors.New("txn input cannot be nil")
	}

	if len(input.Entries) == 0 {
		return nil, errors.New("txn must have at least one entry")
	}

	for _, e := range input.Entries {
		if e.Amount == nil {
			return nil, errors.New("entry amount cannot be nil")
		}
	}

	if input.IdempotencyKey == "" {
		return nil, errors.New("idempotency key is required")
	}

	for _, e := range input.Entries {
		acc, err := r.GetAccountByID(ctx, e.AccountID)
		if err != nil {
			return nil, fmt.Errorf("account %d: %w", e.AccountID, err)
		}
		if acc == nil {
			return nil, fmt.Errorf("account %d does not exist", e.AccountID)
		}
	}

	return r.engine.Transact(ctx, input)
}

func NewRepo(db *sql.DB) *Repo {
	return &Repo{
		db:     db,
		engine: NewEngine(db),
	}
}

func (r *Repo) CreateUserAccounts(ctx context.Context, userID int64, assets []string) error {
	for _, a := range assets {
		_, err := r.EnsureAccount(ctx, &userID, a, "user")
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) InternalTransferUnsafe(ctx context.Context, idempotencyKey string, fromAccountID, toAccountID int64, amount *big.Int) (*TxnResult, error) {
	if amount.Sign() <= 0 {
		return nil, errors.New("amount must be positive")
	}
	neg := new(big.Int).Neg(amount)
	input := &TxnInput{
		Type:           "internal_transfer",
		IdempotencyKey: idempotencyKey,
		Entries: []Entry{
			{AccountID: fromAccountID, Amount: neg},
			{AccountID: toAccountID, Amount: amount},
		},
	}
	return r.engine.Transact(ctx, input)
}

func (r *Repo) DepositCredit(ctx context.Context, idempotencyKey string, userAccountID, systemAccountID int64, amount *big.Int, meta map[string]interface{}) (*TxnResult, error) {
	if amount.Sign() <= 0 {
		return nil, errors.New("amount must be positive")
	}
	neg := new(big.Int).Neg(amount)
	input := &TxnInput{
		Type:           "deposit",
		IdempotencyKey: idempotencyKey,
		Entries: []Entry{
			{AccountID: userAccountID, Amount: amount, Meta: meta},
			{AccountID: systemAccountID, Amount: neg, Meta: meta},
		},
	}
	return r.engine.Transact(ctx, input)
}

func (r *Repo) WithdrawalDebit(ctx context.Context, idempotencyKey string, userAccountID, systemAccountID, feeAccountID int64, amount, fee *big.Int, meta map[string]interface{}) (*TxnResult, error) {
	total := new(big.Int).Add(amount, fee)
	negTotal := new(big.Int).Neg(total)
	input := &TxnInput{
		Type:           "withdrawal",
		IdempotencyKey: idempotencyKey,
		Entries: []Entry{
			{AccountID: userAccountID, Amount: negTotal, Meta: meta},
			{AccountID: systemAccountID, Amount: amount, Meta: meta},
			{AccountID: feeAccountID, Amount: fee, Meta: meta},
		},
	}
	return r.engine.Transact(ctx, input)
}

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidAmount       = errors.New("amount must be positive")
	ErrInvalidAsset        = errors.New("invalid asset")
)

func (r *Repo) GetUserBalance(ctx context.Context, userID int64, asset string) (*big.Int, error) {
	acc, err := r.FindByUserAssetType(ctx, userID, asset, AccountTypeUser)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return big.NewInt(0), nil
	}
	return acc.Balance, nil
}

func (r *Repo) GetUserAccount(ctx context.Context, userID int64, asset string) (*Account, error) {
	return r.EnsureAccount(ctx, &userID, asset, AccountTypeUser)
}

func (r *Repo) CheckBalance(ctx context.Context, accountID int64, required *big.Int) error {
	balance, err := r.GetBalance(ctx, accountID)
	if err != nil {
		return err
	}
	if balance.Cmp(required) < 0 {
		return ErrInsufficientBalance
	}
	return nil
}

func (r *Repo) InternalTransfer(ctx context.Context, idempotencyKey string, fromAccountID, toAccountID int64, amount *big.Int) (*TxnResult, error) {
	if amount.Sign() <= 0 {
		return nil, ErrInvalidAmount
	}

	if err := r.CheckBalance(ctx, fromAccountID, amount); err != nil {
		return nil, err
	}

	return r.InternalTransferUnsafe(ctx, idempotencyKey, fromAccountID, toAccountID, amount)
}

func (r *Repo) FundUser(ctx context.Context, idempotencyKey string, userID int64, asset string, amount *big.Int) (*TxnResult, error) {
	if amount.Sign() <= 0 {
		return nil, ErrInvalidAmount
	}

	fromAccount, err := r.GetSystemAccount(ctx, asset, AccountTypeHotWallet)
	if err != nil {
		return nil, err
	}

	toAccount, err := r.GetUserAccount(ctx, userID, asset)
	if err != nil {
		return nil, err
	}

	return r.InternalTransferUnsafe(ctx, idempotencyKey, fromAccount.ID, toAccount.ID, amount)
}

func (r *Repo) Swap(
	ctx context.Context,
	idempotencyKey string,
	userID int64,
	fromAsset, toAsset string,
	fromAmount, toAmount, feeAmount *big.Int,
) (*TxnResult, error) {

	if fromAmount == nil || fromAmount.Sign() <= 0 {
		return nil, ErrInvalidAmount
	}

	fromAcc, err := r.GetUserAccount(ctx, userID, fromAsset)
	if err != nil {
		return nil, fmt.Errorf("get from account: %w", err)
	}
	toAcc, err := r.GetUserAccount(ctx, userID, toAsset)
	if err != nil {
		return nil, fmt.Errorf("get to account: %w", err)
	}

	fromHotWallet, err := r.GetSystemAccount(ctx, fromAsset, AccountTypeHotWallet)
	if err != nil {
		return nil, fmt.Errorf("get from hot wallet: %w", err)
	}
	toHotWallet, err := r.GetSystemAccount(ctx, toAsset, AccountTypeHotWallet)
	if err != nil {
		return nil, fmt.Errorf("get to hot wallet: %w", err)
	}

	if err := r.CheckBalance(ctx, fromAcc.ID, fromAmount); err != nil {
		return nil, err
	}

	meta := map[string]interface{}{
		"from_asset": fromAsset,
		"to_asset":   toAsset,
	}

	toTotal := new(big.Int).Add(toAmount, feeAmount)
	input := &TxnInput{
		Type:           TxnTypeSwap,
		IdempotencyKey: idempotencyKey,
		Entries: []Entry{
			{AccountID: fromAcc.ID, Amount: new(big.Int).Neg(fromAmount), Meta: meta},
			{AccountID: fromHotWallet.ID, Amount: fromAmount, Meta: meta},

			{AccountID: toHotWallet.ID, Amount: new(big.Int).Neg(toTotal), Meta: meta},
			{AccountID: toAcc.ID, Amount: toAmount, Meta: meta},
			{AccountID: toHotWallet.ID, Amount: feeAmount, Meta: meta},
		},
	}

	return r.engine.Transact(ctx, input)
}

func (r *Repo) RefundDeposit(ctx context.Context, idempotencyKey string, userAccountID, systemAccountID int64, amount *big.Int, meta map[string]interface{}) (*TxnResult, error) {
	if amount.Sign() <= 0 {
		return nil, ErrInvalidAmount
	}

	if err := r.CheckBalance(ctx, systemAccountID, amount); err != nil {
		return nil, fmt.Errorf("system account: %w", err)
	}

	neg := new(big.Int).Neg(amount)
	input := &TxnInput{
		Type:           TxnTypeRefund,
		IdempotencyKey: idempotencyKey,
		Entries: []Entry{
			{AccountID: userAccountID, Amount: neg, Meta: meta},
			{AccountID: systemAccountID, Amount: amount, Meta: meta},
		},
	}
	return r.engine.Transact(ctx, input)
}

func (r *Repo) CollectFee(ctx context.Context, idempotencyKey string, fromAccountID, feeAccountID int64, amount *big.Int, meta map[string]interface{}) (*TxnResult, error) {
	if amount.Sign() <= 0 {
		return nil, ErrInvalidAmount
	}

	if err := r.CheckBalance(ctx, fromAccountID, amount); err != nil {
		return nil, err
	}

	neg := new(big.Int).Neg(amount)
	input := &TxnInput{
		Type:           TxnTypeFeeCollection,
		IdempotencyKey: idempotencyKey,
		Entries: []Entry{
			{AccountID: fromAccountID, Amount: neg, Meta: meta},
			{AccountID: feeAccountID, Amount: amount, Meta: meta},
		},
	}
	return r.engine.Transact(ctx, input)
}

func (r *Repo) WithdrawalDebitWithValidation(ctx context.Context, idempotencyKey string, userAccountID, systemAccountID, feeAccountID int64, amount, fee *big.Int, meta map[string]interface{}) (*TxnResult, error) {
	total := new(big.Int).Add(amount, fee)

	if err := r.CheckBalance(ctx, userAccountID, total); err != nil {
		return nil, err
	}

	return r.WithdrawalDebit(ctx, idempotencyKey, userAccountID, systemAccountID, feeAccountID, amount, fee, meta)
}

func (r *Repo) EnsureAccount(ctx context.Context, userID *int64, asset, accType string) (*Account, error) {
	var uid interface{} = nil
	if userID != nil {
		uid = *userID
	}
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO ledger_accounts (user_id, asset, type, balance) 
		  VALUES ($1, $2, $3, 0)
		  ON CONFLICT (user_id, asset, type) DO NOTHING
		  RETURNING id`, uid, asset, accType).Scan(&id)
	if err == sql.ErrNoRows {
		row := r.db.QueryRowContext(ctx, "SELECT id, user_id, asset, type, balance FROM ledger_accounts WHERE user_id=$1 AND asset=$2 AND type=$3", uid, asset, accType)
		acc := &Account{Balance: big.NewInt(0)}
		var balanceStr string
		var userNull sql.NullInt64
		if err := row.Scan(&acc.ID, &userNull, &acc.Asset, &acc.Type, &balanceStr); err != nil {
			return nil, err
		}
		acc.UserID = userNull
		acc.Balance = new(big.Int)
		acc.Balance.SetString(balanceStr, 10)
		return acc, nil
	}
	if err != nil {
		return nil, err
	}
	row := r.db.QueryRowContext(ctx, "SELECT id, user_id, asset, type, balance FROM ledger_accounts WHERE id=$1", id)
	acc := &Account{Balance: big.NewInt(0)}
	var balanceStr string
	var userNull sql.NullInt64
	if err := row.Scan(&acc.ID, &userNull, &acc.Asset, &acc.Type, &balanceStr); err != nil {
		return nil, err
	}
	acc.UserID = userNull
	acc.Balance = new(big.Int)
	acc.Balance.SetString(balanceStr, 10)
	return acc, nil
}

func (r *Repo) GetAccountByID(ctx context.Context, id int64) (*Account, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, user_id, asset, type, balance FROM ledger_accounts WHERE id=$1", id)
	acc := &Account{Balance: big.NewInt(0)}
	var balanceStr string
	var userNull sql.NullInt64
	if err := row.Scan(&acc.ID, &userNull, &acc.Asset, &acc.Type, &balanceStr); err != nil {
		return nil, err
	}
	acc.UserID = userNull
	acc.Balance.SetString(balanceStr, 10)
	return acc, nil
}

func (r *Repo) GetBalance(ctx context.Context, id int64) (*big.Int, error) {
	row := r.db.QueryRowContext(ctx, "SELECT balance FROM ledger_accounts WHERE id=$1", id)
	var balanceStr string
	if err := row.Scan(&balanceStr); err != nil {
		return nil, err
	}
	b := new(big.Int)
	b.SetString(balanceStr, 10)
	return b, nil
}

func (r *Repo) FindByUserAssetType(ctx context.Context, userID int64, asset, accType string) (*Account, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, user_id, asset, type, balance FROM ledger_accounts WHERE user_id=$1 AND asset=$2 AND type=$3", userID, asset, accType)
	acc := &Account{Balance: big.NewInt(0)}
	var balanceStr string
	var userNull sql.NullInt64
	if err := row.Scan(&acc.ID, &userNull, &acc.Asset, &acc.Type, &balanceStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	acc.UserID = userNull
	acc.Balance.SetString(balanceStr, 10)
	return acc, nil
}
