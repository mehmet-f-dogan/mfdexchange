package coinservices

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

const (
	WeiPerETH = int64(1_000_000_000_000_000_000)

	HotInitEth  = int64(1_0)
	ColdInitEth = int64(9_0)
)

type EthClient struct {
	rpc       *ethclient.Client
	rpcRaw    *rpc.Client
	chainID   *big.Int
	faucetPK  *ecdsa.PrivateKey
	faucetAdr common.Address

	hotPK    *ecdsa.PrivateKey
	coldPK   *ecdsa.PrivateKey
	hotAddr  common.Address
	coldAddr common.Address
}

func (c *EthClient) GenerateBlocks(ctx context.Context, n int) error {
	for i := 0; i < n; i++ {
		if err := c.rpcRaw.CallContext(ctx, nil, "evm_mine"); err != nil {
			return err
		}
	}
	return nil
}

func (c *EthClient) GetTransactionsByAddress(
	ctx context.Context,
	address string,
	from int64,
	to int64,
) ([]*types.Transaction, []int, error) {

	target := common.HexToAddress(address)

	latest, err := c.rpc.BlockNumber(ctx)
	if err != nil {
		return nil, nil, err
	}

	var results []*types.Transaction
	var confirmations []int

	for b := from; b <= to; b++ {
		block, err := c.rpc.BlockByNumber(ctx, big.NewInt(b))
		if err != nil {
			return nil, nil, err
		}

		for _, tx := range block.Transactions() {
			signer := types.LatestSignerForChainID(tx.ChainId())

			fromAddr, err := types.Sender(signer, tx)
			if err != nil {
				continue
			}

			toAddr := tx.To()

			if fromAddr == target || (toAddr != nil && *toAddr == target) {
				confs := latest - block.NumberU64() + 1

				results = append(results, tx)
				confirmations = append(confirmations, int(confs))
			}
		}
	}

	return results, confirmations, nil
}

func (c *EthClient) GetBlockNumber(ctx context.Context) (int64, error) {
	bn, err := c.rpc.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}
	return int64(bn), nil
}

func (c *EthClient) GetConfirmations(
	ctx context.Context,
	txHash string,
) (int, error) {

	hash := common.HexToHash(txHash)

	receipt, err := c.rpc.TransactionReceipt(ctx, hash)
	if err != nil {
		if err == ethereum.NotFound {
			return 0, nil
		}
		return 0, err
	}

	latestBlock, err := c.rpc.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}

	if receipt.BlockNumber == nil {
		return 0, nil
	}

	confirmations := latestBlock - receipt.BlockNumber.Uint64() + 1
	return int(confirmations), nil
}

func (c *EthClient) Transfer(ctx context.Context, from string, to string, amountWei *big.Int) (string, error) {
	pk := c.hotPK
	if from == c.coldAddr.Hex() {
		pk = c.coldPK
	}
	return c.send(ctx, pk, common.HexToAddress(to), amountWei)
}

func NewEthClient(rpcURL, faucetPKHex string) (*EthClient, error) {
	raw, err := rpc.Dial(rpcURL)
	if err != nil {
		return nil, err
	}

	rpcClient := ethclient.NewClient(raw)

	chainID, err := rpcClient.ChainID(context.Background())
	if err != nil {
		return nil, err
	}

	faucetPK, err := crypto.HexToECDSA(stripHex(faucetPKHex))
	if err != nil {
		return nil, err
	}

	return &EthClient{
		rpc:       rpcClient,
		rpcRaw:    raw,
		chainID:   chainID,
		faucetPK:  faucetPK,
		faucetAdr: crypto.PubkeyToAddress(faucetPK.PublicKey),
	}, nil
}

func (c *EthClient) Close() {
	c.rpc.Close()
}

