package hooks

import (
	"context"

	"github.com/google/uuid"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
	"github.com/mehmetfdogan/mfdexchange/internal/ledger"
	"github.com/mehmetfdogan/mfdexchange/user"
)

func OnStart(ctx context.Context, walletService *wallet.Service, userService user.Service, repo *ledger.Repo) error {
	assets := []string{"SAT", "WEI", "MFD"}
	err := walletService.PrepareSystemWallets(ctx)
	if err != nil {
		return err
	}
	blockchainUser, err := userService.CreateUser(ctx, "blockchain@mfdexchange.com", user.USER, assets)
	if err != nil {
		return err
	}

	systemUser, err := userService.CreateUser(ctx, "system@mfdexchange.com", user.USER, assets)
	if err != nil {
		return err
	}

	repo.SetSystemUserId(systemUser.ID)

	for _, asset := range assets {
		for _, walletType := range []string{"hot", "cold"} {
			bcAcc, err := repo.EnsureAccount(ctx, &blockchainUser.ID, asset, ledger.AccountTypeBlockchain)
			if err != nil {
				return err
			}
			balance, err := walletService.GetSystemWalletBalanceLive(ctx, asset, walletType)
			if err != nil {
				return err
			}
			accType := ledger.AccountTypeColdStorage
			if walletType == "hot" {
				accType = ledger.AccountTypeHotWallet
			}
			acc, err := repo.EnsureAccount(ctx, &systemUser.ID, asset, accType)
			if err != nil {
				return err
			}
			_, err = repo.InternalTransferUnsafe(ctx, uuid.NewString(), bcAcc.ID, acc.ID, balance)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
