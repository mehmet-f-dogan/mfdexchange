package wallet

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"

	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/coinservices"

	"github.com/mehmetfdogan/mfdexchange/internal/config"
)

type Service struct {
	db         *sql.DB
	configSvc  config.Service
	btcClient  *coinservices.BtcClient
	ethClient  *coinservices.EthClient
	mfdService coinservices.MfdService
}

func (s *Service) GetSystemWalletBalanceDB(ctx context.Context, asset string, walletType string) (*big.Int, error) {
	var balance string
	if err := s.db.QueryRow(
		`SELECT balance
		 FROM system_wallets
		 WHERE asset = $1 AND wallet_type = $2`,
		asset, walletType,
	).Scan(&balance); err != nil {
		return nil, err
	}
	n, ok := new(big.Int).SetString(balance, 10)
	if !ok {
		return nil, fmt.Errorf("invalid integer: %s", balance)
	}
	return n, nil
}

func (s *Service) GetSystemWalletBalanceLive(ctx context.Context, asset string, walletType string) (*big.Int, error) {
	switch asset {
	case "SAT":
		return s.btcClient.GetWalletBalance(walletType)
	case "WEI":
		return s.ethClient.GetWalletBalance(ctx, walletType)
	case "MFD":
		return s.mfdService.GetWalletBalance(ctx, walletType)
	default:
		return nil, fmt.Errorf("unsupported asset: %s", asset)
	}
}

