import axios from "axios";

export const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_BASEURL,
  withCredentials: false,
});

// Add token to all requests if it exists
if (typeof window !== "undefined") {
  api.interceptors.request.use((config) => {
    const token = localStorage.getItem("token");
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  });
}

export interface User {
  ID: string;
  Email: string;
  Role: string;
}

export interface Balance {
  asset: string;
  balance: string;
}

export interface Transaction {
  id: number;
  type: string;
  created_at: string;
  idempotency_key: string;
  entries: Entry[];
}
export interface SwapQuote {
  from_amount: string;
  to_amount: string;
  fee: string;
  rate: string;
}
export interface Entry {
  id: number;
  account_id: number;
  change: string;
  created_at: string;
  meta?: any;
}

export interface WithdrawalStatus {
  ID: number;
  UserID: number;
  Asset: string;
  ToAddress: string;
  Amount: string;
  Fee: string;
  TxHash: { String: string; Valid: boolean };
  Status: string;
  Confirmations: number;
  RequiredConfirmations: number;
  RequestedAt: string;
  ConfirmedAt: { Time: string; Valid: boolean };
}

export const auth = {
  register: async (email: string, password: string, isAdmin: boolean) => {
    const response = await api.post("/auth/register", {
      email,
      password,
      role: isAdmin ? "ADMIN" : "USER",
    });
    if (response.data.token) {
      localStorage.setItem("token", response.data.token);
      localStorage.setItem("id", response.data.id);
      localStorage.setItem("role", response.data.role);
    }
    return response.data;
  },

  login: async (email: string, password: string) => {
    const response = await api.post("/auth/login", { email, password });
    if (response.data.token) {
      localStorage.setItem("token", response.data.token);
      localStorage.setItem("id", response.data.id);
      localStorage.setItem("role", response.data.role);
    }
    return response.data;
  },

  logout: async () => {
    await api.post("/auth/logout");
    localStorage.removeItem("token");
  },

  me: async (): Promise<User> => {
    const response = await api.get("/auth/me");
    return response.data;
  },
};

export const ledger = {
  getBalances: async (): Promise<{ balances: Balance[] }> => {
    const response = await api.get("/ledger/balances");
    return response.data;
  },

  getTransactions: async (
    limit = 20,
    offset = 0
  ): Promise<{ transactions: Transaction[] }> => {
    const response = await api.get(
      `/ledger/transactions?limit=${limit}&offset=${offset}`
    );
    return response.data;
  },

  transfer: async (toUserId: number, asset: string, amount: string) => {
    const response = await api.post("/ledger/transfer", {
      to_user_id: toUserId,
      asset,
      amount,
    });
    return response.data;
  },

  getSwapQuote: async (
    fromAsset: string,
    toAsset: string,
    amount: string
  ): Promise<SwapQuote> => {
    const response = await api.post("/ledger/swap/quote", {
      from_asset: fromAsset,
      to_asset: toAsset,
      amount: amount,
    });
    return response.data;
  },

  swap: async (fromAsset: string, toAsset: string, amount: string) => {
    const response = await api.post("/ledger/swap", {
      from_asset: fromAsset,
      to_asset: toAsset,
      amount: amount,
    });
    return response.data;
  },
};

export const wallet = {
  getDepositAddress: async (
    asset: string
  ): Promise<{ asset: string; address: string }> => {
    const response = await api.get(`/wallet/address/${asset}`);
    return response.data;
  },

  withdraw: async (asset: string, toAddress: string, amount: string) => {
    const response = await api.post("/wallet/withdraw", {
      asset,
      to_address: toAddress,
      amount,
    });
    return response.data;
  },

  getWithdrawalStatus: async (id: number): Promise<WithdrawalStatus> => {
    const response = await api.get(`/wallet/withdrawal/${id}`);
    return response.data;
  },
};

export default api;
