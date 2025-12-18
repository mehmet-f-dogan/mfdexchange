CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  email TEXT,
  role TEXT NOT NULL DEFAULT 'USER',
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ledger_accounts (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  asset TEXT NOT NULL,
  type TEXT NOT NULL,
  balance NUMERIC(78,0) NOT NULL DEFAULT 0,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  UNIQUE(user_id, asset, type)
);
CREATE INDEX IF NOT EXISTS idx_ledger_accounts_user ON ledger_accounts(user_id);

CREATE TABLE IF NOT EXISTS ledger_transactions (
  id BIGSERIAL PRIMARY KEY,
  idempotency_key TEXT UNIQUE NOT NULL,
  type TEXT NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ledger_entries (
  id BIGSERIAL PRIMARY KEY,
  txn_id BIGINT REFERENCES ledger_transactions(id) ON DELETE CASCADE,
  account_id BIGINT REFERENCES ledger_accounts(id) ON DELETE CASCADE,
  change NUMERIC(78,0) NOT NULL,
  meta JSONB NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_txn ON ledger_entries(txn_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_account ON ledger_entries(account_id);

-- User deposit addresses
CREATE TABLE IF NOT EXISTS deposit_addresses (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  asset TEXT NOT NULL,
  address TEXT NOT NULL,
  pk TEXT,
  derivation_path TEXT,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  UNIQUE(address, asset),
  UNIQUE(user_id, asset)
);
CREATE INDEX IF NOT EXISTS idx_deposit_addresses_user ON deposit_addresses(user_id);
CREATE INDEX IF NOT EXISTS idx_deposit_addresses_address ON deposit_addresses(address, asset);

-- Hot/Cold wallet addresses
CREATE TABLE IF NOT EXISTS system_wallets (
  id BIGSERIAL PRIMARY KEY,
  asset TEXT NOT NULL,
  wallet_type TEXT NOT NULL, -- 'hot' or 'cold'
  address TEXT NOT NULL,
  balance NUMERIC(78,0) NOT NULL DEFAULT 0,
  last_synced_at TIMESTAMP WITH TIME ZONE,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  UNIQUE(asset, wallet_type)
);

-- Deposit tracking
CREATE TABLE IF NOT EXISTS deposits (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  asset TEXT NOT NULL,
  address TEXT NOT NULL,
  tx_hash TEXT NOT NULL,
  amount NUMERIC(78,0) NOT NULL,
  confirmations INT NOT NULL DEFAULT 0,
  required_confirmations INT NOT NULL,
  status TEXT NOT NULL, -- 'pending', 'confirmed', 'credited', 'failed'
  ledger_txn_id BIGINT REFERENCES ledger_transactions(id),
  detected_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  confirmed_at TIMESTAMP WITH TIME ZONE,
  credited_at TIMESTAMP WITH TIME ZONE,
  UNIQUE(tx_hash, asset)
);
CREATE INDEX IF NOT EXISTS idx_deposits_user ON deposits(user_id);
CREATE INDEX IF NOT EXISTS idx_deposits_status ON deposits(status);
CREATE INDEX IF NOT EXISTS idx_deposits_tx_hash ON deposits(tx_hash, asset);

-- Withdrawal tracking
CREATE TABLE IF NOT EXISTS withdrawals (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  asset TEXT NOT NULL,
  to_address TEXT NOT NULL,
  amount NUMERIC(78,0) NOT NULL,
  fee NUMERIC(78,0) NOT NULL,
  tx_hash TEXT,
  status TEXT NOT NULL, -- 'pending', 'processing', 'broadcast', 'confirmed', 'failed'
  confirmations INT NOT NULL DEFAULT 0,
  required_confirmations INT NOT NULL,
  ledger_txn_id BIGINT REFERENCES ledger_transactions(id),
  error_message TEXT,
  requested_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  broadcast_at TIMESTAMP WITH TIME ZONE,
  confirmed_at TIMESTAMP WITH TIME ZONE,
  UNIQUE(id)
);
CREATE INDEX IF NOT EXISTS idx_withdrawals_user ON withdrawals(user_id);
CREATE INDEX IF NOT EXISTS idx_withdrawals_status ON withdrawals(status);
CREATE INDEX IF NOT EXISTS idx_withdrawals_tx_hash ON withdrawals(tx_hash);

-- Hot/Cold wallet transfers
CREATE TABLE IF NOT EXISTS wallet_transfers (
  id BIGSERIAL PRIMARY KEY,
  asset TEXT NOT NULL,
  from_wallet TEXT NOT NULL, -- 'hot' or 'cold'
  to_wallet TEXT NOT NULL,   -- 'hot' or 'cold'
  amount NUMERIC(78,0) NOT NULL,
  tx_hash TEXT,
  status TEXT NOT NULL, -- 'pending', 'broadcast', 'confirmed', 'failed'
  confirmations INT NOT NULL DEFAULT 0,
  ledger_txn_id BIGINT REFERENCES ledger_transactions(id),
  initiated_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  confirmed_at TIMESTAMP WITH TIME ZONE
);
CREATE INDEX IF NOT EXISTS idx_wallet_transfers_status ON wallet_transfers(status);

-- Reconciliation runs
CREATE TABLE IF NOT EXISTS reconciliation_runs (
  id BIGSERIAL PRIMARY KEY,
  status TEXT NOT NULL, -- 'running', 'completed', 'failed'
  started_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
  completed_at TIMESTAMP WITH TIME ZONE,
  duration_ms BIGINT,
  total_checks INT NOT NULL DEFAULT 0,
  passed_checks INT NOT NULL DEFAULT 0,
  failed_checks INT NOT NULL DEFAULT 0,
  error_message TEXT
);

-- Reconciliation issues
CREATE TABLE IF NOT EXISTS reconciliation_issues (
  id BIGSERIAL PRIMARY KEY,
  run_id BIGINT REFERENCES reconciliation_runs(id) ON DELETE CASCADE,
  severity TEXT NOT NULL, -- 'critical', 'warning', 'info'
  category TEXT NOT NULL, -- 'balance_mismatch', 'double_entry_violation', 'blockchain_mismatch'
  account_id BIGINT,
  expected_value TEXT,
  actual_value TEXT,
  difference TEXT,
  description TEXT NOT NULL,
  detected_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_reconciliation_runs_status ON reconciliation_runs(status);
CREATE INDEX IF NOT EXISTS idx_reconciliation_runs_started ON reconciliation_runs(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_reconciliation_issues_run ON reconciliation_issues(run_id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_issues_severity ON reconciliation_issues(severity);