func (s *Service) UpdateWalletBalances(ctx context.Context) error {
	for _, asset := range []string{"SAT", "WEI", "MFD"} {
		for _, walletType := range []string{"hot", "cold"} {
			balance, err := s.GetSystemWalletBalanceLive(ctx, asset, walletType)
			if err != nil {
				return err
			}
			_, err = s.db.ExecContext(ctx,
				`UPDATE system_wallets SET balance = $1, last_synced_at = now() WHERE asset = $2 AND wallet_type = $3`,
				balance.String(), asset, walletType)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) GetSystemWalletAddress(ctx context.Context, asset string, walletType string) (string, error) {
	switch asset {
	case "SAT":
		hotAddress, coldAddress := s.btcClient.GetWalletAddresses()
		switch walletType {
		case "hot":
			return hotAddress, nil
		case "cold":
			return coldAddress, nil
		}
		return "", fmt.Errorf("invalid wallet type")
	case "WEI":
		hotAddress, coldAddress := s.ethClient.GetWalletAddresses()
		switch walletType {
		case "hot":
			return hotAddress, nil
		case "cold":
			return coldAddress, nil
		}
		return "", fmt.Errorf("invalid wallet type")
	case "MFD":
		hotAddress, coldAddress := s.mfdService.GetWalletAddresses()
		switch walletType {
		case "hot":
			return hotAddress, nil
		case "cold":
			return coldAddress, nil
		}
		return "", fmt.Errorf("invalid wallet type")
	default:
		return "", fmt.Errorf("unsupported asset: %s", asset)
	}
}

func NewService(db *sql.DB, btcClient *coinservices.BtcClient, ethClient *coinservices.EthClient, mfdService coinservices.MfdService, configSvc config.Service) *Service {
	return &Service{
		db:         db,
		btcClient:  btcClient,
		ethClient:  ethClient,
		configSvc:  configSvc,
		mfdService: mfdService,
	}
}
func (s *Service) PrepareSystemWallets(ctx context.Context) error {
	_, _, err := s.btcClient.InitWallets()
	if err != nil {
		return err
	}
	err = s.ethClient.InitWallets()
	if err != nil {
		return err
	}

	err = s.mfdService.InitWallets(ctx)
	if err != nil {
		return err
	}

	btcHotAddr, btcColdAddr := s.btcClient.GetWalletAddresses()
	btcHotBalance, _ := s.btcClient.GetWalletBalance("hot")
	btcColdBalance, _ := s.btcClient.GetWalletBalance("cold")

	ethHotAddr, ethColdAddr := s.ethClient.GetWalletAddresses()
	ethHotBalance, _ := s.ethClient.GetWalletBalance(ctx, "hot")
	ethColdBalance, _ := s.ethClient.GetWalletBalance(ctx, "cold")

	mfdHotAddr, mfdColdAddr := s.mfdService.GetWalletAddresses()
	mfdHotBalance, _ := s.mfdService.GetWalletBalance(ctx, "hot")
	mfdColdBalance, _ := s.mfdService.GetWalletBalance(ctx, "cold")

	{
		s.db.ExecContext(ctx, `INSERT INTO system_wallets (asset, wallet_type, address, balance) VALUES ($1, $2, $3, $4)`,
			"SAT", "hot", btcHotAddr, btcHotBalance.String())
		s.db.ExecContext(ctx, `INSERT INTO system_wallets (asset, wallet_type, address, balance) VALUES ($1, $2, $3, $4)`,
			"SAT", "cold", btcColdAddr, btcColdBalance.String())
		s.db.ExecContext(ctx, `INSERT INTO system_wallets (asset, wallet_type, address, balance) VALUES ($1, $2, $3, $4)`,
			"WEI", "hot", ethHotAddr, ethHotBalance.String())
		s.db.ExecContext(ctx, `INSERT INTO system_wallets (asset, wallet_type, address, balance) VALUES ($1, $2, $3, $4)`,
			"WEI", "cold", ethColdAddr, ethColdBalance.String())
		s.db.ExecContext(ctx, `INSERT INTO system_wallets (asset, wallet_type, address, balance) VALUES ($1, $2, $3, $4)`,
			"MFD", "hot", mfdHotAddr, mfdHotBalance.String())
		s.db.ExecContext(ctx, `INSERT INTO system_wallets (asset, wallet_type, address, balance) VALUES ($1, $2, $3, $4)`,
			"MFD", "cold", mfdColdAddr, mfdColdBalance.String())
	}
	return nil
}

func (s *Service) GenerateDepositAddress(ctx context.Context, userID int64, asset string) (string, *string, error) {
	addr, pk, err := s.GetDepositAddress(ctx, userID, asset)
	if err != nil && err != sql.ErrNoRows {
		return "", nil, err
	}
	if addr != "" {
		return addr, pk, nil
	}

	address := ""
	var privateKey (*string)

	switch asset {
	case "SAT":
		address, err = s.btcClient.GenerateDepositAddress(userID)
		if err != nil {
			return "", nil, fmt.Errorf("generate btc address: %w", err)
		}
	case "WEI":
		ad, pk := s.ethClient.GenerateDepositAddress()
		privateKey = &pk
		address = ad

	case "MFD":
		account, err := s.mfdService.CreateAccount(ctx)
		if err != nil {
			return "", nil, fmt.Errorf("generate mfd address: %w", err)
		}
		address = account.Address
		privateKey = &account.PrivateKey

	default:
		return "", nil, fmt.Errorf("unsupported asset: %s", asset)
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO deposit_addresses (user_id, asset, address, pk) 
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, asset) DO NOTHING`,
		userID, asset, address, privateKey)
	if err != nil {
		return "", nil, fmt.Errorf("store address: %w", err)
	}

	return address, privateKey, nil
}

func (s *Service) GetDepositAddress(ctx context.Context, userID int64, asset string) (string, *string, error) {
	var address string
	var pk sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT address, pk FROM deposit_addresses WHERE user_id = $1 AND asset = $2`,
		userID, asset).Scan(&address, &pk)
	if err != nil {
		return "", nil, err
	}
	if pk.Valid {
		return address, &pk.String, nil
	}
	return address, nil, nil
}

func (s *Service) GetUserByAddress(ctx context.Context, address, asset string) (int64, error) {
	var userID int64
	err := s.db.QueryRowContext(ctx,
		`SELECT user_id FROM deposit_addresses WHERE address = $1 AND asset = $2`,
		address, asset).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}
