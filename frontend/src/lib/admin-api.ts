import api from "./api";

export interface SystemStatus {
  blockchain: {
    sat: {
      connected: boolean;
      balance: string;
      network: string;
    };
    wei: {
      connected: boolean;
      block_number: number;
      network: string;
    };
    mfd: {
      connected: boolean;
      chain_size: number;
      network: string;
    };
  };
  services: {
    deposit_monitor: string;
    withdrawal_processor: string;
    wallet_transfer_monitor: string;
  };
}

export interface SystemWallet {
  asset: string;
  hot: {
    address: string;
    balance: string;
  };
  cold: {
    address: string;
    balance: string;
  };
}

export interface PendingDeposit {
  id: number;
  user_id: number;
  asset: string;
  address: string;
  tx_hash: string;
  amount: string;
  confirmations: number;
  status: string;
  detected_at: string;
}

export interface PendingWithdrawal {
  id: number;
  user_id: number;
  asset: string;
  to_address: string;
  amount: string;
  fee: string;
  tx_hash: string | null;
  status: string;
  confirmations: number;
  requested_at: string;
}

export interface TransferStatus {
  ID: number;
  Asset: string;
  FromWallet: string;
  ToWallet: string;
  Amount: string;
  TxHash: { String: string; Valid: boolean };
  Status: string;
  Confirmations: number;
  InitiatedAt: string;
  ConfirmedAt: { Time: string; Valid: boolean };
}

export const admin = {
  getSystemStatus: async (): Promise<SystemStatus> => {
    const response = await api.get("/admin/system/status");
    return response.data;
  },

  getSystemBalances: async (): Promise<any> => {
    const response = await api.get("/admin/system/balances");
    return response.data;
  },

  getSystemWallets: async (asset: string): Promise<SystemWallet> => {
    const response = await api.get(`/admin/wallet/system/${asset}`);
    return response.data;
  },

  transferToCold: async (asset: string, amount: string) => {
    const response = await api.post("/admin/wallet/transfer/cold", {
      asset,
      amount,
    });
    return response.data;
  },

  transferToHot: async (asset: string, amount: string) => {
    const response = await api.post("/admin/wallet/transfer/hot", {
      asset,
      amount,
    });
    return response.data;
  },

  getTransferStatus: async (id: number): Promise<TransferStatus> => {
    const response = await api.get(`/admin/wallet/transfer/${id}`);
    return response.data;
  },

  syncWalletBalance: async (asset: string, type: "hot" | "cold") => {
    const response = await api.post(`/admin/wallet/sync/${asset}/${type}`);
    return response.data;
  },

  getPendingDeposits: async (): Promise<{ deposits: PendingDeposit[] }> => {
    const response = await api.get("/admin/deposits/pending");
    return response.data;
  },

  getPendingWithdrawals: async (): Promise<{
    withdrawals: PendingWithdrawal[];
  }> => {
    const response = await api.get("/admin/withdrawals/pending");
    return response.data;
  },
};

export interface ReconciliationRun {
  ID: number;
  Status: string;
  StartedAt: string;
  CompletedAt?: string;
  DurationMs?: number;
  TotalChecks: number;
  PassedChecks: number;
  FailedChecks: number;
  ErrorMessage?: string;
}

export interface ReconciliationIssue {
  ID: number;
  RunID: number;
  Severity: string;
  Category: string;
  AccountID?: number;
  ExpectedValue?: string;
  ActualValue?: string;
  Difference?: string;
  Description: string;
  DetectedAt: string;
}

export const reconciliation = {
  runReconciliation: async () => {
    const response = await api.post("/admin/reconciliation/run");
    return response.data;
  },

  getRecentRuns: async (limit = 20): Promise<{ runs: ReconciliationRun[] }> => {
    const response = await api.get(`/admin/reconciliation/runs?limit=${limit}`);
    return response.data;
  },

  getRun: async (id: number): Promise<ReconciliationRun> => {
    const response = await api.get(`/admin/reconciliation/runs/${id}`);
    return response.data;
  },

  getIssues: async (
    runId: number
  ): Promise<{ issues: ReconciliationIssue[] }> => {
    const response = await api.get(
      `/admin/reconciliation/runs/${runId}/issues`
    );
    return response.data;
  },
};

export default admin;
