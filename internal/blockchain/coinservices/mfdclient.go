package coinservices

import (
	"context"
	"fmt"
	"math/big"
	"strconv"

	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/mfd"
	"github.com/mehmetfdogan/mfdexchange/internal/config"
)

type MfdService interface {
	CreateAccount(ctx context.Context) (*Account, error)
	GenesisTransfer(ctx context.Context, address string, amount int64) error
	GetBalance(ctx context.Context, address string) (string, error)
	ValidateAddress(ctx context.Context, address string) (bool, error)
	SendDefaultTransaction(ctx context.Context, tx mfd.Transaction) (string, error)
	SendTransaction(ctx context.Context, tx mfd.Transaction, privateKey string) (string, error)
	Mint(ctx context.Context, to string, amount int64) error
	GetChain(ctx context.Context) ([]mfd.Block, error)
	GetConfirmations(ctx context.Context, txHash string) (int, error)
	GetNonce(ctx context.Context, address string) (int64, error)
	InitWallets(ctx context.Context) error
	GetWalletBalance(ctx context.Context, s string) (*big.Int, error)
	CreateBlock(ctx context.Context) error
	GetWalletAddresses() (string, string)
}

func (m *serviceImpl) GetWalletBalance(ctx context.Context, s string) (*big.Int, error) {
	address := m.hotAddress
	if s == "cold" {
		address = m.coldAddress
	}
	balStr, err := m.GetBalance(ctx, address)
	if err != nil {
		return nil, err
	}

	bal, _ := big.NewInt(0).SetString(balStr, 10)
	return bal, nil
}

func (m *serviceImpl) GetWalletAddresses() (string, string) {
	return m.hotAddress, m.coldAddress
}

type serviceImpl struct {
	configSvc   config.Service
	client      *mfd.MfdHttpClient
	baseURL     string
	hotAddress  string
	hotPk       string
	coldAddress string
	coldPk      string
}

func (s *serviceImpl) CreateBlock(ctx context.Context) error {
	burnerAcc, _ := s.CreateAccount(ctx)
	s.GenesisTransfer(ctx, burnerAcc.Address, 1)
	return s.client.CreateBlock(ctx)
}

func (s *serviceImpl) InitWallets(ctx context.Context) error {
	hotAcc, err := s.CreateAccount(ctx)
	if err != nil {
		return err
	}
	s.hotAddress = hotAcc.Address
	s.hotPk = hotAcc.PrivateKey

	coldAcc, err := s.CreateAccount(ctx)
	if err != nil {
		return err
	}
	s.coldAddress = coldAcc.Address
	s.coldPk = coldAcc.PrivateKey

	minerAcc, err := s.CreateAccount(ctx)
	if err != nil {
		return err
	}

	err = s.GenesisTransfer(ctx, minerAcc.Address, 10_000_000_000_000)
	if err != nil {
		return err
	}
	s.client.CreateBlock(ctx)

	nonce, err := s.GetNonce(ctx, minerAcc.Address)
	if err != nil {
		return err
	}

	_, err = s.SendTransaction(ctx, mfd.Transaction{
		From:      minerAcc.Address,
		To:        s.hotAddress,
		Amount:    1_000_000_000_000,
		Nonce:     nonce,
		Signature: "",
		Meta:      nil,
	}, minerAcc.PrivateKey)
	if err != nil {
		return err
	}

	s.client.CreateBlock(ctx)

	_, err = s.SendTransaction(ctx, mfd.Transaction{
		From:      minerAcc.Address,
		To:        s.coldAddress,
		Amount:    9_000_000_000_000,
		Nonce:     nonce + 1,
		Signature: "",
		Meta:      nil,
	}, minerAcc.PrivateKey)
	if err != nil {
		return err
	}

	s.client.CreateBlock(ctx)

	return nil
}

func (s *serviceImpl) GenesisTransfer(ctx context.Context, address string, amount int64) error {
	_, err := s.client.GenesisTransfer(ctx, address, amount)
	if err != nil {
		return err
	}
	return nil
}

func NewService(configSvc config.Service) (MfdService, error) {
	mfdChainUrl, ok := configSvc.GetOrDefault("MFD_URL", "")

	if !ok {
		return nil, fmt.Errorf("MFD chain URL not defined")
	}

	return &serviceImpl{
		configSvc: configSvc,
		baseURL:   mfdChainUrl,
		client:    mfd.NewMfdClient(mfdChainUrl),
	}, nil
}

func (s *serviceImpl) CreateAccount(ctx context.Context) (*Account, error) {
	wallet, err := s.client.CreateWallet(ctx)
	if err != nil {
		return nil, fmt.Errorf("wallet creation failed: %v", err)
	}

	return &Account{
		Address:    wallet.Address,
		PublicKey:  wallet.PublicKey,
		PrivateKey: wallet.PrivateKey,
	}, nil
}

func (s *serviceImpl) GetBalance(ctx context.Context, address string) (string, error) {
	balance, err := s.client.GetBalance(ctx, address)

	if err != nil {
		return "", fmt.Errorf("wallet balance check failed: %v", err)
	}

	return strconv.FormatInt(balance.Balance, 10), nil
}

func (s *serviceImpl) ValidateAddress(ctx context.Context, address string) (bool, error) {
	wallet, err := s.client.GetWallet(ctx, address)

	if err != nil || wallet == nil {
		return false, fmt.Errorf("address validation failed: %v", err)
	}

	return true, nil
}

func (s *serviceImpl) SendDefaultTransaction(ctx context.Context, tx mfd.Transaction) (string, error) {
	return s.SendTransaction(ctx, tx, s.hotPk)
}

func (s *serviceImpl) SendTransaction(ctx context.Context, tx mfd.Transaction, privateKey string) (string, error) {
	submitResponse, err := s.client.CreateAndSubmitTransaction(ctx, tx.From, tx.To, privateKey, tx.Amount, tx.Nonce, tx.Meta)
	if err != nil || submitResponse == nil {
		return "", fmt.Errorf("transaction submission failed: %v", err)
	}

	return submitResponse.Hash, nil
}

func (s *serviceImpl) GetNonce(ctx context.Context, address string) (int64, error) {
	resp, err := s.client.GetWallet(ctx, address)
	if err != nil {
		return 0, err
	}

	return resp.Nonce, nil
}

func (s *serviceImpl) Mint(ctx context.Context, to string, amount int64) error {
	_, err := s.client.Mint(ctx, to, amount)
	if err != nil {
		return fmt.Errorf("minting failed: %v", err)
	}
	return nil
}

func (s *serviceImpl) GetChain(ctx context.Context) ([]mfd.Block, error) {
	chainResponse, err := s.client.GetBlocks(ctx, -1)
	if err != nil {
		return nil, fmt.Errorf("couldnt get chain: %v", err)
	}
	return chainResponse.Blocks, err
}

func (s *serviceImpl) GetConfirmations(ctx context.Context, txHash string) (int, error) {
	tx, err := s.client.GetTransaction(ctx, txHash)
	if err != nil || tx == nil {
		return 0, fmt.Errorf("couldnt get transaction: %v", err)
	}
	if tx.Status == "confirmed" {
		return 1, nil
	}
	return 0, nil
}

type Account struct {
	Address    string `json:"address"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"`
}
