package coinservices

import (
	"fmt"
	"math/big"
	"sync"

	"github.com/btcsuite/btcd/btcjson"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/rpcclient"
	"github.com/google/uuid"
)

const (
	SatsPerBTC = int64(100_000_000)

	HotInitSats  = int64(1_0) * SatsPerBTC
	ColdInitSats = int64(9_0) * SatsPerBTC

	CoinbaseRewardSats = int64(50 * SatsPerBTC)
)

type BtcClient struct {
	rpc               *rpcclient.Client
	network           *chaincfg.Params
	hotAddr           *btcutil.Address
	coldAddr          *btcutil.Address
	currentWalletName string
	lock              sync.Mutex
}

func (c *BtcClient) GenerateBlocks(n int) error {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.switchToWallet("miner")
	minerAddr, _ := c.rpc.GetNewAddress(uuid.NewString())
	_, err := c.rpc.GenerateToAddress(int64(n), minerAddr, nil)
	c.switchToWallet("hot")
	return err
}

func (c *BtcClient) ListTransactions(n int) ([]btcjson.ListTransactionsResult, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	return c.rpc.ListTransactionsCount("*", n)
}

func (c *BtcClient) GetConfirmations(txHash string) (int, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	hash, err := chainhash.NewHashFromStr(txHash)
	if err != nil {
		return 0, err
	}
	tx, err := c.rpc.GetTransaction(hash)
	if err != nil {
		return 0, err
	}
	return int(tx.Confirmations), nil
}

func NewBtcClient(host, user, pass string) (*BtcClient, error) {
	rpc, _ := rpcclient.New(&rpcclient.ConnConfig{
		Host:         host,
		User:         user,
		Pass:         pass,
		HTTPPostMode: true,
		DisableTLS:   true,
	}, nil)

	c := &BtcClient{
		rpc:               rpc,
		network:           &chaincfg.RegressionNetParams,
		currentWalletName: "",
		lock:              sync.Mutex{},
	}

	return c, nil
}

func (c *BtcClient) Close() {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.rpc.Shutdown()
}

func (c *BtcClient) InitWallets() (*btcutil.Address, *btcutil.Address, error) {
	wn := "hot"
	_, _ = c.rpc.CreateWallet("hot")
	c.rpc.UnloadWallet(&wn)

	wn = "cold"
	_, _ = c.rpc.CreateWallet("cold")
	c.rpc.UnloadWallet(&wn)

	_, _ = c.rpc.CreateWallet("miner")
	c.currentWalletName = "miner"

	c.switchToWallet("cold")
	coldAddr, err := c.rpc.GetNewAddress("")
	if err != nil {
		return nil, nil, err
	}
	c.coldAddr = &coldAddr

	coldBlocks := (ColdInitSats / CoinbaseRewardSats) + 101

	c.switchToWallet("hot")
	hotAddr, err := c.rpc.GetNewAddress("")
	if err != nil {
		return nil, nil, err
	}
	c.hotAddr = &hotAddr

	hotBlocks := (HotInitSats / CoinbaseRewardSats) + 101

	c.switchToWallet("miner")
	if _, err := c.rpc.GenerateToAddress(hotBlocks, hotAddr, nil); err != nil {
		return nil, nil, err
	}

	if _, err := c.rpc.GenerateToAddress(coldBlocks, coldAddr, nil); err != nil {
		return nil, nil, err
	}

	minerAddr, _ := c.rpc.GetNewAddress(uuid.NewString())
	if _, err := c.rpc.GenerateToAddress(101, minerAddr, nil); err != nil {
		return nil, nil, err
	}

	c.switchToWallet("hot")
	return &hotAddr, &coldAddr, nil
}

func (c *BtcClient) GenerateDepositAddress(userID int64) (string, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	addr, err := c.rpc.GetNewAddress(fmt.Sprintf("user-%d", userID))
	if err != nil {
		return "", err
	}
	return addr.String(), nil
}

func (c *BtcClient) switchToWallet(wallet string) {
	c.rpc.UnloadWallet(&c.currentWalletName)

	switch wallet {
	case "cold":
		c.rpc.LoadWallet("cold")
		c.currentWalletName = "cold"
	case "hot":
		c.rpc.LoadWallet("hot")
		c.currentWalletName = "hot"
	default:
		c.rpc.LoadWallet("miner")
		c.currentWalletName = "miner"
	}

	c.rpc.SetTxFee(0)
}

func (c *BtcClient) GetWalletBalance(wallet string) (*big.Int, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.switchToWallet(wallet)
	defer c.switchToWallet("hot")

	utxos, err := c.rpc.ListUnspent()
	if err != nil {
		return nil, err
	}

	total := big.NewInt(0)
	for _, u := range utxos {
		total.Add(total, big.NewInt(int64(u.Amount*1e8)))
	}
	return total, nil
}

func (c *BtcClient) GetAddressBalance(address string) (*big.Int, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	addr, err := btcutil.DecodeAddress(address, c.network)
	if err != nil {
		return nil, err
	}

	utxos, err := c.rpc.ListUnspentMinMaxAddresses(0, 9999999, []btcutil.Address{addr})
	if err != nil {
		return nil, err
	}

	total := big.NewInt(0)
	for _, u := range utxos {
		total.Add(total, big.NewInt(int64(u.Amount*1e8)))
	}
	return total, nil
}

func (c *BtcClient) Withdraw(to string, amountSats *big.Int) (string, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	addr, err := btcutil.DecodeAddress(to, c.network)
	if err != nil {
		return "", err
	}

	tx, err := c.rpc.SendToAddress(addr, btcutil.Amount(amountSats.Uint64()))
	if err != nil {
		return "", err
	}
	return tx.String(), nil
}

func (c *BtcClient) Transfer(from, to string, amountSats *big.Int) (string, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	walletType := "hot"
	if from == (*c.coldAddr).String() {
		walletType = "cold"
	}

	c.switchToWallet(walletType)
	defer c.switchToWallet("hot")

	addr, err := btcutil.DecodeAddress(to, c.network)
	if err != nil {
		return "", err
	}

	tx, err := c.rpc.SendToAddress(addr, btcutil.Amount(amountSats.Uint64()))
	if err != nil {
		return "", err
	}
	return tx.String(), nil
}

func (c *BtcClient) MoveToCold(amountSats *big.Int) (string, error) {
	return c.sendFromWallet("hot", "cold", amountSats)
}

func (c *BtcClient) MoveToHot(amountSats *big.Int) (string, error) {
	return c.sendFromWallet("cold", "hot", amountSats)
}

func (c *BtcClient) GetWalletAddresses() (string, string) {
	return (*c.hotAddr).String(), (*c.coldAddr).String()
}

func (c *BtcClient) sendFromWallet(from, to string, amountSats *big.Int) (string, error) {
	c.lock.Lock()
	defer c.lock.Unlock()
	toAddr := c.coldAddr
	if to == "hot" {
		toAddr = c.hotAddr
	}

	c.switchToWallet(from)
	defer c.switchToWallet("hot")

	txHash, err := c.rpc.SendToAddress(*toAddr, btcutil.Amount(amountSats.Int64()))

	if err != nil {
		return "", err
	}

	return txHash.String(), nil
}
