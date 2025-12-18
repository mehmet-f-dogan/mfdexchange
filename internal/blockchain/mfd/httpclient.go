package mfd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	DefaultTimeout     = 30 * time.Second
	DefaultContentType = "application/json"
)

type MfdHttpClient struct {
	baseURL    string
	httpClient *http.Client
}

type ClientOption func(*MfdHttpClient)

func NewMfdClient(baseURL string, opts ...ClientOption) *MfdHttpClient {
	c := &MfdHttpClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

type Health struct {
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
	Version   string `json:"version"`
	Node      string `json:"node"`
}

type Wallet struct {
	Address    string `json:"address"`
	Balance    int64  `json:"balance,omitempty"`
	Nonce      int64  `json:"nonce,omitempty"`
	PublicKey  string `json:"public_key,omitempty"`
	PrivateKey string `json:"private_key,omitempty"`
	Warning    string `json:"warning,omitempty"`
}

type Transaction struct {
	From      string            `json:"from"`
	To        string            `json:"to"`
	Amount    int64             `json:"amount"`
	Nonce     int64             `json:"nonce"`
	Hash      string            `json:"hash,omitempty"`
	Signature string            `json:"signature,omitempty"`
	Meta      map[string]string `json:"meta,omitempty"`
}

type Block struct {
	Height       int64         `json:"height"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
	Difficulty   int           `json:"difficulty"`
}

type BalanceResponse struct {
	Address string `json:"address"`
	Balance int64  `json:"balance"`
}

type TransactionInfo struct {
	Hash      string `json:"hash"`
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    int64  `json:"amount"`
	Block     int64  `json:"block"`
	Timestamp int64  `json:"timestamp"`
}

type WalletTransactionsResponse struct {
	Address      string            `json:"address"`
	Transactions []TransactionInfo `json:"transactions"`
	Count        int               `json:"count"`
}

type SignTransactionRequest struct {
	From       string            `json:"from"`
	To         string            `json:"to"`
	Amount     int64             `json:"amount"`
	Nonce      int64             `json:"nonce"`
	Meta       map[string]string `json:"meta,omitempty"`
	PrivateKey string            `json:"private_key"`
}

type SignTransactionResponse struct {
	Transaction Transaction `json:"transaction"`
	Hash        string      `json:"hash"`
}

type SubmitTransactionResponse struct {
	Status  string `json:"status"`
	Hash    string `json:"hash"`
	Message string `json:"message"`
}

type TransactionStatusResponse struct {
	Transaction Transaction `json:"transaction"`
	Status      string      `json:"status"`
	Block       int64       `json:"block,omitempty"`
	Hash        string      `json:"hash"`
}

type BlocksResponse struct {
	Blocks []Block `json:"blocks"`
	Total  int     `json:"total"`
}

type MempoolResponse struct {
	PendingCount int           `json:"pending_count"`
	Transactions []Transaction `json:"transactions"`
}

type NetworkStats struct {
	ChainHeight       int64   `json:"chain_height"`
	TotalTransactions int     `json:"total_transactions"`
	TotalSupply       int64   `json:"total_supply"`
	ActiveAddresses   int     `json:"active_addresses"`
	AvgBlockTime      float64 `json:"avg_block_time"`
	PendingTxCount    int     `json:"pending_tx_count"`
}

type AdminMintRequest struct {
	To     string `json:"to"`
	Amount int64  `json:"amount"`
}

type AdminMintResponse struct {
	Status  string `json:"status"`
	Hash    string `json:"hash"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error     string `json:"error"`
	Timestamp int64  `json:"timestamp,omitempty"`
}

func (c *MfdHttpClient) get(ctx context.Context, path string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	return c.doRequest(req, out)
}

func (c *MfdHttpClient) post(ctx context.Context, path string, in interface{}, out interface{}) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", DefaultContentType)

	return c.doRequest(req, out)
}

func (c *MfdHttpClient) doRequest(req *http.Request, out interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != "" {
			return fmt.Errorf("api error (HTTP %d): %s", resp.StatusCode, errResp.Error)
		}
		return fmt.Errorf("http error: %d %s", resp.StatusCode, resp.Status)
	}

	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

func (c *MfdHttpClient) Health(ctx context.Context) (*Health, error) {
	var health Health
	err := c.get(ctx, "/api/v1/health", &health)
	return &health, err
}

func (c *MfdHttpClient) Stats(ctx context.Context) (*NetworkStats, error) {
	var stats NetworkStats
	err := c.get(ctx, "/api/v1/stats", &stats)
	return &stats, err
}

func (c *MfdHttpClient) CreateWallet(ctx context.Context) (*Wallet, error) {
	var wallet Wallet
	err := c.post(ctx, "/api/v1/wallet", nil, &wallet)
	return &wallet, err
}

