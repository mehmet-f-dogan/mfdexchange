package hooks

import (
	"context"
	"math/big"

	"github.com/google/uuid"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
	"github.com/mehmetfdogan/mfdexchange/internal/ledger"
	"github.com/mehmetfdogan/mfdexchange/user"
)

func OnUserRegister(ctx context.Context, userService user.Service, walletService *wallet.Service, repo *ledger.Repo, user *user.User) error {
	assets := []string{"SAT", "WEI", "MFD"}
	for _, asset := range assets {
		userLedgerAcc, err := repo.GetUserAccount(ctx, user.ID, asset)
		if err != nil {
			return err
		}

		systemLedgerAcc, err := repo.GetSystemAccount(ctx, asset, ledger.AccountTypeHotWallet)
		if err != nil {
			return err
		}

		_, _, err = walletService.GenerateDepositAddress(ctx, user.ID, asset)
		if err != nil {
			return err
		}

		_, err = repo.InternalTransferUnsafe(ctx, uuid.NewString(), systemLedgerAcc.ID, userLedgerAcc.ID, big.NewInt(1_000_000))
		if err != nil {
			return err
		}
	}

	return nil
}