func (c *EthClient) InitWallets() error {
	c.hotPK, _ = crypto.GenerateKey()
	c.coldPK, _ = crypto.GenerateKey()

	c.hotAddr = crypto.PubkeyToAddress(c.hotPK.PublicKey)
	c.coldAddr = crypto.PubkeyToAddress(c.coldPK.PublicKey)

	for range int(HotInitEth) {
		if err := c.sendFromFaucet(c.hotAddr, big.NewInt(WeiPerETH)); err != nil {
			return err
		}
	}

	for range int(ColdInitEth) {
		if err := c.sendFromFaucet(c.coldAddr, big.NewInt(WeiPerETH)); err != nil {
			return err
		}
	}

	return nil
}

func (c *EthClient) GenerateDepositAddress() (address, privateKey string) {
	pk, _ := crypto.GenerateKey()
	addr := crypto.PubkeyToAddress(pk.PublicKey)
	return addr.Hex(), fmt.Sprintf("0x%x", crypto.FromECDSA(pk))
}

func (c *EthClient) GetWalletBalance(ctx context.Context, wallet string) (*big.Int, error) {
	switch wallet {
	case "hot":
		return c.getBalance(ctx, c.hotAddr.Hex())
	case "cold":
		return c.getBalance(ctx, c.coldAddr.Hex())
	default:
		return nil, fmt.Errorf("unknown wallet type")
	}
}

func (c *EthClient) GetAddressBalance(ctx context.Context, address string) (*big.Int, error) {
	return c.getBalance(ctx, address)
}

func (c *EthClient) getBalance(ctx context.Context, address string) (*big.Int, error) {
	return c.rpc.BalanceAt(ctx, common.HexToAddress(address), nil)
}

func (c *EthClient) Withdraw(ctx context.Context, to string, amountWei *big.Int) (string, error) {
	return c.send(ctx, c.hotPK, common.HexToAddress(to), amountWei)
}

func (c *EthClient) MoveToCold(ctx context.Context, amountWei *big.Int) (string, error) {
	return c.send(ctx, c.hotPK, c.coldAddr, amountWei)
}

func (c *EthClient) MoveToHot(ctx context.Context, amountWei *big.Int) (string, error) {
	return c.send(ctx, c.coldPK, c.hotAddr, amountWei)
}

func (c *EthClient) GetWalletAddresses() (string, string) {
	return c.hotAddr.Hex(), c.coldAddr.Hex()
}

func (c *EthClient) sendFromFaucet(to common.Address, amount *big.Int) error {
	_, err := c.send(context.Background(), c.faucetPK, to, amount)
	return err
}

func (c *EthClient) send(
	ctx context.Context,
	fromPK *ecdsa.PrivateKey,
	to common.Address,
	amount *big.Int,
) (string, error) {

	from := crypto.PubkeyToAddress(fromPK.PublicKey)

	nonce, err := c.rpc.PendingNonceAt(ctx, from)
	if err != nil {
		return "", err
	}

	gasLimit := uint64(21000)

	tipCap, err := c.rpc.SuggestGasTipCap(ctx)
	if err == nil {
		feeCap, err := c.rpc.SuggestGasPrice(ctx)
		if err == nil {
			tx := types.NewTx(&types.DynamicFeeTx{
				ChainID:   c.chainID,
				Nonce:     nonce,
				To:        &to,
				Value:     amount,
				Gas:       gasLimit,
				GasTipCap: tipCap,
				GasFeeCap: feeCap,
			})

			signed, err := types.SignTx(
				tx,
				types.LatestSignerForChainID(c.chainID),
				fromPK,
			)
			if err != nil {
				return "", err
			}

			if err := c.rpc.SendTransaction(ctx, signed); err != nil {
				return "", err
			}

			return signed.Hash().Hex(), nil
		}
	}

	gasPrice := big.NewInt(1)

	tx := types.NewTransaction(
		nonce,
		to,
		amount,
		gasLimit,
		gasPrice,
		nil,
	)

	signed, err := types.SignTx(
		tx,
		types.LatestSignerForChainID(c.chainID),
		fromPK,
	)
	if err != nil {
		return "", err
	}

	if err := c.rpc.SendTransaction(ctx, signed); err != nil {
		return "", err
	}

	return signed.Hash().Hex(), nil
}

func stripHex(s string) string {
	if len(s) >= 2 && s[:2] == "0x" {
		return s[2:]
	}
	return s
}