func (c *MfdHttpClient) GetWallet(ctx context.Context, address string) (*Wallet, error) {
	var wallet Wallet
	err := c.get(ctx, "/api/v1/wallet/"+address, &wallet)
	return &wallet, err
}

func (c *MfdHttpClient) GetBalance(ctx context.Context, address string) (*BalanceResponse, error) {
	var resp BalanceResponse
	err := c.get(ctx, "/api/v1/wallet/"+address+"/balance", &resp)
	return &resp, err
}

func (c *MfdHttpClient) GetWalletTransactions(ctx context.Context, address string) (*WalletTransactionsResponse, error) {
	var resp WalletTransactionsResponse
	err := c.get(ctx, "/api/v1/wallet/"+address+"/transactions", &resp)
	return &resp, err
}

func (c *MfdHttpClient) SignTransaction(ctx context.Context, req SignTransactionRequest) (*SignTransactionResponse, error) {
	var resp SignTransactionResponse
	err := c.post(ctx, "/api/v1/transaction/sign", req, &resp)
	return &resp, err
}

func (c *MfdHttpClient) SubmitTransaction(ctx context.Context, tx Transaction) (*SubmitTransactionResponse, error) {
	var resp SubmitTransactionResponse
	err := c.post(ctx, "/api/v1/transaction", tx, &resp)
	return &resp, err
}

func (c *MfdHttpClient) GetTransaction(ctx context.Context, hash string) (*TransactionStatusResponse, error) {
	var resp TransactionStatusResponse
	err := c.get(ctx, "/api/v1/transaction/"+hash, &resp)
	return &resp, err
}

func (c *MfdHttpClient) WaitForTransaction(ctx context.Context, hash string, pollInterval time.Duration) (*TransactionStatusResponse, error) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
			tx, err := c.GetTransaction(ctx, hash)
			if err != nil {
				return nil, err
			}
			if tx.Status == "confirmed" {
				return tx, nil
			}
		}
	}
}

func (c *MfdHttpClient) CreateBlock(ctx context.Context) error {
	path := "/api/v1/block"
	err := c.post(ctx, path, nil, nil)
	return err
}

func (c *MfdHttpClient) GetBlocks(ctx context.Context, limit int) (*BlocksResponse, error) {
	var resp BlocksResponse
	path := fmt.Sprintf("/api/v1/blocks?limit=%d", limit)
	err := c.get(ctx, path, &resp)
	return &resp, err
}

func (c *MfdHttpClient) GetBlock(ctx context.Context, height int64) (*Block, error) {
	var block Block
	err := c.get(ctx, fmt.Sprintf("/api/v1/block/%d", height), &block)
	return &block, err
}

func (c *MfdHttpClient) GetLatestBlock(ctx context.Context) (*Block, error) {
	var block Block
	err := c.get(ctx, "/api/v1/block/latest", &block)
	return &block, err
}

func (c *MfdHttpClient) GetMempool(ctx context.Context) (*MempoolResponse, error) {
	var resp MempoolResponse
	err := c.get(ctx, "/api/v1/mempool", &resp)
	return &resp, err
}

func (c *MfdHttpClient) Mint(ctx context.Context, to string, amount int64) (*AdminMintResponse, error) {
	var resp AdminMintResponse
	req := AdminMintRequest{
		To:     to,
		Amount: amount,
	}
	err := c.post(ctx, "/api/v1/admin/mint", req, &resp)
	return &resp, err
}

func (c *MfdHttpClient) GenesisTransfer(ctx context.Context, to string, amount int64) (*AdminMintResponse, error) {
	var resp AdminMintResponse
	req := AdminMintRequest{
		To:     to,
		Amount: amount,
	}
	err := c.post(ctx, "/api/v1/admin/genesis-transfer", req, &resp)
	return &resp, err
}

func (c *MfdHttpClient) CreateAndSubmitTransaction(ctx context.Context, from, to, privateKey string, amount, nonce int64, meta map[string]string) (*SubmitTransactionResponse, error) {
	signResp, err := c.SignTransaction(ctx, SignTransactionRequest{
		From:       from,
		To:         to,
		Amount:     amount,
		Nonce:      nonce,
		Meta:       meta,
		PrivateKey: privateKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	submitResp, err := c.SubmitTransaction(ctx, signResp.Transaction)
	if err != nil {
		return nil, fmt.Errorf("failed to submit transaction: %w", err)
	}

	return submitResp, nil
}

func (c *MfdHttpClient) IsHealthy(ctx context.Context) bool {
	health, err := c.Health(ctx)
	return err == nil && health.Status == "healthy"
}
