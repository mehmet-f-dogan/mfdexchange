"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import {
  auth,
  ledger,
  wallet,
  User,
  Balance,
  Transaction,
  SwapQuote,
} from "@/lib/api";
import {
  admin as adminApi,
  SystemStatus,
  SystemWallet,
  PendingDeposit,
  PendingWithdrawal,
  ReconciliationRun,
  ReconciliationIssue,
  reconciliation as reconApi,
} from "@/lib/admin-api";
import {
  Bitcoin,
  Send,
  ArrowDownToLine,
  ArrowUpFromLine,
  RefreshCw,
  LogOut,
  Copy,
  Check,
  History,
  Settings,
  Activity,
  DollarSign,
  TrendingUp,
  Shield,
  CheckCircle2,
  XCircle,
  AlertTriangle,
} from "lucide-react";
import { QRCodeSVG } from "qrcode.react";
import { format } from "date-fns";

type Tab =
  | "dashboard"
  | "admin-status"
  | "admin-wallets"
  | "admin-operations"
  | "admin-reconciliation";

export default function Dashboard() {
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [balances, setBalances] = useState<Balance[]>([]);
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [isAdmin, setIsAdmin] = useState(false);
  const [activeTab, setActiveTab] = useState<Tab>("dashboard");

  // Admin states
  const [systemStatus, setSystemStatus] = useState<SystemStatus | null>(null);
  const [systemBalances, setSystemBalances] = useState<any>(null);
  const [btcWallet, setBtcWallet] = useState<SystemWallet | null>(null);
  const [ethWallet, setEthWallet] = useState<SystemWallet | null>(null);
  const [mfdWallet, setMfdWallet] = useState<SystemWallet | null>(null);
  const [pendingDeposits, setPendingDeposits] = useState<PendingDeposit[]>([]);
  const [pendingWithdrawals, setPendingWithdrawals] = useState<
    PendingWithdrawal[]
  >([]);
  const [reconciliationRuns, setReconciliationRuns] = useState<
    ReconciliationRun[]
  >([]);
  const [selectedRun, setSelectedRun] = useState<ReconciliationRun | null>(
    null
  );
  const [reconciliationIssues, setReconciliationIssues] = useState<
    ReconciliationIssue[]
  >([]);
  const [runningReconciliation, setRunningReconciliation] = useState(false);

  // Modal states
  const [showDeposit, setShowDeposit] = useState(false);
  const [showWithdraw, setShowWithdraw] = useState(false);
  const [showSend, setShowSend] = useState(false);
  const [showTransfer, setShowTransfer] = useState(false);
  const [showSwap, setShowSwap] = useState(false);

  // Form states
  const [selectedAsset, setSelectedAsset] = useState<"SAT" | "WEI" | "MFD">(
    "SAT"
  );
  const [depositAddress, setDepositAddress] = useState("");
  const [copied, setCopied] = useState(false);
  const [withdrawAddress, setWithdrawAddress] = useState("");
  const [withdrawAmount, setWithdrawAmount] = useState("");
  const [sendToUserId, setSendToUserId] = useState("");
  const [sendAmount, setSendAmount] = useState("");
  const [sendAsset, setSendAsset] = useState<"SAT" | "WEI" | "MFD">("SAT");

  // Swap states
  const [swapFromAsset, setSwapFromAsset] = useState<"SAT" | "WEI" | "MFD">(
    "SAT"
  );
  const [swapToAsset, setSwapToAsset] = useState<"SAT" | "WEI" | "MFD">("WEI");
  const [swapFromAmount, setSwapFromAmount] = useState("");
  const [swapQuote, setSwapQuote] = useState<SwapQuote | null>(null);
  const [loadingQuote, setLoadingQuote] = useState(false);

  // Admin transfer states
  const [transferAsset, setTransferAsset] = useState<"SAT" | "WEI" | "MFD">(
    "SAT"
  );
  const [transferAmount, setTransferAmount] = useState("");
  const [transferDirection, setTransferDirection] = useState<
    "to-cold" | "to-hot"
  >("to-cold");

  useEffect(() => {
    loadData();
    checkAdmin();
  }, []);

  useEffect(() => {
    if (activeTab.startsWith("admin-") && isAdmin) {
      loadAdminData();
    }
  }, [activeTab, isAdmin]);

  const checkAdmin = () => {
    const cookies = document.cookie.split(";");
    const adminCookie = cookies.find((c) => c.trim().startsWith("admin="));
    if (adminCookie) {
      const isAdminUser = adminCookie.split("=")[1] === "true";
      setIsAdmin(isAdminUser);
    }
  };

  const loadData = async () => {
    try {
      const [userData, balanceData, txData] = await Promise.all([
        auth.me(),
        ledger.getBalances(),
        ledger.getTransactions(20, 0),
      ]);

      setUser(userData);
      setBalances(balanceData.balances || []);
      setTransactions(txData.transactions || []);
    } catch (error) {
      console.error("Failed to load data:", error);
      router.push("/");
    } finally {
      setLoading(false);
    }
  };

  const loadAdminData = async () => {
    try {
      if (activeTab === "admin-status") {
        const [status, sysBalances, deposits, withdrawals] = await Promise.all([
          adminApi.getSystemStatus(),
          adminApi.getSystemBalances(),
          adminApi.getPendingDeposits(),
          adminApi.getPendingWithdrawals(),
        ]);
        setSystemStatus(status);
        setSystemBalances(sysBalances);
        setPendingDeposits(deposits.deposits || []);
        setPendingWithdrawals(withdrawals.withdrawals || []);
      } else if (activeTab === "admin-wallets") {
        const [sat, wei, mfd] = await Promise.all([
          adminApi.getSystemWallets("SAT"),
          adminApi.getSystemWallets("WEI"),
          adminApi.getSystemWallets("MFD"),
        ]);
        setBtcWallet(sat);
        setEthWallet(wei);
        setMfdWallet(mfd);
      } else if (activeTab === "admin-reconciliation") {
        const runs = await reconApi.getRecentRuns(10);
        setReconciliationRuns(runs.runs || []);
        if (runs.runs && runs.runs.length > 0) {
          const latest = runs.runs[0];
          setSelectedRun(latest);
          const issuesData = await reconApi.getIssues(latest.ID);
          setReconciliationIssues(issuesData.issues || []);
        }
      }
    } catch (error) {
      console.error("Failed to load admin data:", error);
    }
  };

  const refresh = async () => {
    setRefreshing(true);
    await loadData();
    if (activeTab.startsWith("admin-")) {
      await loadAdminData();
    }
    setRefreshing(false);
  };

  const handleLogout = () => {
    auth.logout();
    document.cookie = "admin=false; path=/";
    router.push("/");
  };

  const formatBalance = (balance: string, asset: string) => {
    return balance;
  };

  const handleGetDepositAddress = async (asset: "SAT" | "WEI" | "MFD") => {
    try {
      const result = await wallet.getDepositAddress(asset);
      setDepositAddress(result.address);
      setSelectedAsset(asset);
      setShowDeposit(true);
    } catch (error: any) {
      alert(
        "Failed to get deposit address: " +
          (error.response?.data?.error || error.message)
      );
    }
  };

  const copyAddress = () => {
    navigator.clipboard.writeText(depositAddress);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleWithdraw = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const result = await wallet.withdraw(
        selectedAsset,
        withdrawAddress,
        String(Math.floor(parseFloat(withdrawAmount)))
      );
      alert(`Withdrawal request submitted! ID: ${result.withdrawal_id}`);
      setShowWithdraw(false);
      setWithdrawAddress("");
      setWithdrawAmount("");
      refresh();
    } catch (error: any) {
      alert(
        "Withdrawal failed: " + (error.response?.data?.error || error.message)
      );
    }
  };

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      let amount = String(Math.floor(parseFloat(sendAmount)));
      const result = await ledger.transfer(
        parseInt(sendToUserId),
        sendAsset,
        amount
      );
      alert(`Transfer successful! Transaction ID: ${result.transaction_id}`);
      setShowSend(false);
      setSendToUserId("");
      setSendAmount("");
      refresh();
    } catch (error: any) {
      alert(
        "Transfer failed: " + (error.response?.data?.error || error.message)
      );
    }
  };

  const fetchSwapQuote = async (
    fromAsset: string,
    toAsset: string,
    fromAmount: string
  ) => {
    if (!fromAmount || parseFloat(fromAmount) <= 0) {
      setSwapQuote(null);
      return;
    }

    setLoadingQuote(true);
    try {
      const amount = String(Math.floor(parseFloat(fromAmount)));
      const quote = await ledger.getSwapQuote(fromAsset, toAsset, amount);
      setSwapQuote(quote);
    } catch (error: any) {
      console.error("Failed to fetch quote:", error);
      setSwapQuote(null);
    } finally {
      setLoadingQuote(false);
    }
  };

  const handleSwap = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!swapQuote) {
      alert("Please wait for rate calculation");
      return;
    }

    try {
      const result = await ledger.swap(
        swapFromAsset,
        swapToAsset,
        swapQuote.from_amount
      );
      alert(`Swap successful! Transaction ID: ${result.transaction_id}`);
      setShowSwap(false);
      setSwapFromAmount("");
      setSwapQuote(null);
      refresh();
    } catch (error: any) {
      alert("Swap failed: " + (error.response?.data?.error || error.message));
    }
  };

  const handleAdminTransfer = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      let amount = String(Math.floor(parseFloat(transferAmount)));
      const result =
        transferDirection === "to-cold"
          ? await adminApi.transferToCold(transferAsset, amount)
          : await adminApi.transferToHot(transferAsset, amount);

      alert(`Transfer initiated! ID: ${result.transfer_id}`);
      setShowTransfer(false);
      setTransferAmount("");
      refresh();
    } catch (error: any) {
      alert(
        "Transfer failed: " + (error.response?.data?.error || error.message)
      );
    }
  };

  const handleSyncWallet = async (
    asset: "SAT" | "WEI" | "MFD",
    type: "hot" | "cold"
  ) => {
    try {
      await adminApi.syncWalletBalance(asset, type);
      alert("Wallet synced successfully!");
      loadAdminData();
    } catch (error: any) {
      alert("Sync failed: " + (error.response?.data?.error || error.message));
    }
  };

  const handleRunReconciliation = async () => {
    setRunningReconciliation(true);
    try {
      const run = await reconApi.runReconciliation();
      alert(
        `Reconciliation completed! ${run.PassedChecks}/${run.TotalChecks} checks passed`
      );
      loadAdminData();
    } catch (error: any) {
      alert(
        "Reconciliation failed: " +
          (error.response?.data?.error || error.message)
      );
    } finally {
      setRunningReconciliation(false);
    }
  };

  const handleViewRunDetails = async (run: ReconciliationRun) => {
    setSelectedRun(run);
    try {
      const issuesData = await reconApi.getIssues(run.ID);
      setReconciliationIssues(issuesData.issues || []);
    } catch (error: any) {
      console.error("Failed to load issues:", error);
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 to-slate-100">
      {/* Header */}
      <header className="bg-white shadow-sm">
        <div className="container mx-auto px-6 py-4">
          <div className="flex justify-between items-center">
            <div className="flex items-center space-x-3">
              <div className="bg-gradient-to-r from-blue-600 to-indigo-600 p-2 rounded-lg">
                <Bitcoin className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-xl font-bold text-gray-900">mfdexchange</h1>
                <p className="text-sm text-gray-500">
                  {user?.Email}{" "}
                  {isAdmin && (
                    <span className="text-purple-600 font-semibold">
                      • Admin
                    </span>
                  )}
                </p>
              </div>
            </div>
            <div className="flex items-center space-x-3">
              <button
                onClick={refresh}
                className="p-2 text-gray-600 hover:text-blue-600 transition-colors"
                disabled={refreshing}
              >
                <RefreshCw
                  className={`w-5 h-5 ${refreshing ? "animate-spin" : ""}`}
                />
              </button>
              <button
                onClick={handleLogout}
                className="flex items-center space-x-2 px-4 py-2 bg-red-50 text-red-600 rounded-lg hover:bg-red-100 transition-colors"
              >
                <LogOut className="w-4 h-4" />
                <span>Logout</span>
              </button>
            </div>
          </div>
        </div>
      </header>

      {/* Tabs */}
      <div className="bg-white shadow-sm border-b">
        <div className="container mx-auto px-6">
          <div className="flex space-x-8">
            <button
              onClick={() => setActiveTab("dashboard")}
              className={`py-4 px-2 border-b-2 transition-colors ${
                activeTab === "dashboard"
                  ? "border-blue-600 text-blue-600"
                  : "border-transparent text-gray-600 hover:text-blue-600"
              }`}
            >
              <div className="flex items-center space-x-2">
                <DollarSign className="w-4 h-4" />
                <span className="font-medium">My Account</span>
              </div>
            </button>

            {isAdmin && (
              <>
                <button
                  onClick={() => setActiveTab("admin-status")}
                  className={`py-4 px-2 border-b-2 transition-colors ${
                    activeTab === "admin-status"
                      ? "border-purple-600 text-purple-600"
                      : "border-transparent text-gray-600 hover:text-purple-600"
                  }`}
                >
                  <div className="flex items-center space-x-2">
                    <Activity className="w-4 h-4" />
                    <span className="font-medium">System Status</span>
                  </div>
                </button>

                <button
                  onClick={() => setActiveTab("admin-wallets")}
                  className={`py-4 px-2 border-b-2 transition-colors ${
                    activeTab === "admin-wallets"
                      ? "border-purple-600 text-purple-600"
                      : "border-transparent text-gray-600 hover:text-purple-600"
                  }`}
                >
                  <div className="flex items-center space-x-2">
                    <Shield className="w-4 h-4" />
                    <span className="font-medium">Wallets</span>
                  </div>
                </button>

                <button
                  onClick={() => setActiveTab("admin-operations")}
                  className={`py-4 px-2 border-b-2 transition-colors ${
                    activeTab === "admin-operations"
                      ? "border-purple-600 text-purple-600"
                      : "border-transparent text-gray-600 hover:text-purple-600"
                  }`}
                >
                  <div className="flex items-center space-x-2">
                    <Settings className="w-4 h-4" />
                    <span className="font-medium">Operations</span>
                  </div>
                </button>

                <button
                  onClick={() => setActiveTab("admin-reconciliation")}
                  className={`py-4 px-2 border-b-2 transition-colors ${
                    activeTab === "admin-reconciliation"
                      ? "border-purple-600 text-purple-600"
                      : "border-transparent text-gray-600 hover:text-purple-600"
                  }`}
                >
                  <div className="flex items-center space-x-2">
                    <CheckCircle2 className="w-4 h-4" />
                    <span className="font-medium">Reconciliation</span>
                  </div>
                </button>
              </>
            )}
          </div>
        </div>
      </div>

      <div className="container mx-auto px-6 py-8">
        {/* User Dashboard Tab */}
        {activeTab === "dashboard" && (
          <>
            {/* Balances */}
            <div className="grid md:grid-cols-2 gap-6 mb-8">
              {["SAT", "WEI", "MFD"].map((asset) => {
                const balance =
                  balances.find((b) => b.asset === asset)?.balance || "0";
                return (
                  <div
                    key={asset}
                    className="bg-white rounded-xl shadow-lg p-6"
                  >
                    <div className="flex justify-between items-start mb-4">
                      <div>
                        <p className="text-sm text-gray-500 mb-1">
                          {asset} Balance
                        </p>
                        <p className="text-3xl font-bold text-gray-900">
                          {formatBalance(balance, asset)} {asset}
                        </p>
                      </div>
                      <div
                        className={`p-3 rounded-lg ${
                          asset === "SAT"
                            ? "bg-orange-100"
                            : asset === "WEI"
                            ? "bg-purple-100"
                            : "bg-green-100"
                        }`}
                      >
                        <Bitcoin
                          className={`w-6 h-6 ${
                            asset === "SAT"
                              ? "bg-orange-600"
                              : asset === "WEI"
                              ? "bg-purple-600"
                              : "bg-green-600"
                          }`}
                        />
                      </div>
                    </div>
                    <div className="grid grid-cols-3 gap-2">
                      <button
                        onClick={() =>
                          handleGetDepositAddress(
                            asset as "SAT" | "WEI" | "MFD"
                          )
                        }
                        className="flex items-center justify-center space-x-1 px-3 py-2 bg-green-50 text-green-600 rounded-lg hover:bg-green-100 transition-colors text-sm"
                      >
                        <ArrowDownToLine className="w-4 h-4" />
                        <span>Deposit</span>
                      </button>
                      <button
                        onClick={() => {
                          setSelectedAsset(asset as "SAT" | "WEI" | "MFD");
                          setShowWithdraw(true);
                        }}
                        className="flex items-center justify-center space-x-1 px-3 py-2 bg-red-50 text-red-600 rounded-lg hover:bg-red-100 transition-colors text-sm"
                      >
                        <ArrowUpFromLine className="w-4 h-4" />
                        <span>Withdraw</span>
                      </button>
                      <button
                        onClick={() => {
                          setSendAsset(asset as "SAT" | "WEI" | "MFD");
                          setShowSend(true);
                        }}
                        className="flex items-center justify-center space-x-1 px-3 py-2 bg-blue-50 text-blue-600 rounded-lg hover:bg-blue-100 transition-colors text-sm"
                      >
                        <Send className="w-4 h-4" />
                        <span>Send</span>
                      </button>
                    </div>
                    <button
                      onClick={() => {
                        setSwapFromAsset(asset as "SAT" | "WEI" | "MFD");
                        const assets: Array<"SAT" | "WEI" | "MFD"> = [
                          "SAT",
                          "WEI",
                          "MFD",
                        ];
                        const otherAssets = assets.filter((a) => a !== asset);
                        setSwapToAsset(otherAssets[0]);
                        setSwapQuote(null);
                        setSwapFromAmount("");
                        setShowSwap(true);
                      }}
                      className="w-full mt-2 flex items-center justify-center space-x-1 px-3 py-2 bg-purple-50 text-purple-600 rounded-lg hover:bg-purple-100 transition-colors text-sm font-medium"
                    >
                      <RefreshCw className="w-4 h-4" />
                      <span>Swap</span>
                    </button>
                  </div>
                );
              })}
            </div>

            {/* Transaction History */}
            <div className="bg-white rounded-xl shadow-lg p-6">
              <div className="flex items-center space-x-2 mb-6">
                <History className="w-5 h-5 text-gray-600" />
                <h2 className="text-xl font-bold text-gray-900">
                  Transaction History
                </h2>
              </div>
              <div className="space-y-3">
                {transactions.length === 0 ? (
                  <p className="text-center text-gray-500 py-8">
                    No transactions yet
                  </p>
                ) : (
                  transactions.map((tx) => (
                    <div
                      key={tx.id}
                      className="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow"
                    >
                      <div className="flex justify-between items-start mb-2">
                        <div>
                          <span className="inline-block px-2 py-1 bg-blue-100 text-blue-700 text-xs font-semibold rounded mb-2">
                            {tx.type.toUpperCase().replace("_", " ")}
                          </span>
                          <p className="text-xs text-gray-500">
                            {format(
                              new Date(tx.created_at),
                              "MMM dd, yyyy HH:mm:ss"
                            )}
                          </p>
                        </div>
                        <p className="text-xs text-gray-400">ID: {tx.id}</p>
                      </div>
                      <div className="space-y-1">
                        {tx.entries.map((entry) => (
                          <div
                            key={entry.id}
                            className="flex justify-between text-sm"
                          >
                            <span className="text-gray-600">
                              Account {entry.account_id}
                            </span>
                            <span
                              className={`font-mono ${
                                entry.change.startsWith("-")
                                  ? "text-red-600"
                                  : "text-green-600"
                              }`}
                            >
                              {entry.change}
                            </span>
                          </div>
                        ))}
                      </div>
                    </div>
                  ))
                )}
              </div>
            </div>
          </>
        )}

        {/* Admin Status Tab */}
        {activeTab === "admin-status" && systemStatus && (
          <div className="space-y-6">
            {/* System Status Cards */}
            <div className="grid md:grid-cols-2 gap-6">
              <div className="bg-white rounded-xl shadow-lg p-6">
                <h3 className="text-lg font-bold mb-4 flex items-center space-x-2">
                  <Bitcoin className="w-5 h-5 text-orange-600" />
                  <span>Bitcoin Status</span>
                </h3>
                <div className="space-y-2">
                  <div className="flex justify-between">
                    <span className="text-gray-600">Connected:</span>
                    <span
                      className={`font-semibold ${
                        systemStatus.blockchain.sat.connected
                          ? "text-green-600"
                          : "text-red-600"
                      }`}
                    >
                      {systemStatus.blockchain.sat.connected ? "Yes" : "No"}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-600">Network:</span>
                    <span className="font-semibold">
                      {systemStatus.blockchain.sat.network}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-600">Balance:</span>
                    <span className="font-mono text-sm">
                      {systemStatus.blockchain.sat.balance}
                    </span>
                  </div>
                </div>
              </div>

              <div className="bg-white rounded-xl shadow-lg p-6">
                <h3 className="text-lg font-bold mb-4 flex items-center space-x-2">
                  <Bitcoin className="w-5 h-5 text-purple-600" />
                  <span>Ethereum Status</span>
                </h3>
                <div className="space-y-2">
                  <div className="flex justify-between">
                    <span className="text-gray-600">Connected:</span>
                    <span
                      className={`font-semibold ${
                        systemStatus.blockchain.wei.connected
                          ? "text-green-600"
                          : "text-red-600"
                      }`}
                    >
                      {systemStatus.blockchain.wei.connected ? "Yes" : "No"}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-600">Network:</span>
                    <span className="font-semibold">
                      {systemStatus.blockchain.wei.network}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-600">Block:</span>
                    <span className="font-mono text-sm">
                      {systemStatus.blockchain.wei.block_number}
                    </span>
                  </div>
                </div>
              </div>

              <div className="bg-white rounded-xl shadow-lg p-6">
                <h3 className="text-lg font-bold mb-4 flex items-center space-x-2">
                  <Bitcoin className="w-5 h-5 text-purple-600" />
                  <span>MFD Status</span>
                </h3>
                <div className="space-y-2">
                  <div className="flex justify-between">
                    <span className="text-gray-600">Connected:</span>
                    <span
                      className={`font-semibold ${
                        systemStatus.blockchain.mfd.connected
                          ? "text-green-600"
                          : "text-red-600"
                      }`}
                    >
                      {systemStatus.blockchain.mfd.connected ? "Yes" : "No"}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-600">Network:</span>
                    <span className="font-semibold">
                      {systemStatus.blockchain.mfd.network}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-600">Block:</span>
                    <span className="font-mono text-sm">
                      {systemStatus.blockchain.mfd.chain_size}
                    </span>
                  </div>
                </div>
              </div>
            </div>

            {/* Services Status */}
            <div className="bg-white rounded-xl shadow-lg p-6">
              <h3 className="text-lg font-bold mb-4">Background Services</h3>
              <div className="grid md:grid-cols-3 gap-4">
                {Object.entries(systemStatus.services).map(([key, value]) => (
                  <div
                    key={key}
                    className="border border-gray-200 rounded-lg p-4"
                  >
                    <p className="text-sm text-gray-600 mb-1">
                      {key.replace(/_/g, " ").toUpperCase()}
                    </p>
                    <p
                      className={`font-semibold ${
                        value === "running" ? "text-green-600" : "text-red-600"
                      }`}
                    >
                      {value}
                    </p>
                  </div>
                ))}
              </div>
            </div>

            {/* Pending Deposits */}
            <div className="bg-white rounded-xl shadow-lg p-6">
              <h3 className="text-lg font-bold mb-4">Pending Deposits</h3>
              {pendingDeposits.length === 0 ? (
                <p className="text-center text-gray-500 py-4">
                  No pending deposits
                </p>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b">
                        <th className="text-left py-2">User ID</th>
                        <th className="text-left py-2">Asset</th>
                        <th className="text-left py-2">Amount</th>
                        <th className="text-left py-2">Confirmations</th>
                        <th className="text-left py-2">Status</th>
                        <th className="text-left py-2">Detected</th>
                      </tr>
                    </thead>
                    <tbody>
                      {pendingDeposits.map((dep) => (
                        <tr key={dep.id} className="border-b">
                          <td className="py-2">{dep.user_id}</td>
                          <td className="py-2">{dep.asset}</td>
                          <td className="py-2 font-mono text-xs">
                            {dep.amount}
                          </td>
                          <td className="py-2">{dep.confirmations}</td>
                          <td className="py-2">
                            <span
                              className={`px-2 py-1 rounded text-xs ${
                                dep.status === "credited"
                                  ? "bg-green-100 text-green-700"
                                  : dep.status === "confirmed"
                                  ? "bg-blue-100 text-blue-700"
                                  : "bg-yellow-100 text-yellow-700"
                              }`}
                            >
                              {dep.status}
                            </span>
                          </td>
                          <td className="py-2 text-xs">
                            {format(new Date(dep.detected_at), "MMM dd HH:mm")}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>

            {/* Pending Withdrawals */}
            <div className="bg-white rounded-xl shadow-lg p-6">
              <h3 className="text-lg font-bold mb-4">Pending Withdrawals</h3>
              {pendingWithdrawals.length === 0 ? (
                <p className="text-center text-gray-500 py-4">
                  No pending withdrawals
                </p>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b">
                        <th className="text-left py-2">User ID</th>
                        <th className="text-left py-2">Asset</th>
                        <th className="text-left py-2">Amount</th>
                        <th className="text-left py-2">Fee</th>
                        <th className="text-left py-2">Status</th>
                        <th className="text-left py-2">Requested</th>
                      </tr>
                    </thead>
                    <tbody>
                      {pendingWithdrawals.map((w) => (
                        <tr key={w.id} className="border-b">
                          <td className="py-2">{w.user_id}</td>
                          <td className="py-2">{w.asset}</td>
                          <td className="py-2 font-mono text-xs">{w.amount}</td>
                          <td className="py-2 font-mono text-xs">{w.fee}</td>
                          <td className="py-2">
                            <span
                              className={`px-2 py-1 rounded text-xs ${
                                w.status === "confirmed"
                                  ? "bg-green-100 text-green-700"
                                  : w.status === "broadcast"
                                  ? "bg-blue-100 text-blue-700"
                                  : w.status === "processing"
                                  ? "bg-yellow-100 text-yellow-700"
                                  : "bg-gray-100 text-gray-700"
                              }`}
                            >
                              {w.status}
                            </span>
                          </td>
                          <td className="py-2 text-xs">
                            {format(new Date(w.requested_at), "MMM dd HH:mm")}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        )}

        {/* Admin Wallets Tab */}
        {activeTab === "admin-wallets" && (
          <div className="space-y-6">
            {[btcWallet, ethWallet, mfdWallet].map(
              (w) =>
                w && (
                  <div
                    key={w.asset}
                    className="bg-white rounded-xl shadow-lg p-6"
                  >
                    <h3 className="text-xl font-bold mb-6">
                      {w.asset} System Wallets
                    </h3>

                    <div className="grid md:grid-cols-2 gap-6">
                      {/* Hot Wallet */}
                      <div className="border-2 border-orange-200 rounded-xl p-6 bg-orange-50">
                        <div className="flex justify-between items-start mb-4">
                          <div>
                            <h4 className="text-lg font-semibold text-orange-900">
                              Hot Wallet
                            </h4>
                            <p className="text-sm text-orange-600">
                              Operational funds
                            </p>
                          </div>
                          <button
                            onClick={() =>
                              handleSyncWallet(
                                w.asset as "SAT" | "WEI" | "MFD",
                                "hot"
                              )
                            }
                            className="p-2 bg-orange-100 rounded-lg hover:bg-orange-200 transition-colors"
                          >
                            <RefreshCw className="w-4 h-4 text-orange-600" />
                          </button>
                        </div>
                        <div className="space-y-3">
                          <div>
                            <p className="text-xs text-orange-600 mb-1">
                              Address
                            </p>
                            <p className="font-mono text-xs bg-white p-2 rounded break-all">
                              {w.hot.address}
                            </p>
                          </div>
                          <div>
                            <p className="text-xs text-orange-600 mb-1">
                              Balance
                            </p>
                            <p className="text-2xl font-bold text-orange-900">
                              {formatBalance(w.hot.balance, w.asset)} {w.asset}
                            </p>
                          </div>
                        </div>
                      </div>

                      {/* Cold Wallet */}
                      <div className="border-2 border-blue-200 rounded-xl p-6 bg-blue-50">
                        <div className="flex justify-between items-start mb-4">
                          <div>
                            <h4 className="text-lg font-semibold text-blue-900">
                              Cold Wallet
                            </h4>
                            <p className="text-sm text-blue-600">
                              Secure storage
                            </p>
                          </div>
                          <button
                            onClick={() =>
                              handleSyncWallet(
                                w.asset as "SAT" | "WEI" | "MFD",
                                "cold"
                              )
                            }
                            className="p-2 bg-blue-100 rounded-lg hover:bg-blue-200 transition-colors"
                          >
                            <RefreshCw className="w-4 h-4 text-blue-600" />
                          </button>
                        </div>
                        <div className="space-y-3">
                          <div>
                            <p className="text-xs text-blue-600 mb-1">
                              Address
                            </p>
                            <p className="font-mono text-xs bg-white p-2 rounded break-all">
                              {w.cold.address}
                            </p>
                          </div>
                          <div>
                            <p className="text-xs text-blue-600 mb-1">
                              Balance
                            </p>
                            <p className="text-2xl font-bold text-blue-900">
                              {formatBalance(w.cold.balance, w.asset)} {w.asset}
                            </p>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                )
            )}
          </div>
        )}

        {/* Admin Operations Tab */}
        {activeTab === "admin-operations" && (
          <div className="bg-white rounded-xl shadow-lg p-6">
            <h3 className="text-xl font-bold mb-6">Wallet Operations</h3>

            <div className="max-w-md">
              <button
                onClick={() => setShowTransfer(true)}
                className="w-full bg-gradient-to-r from-purple-600 to-indigo-600 text-white py-4 rounded-lg font-semibold hover:from-purple-700 hover:to-indigo-700 transition-colors flex items-center justify-center space-x-2"
              >
                <TrendingUp className="w-5 h-5" />
                <span>Transfer Between Wallets</span>
              </button>

              <div className="mt-6 p-4 bg-blue-50 border border-blue-200 rounded-lg">
                <h4 className="font-semibold text-blue-900 mb-2">
                  Hot ↔ Cold Transfers
                </h4>
                <p className="text-sm text-blue-700">
                  Move funds between hot and cold wallets for security
                  management. Hot wallet for operations, cold wallet for secure
                  long-term storage.
                </p>
              </div>
            </div>
          </div>
        )}

        {/* Admin Reconciliation Tab */}
        {activeTab === "admin-reconciliation" && (
          <div className="space-y-6">
            {/* Header with Run Button */}
            <div className="bg-white rounded-xl shadow-lg p-6">
              <div className="flex justify-between items-center mb-4">
                <div>
                  <h3 className="text-2xl font-bold mb-2">
                    System Reconciliation
                  </h3>
                  <p className="text-gray-600">
                    Automatic integrity checks run every 5 minutes
                  </p>
                </div>
                <button
                  onClick={handleRunReconciliation}
                  disabled={runningReconciliation}
                  className="bg-gradient-to-r from-green-600 to-emerald-600 text-white px-6 py-3 rounded-lg font-semibold hover:from-green-700 hover:to-emerald-700 transition-colors disabled:opacity-50 flex items-center space-x-2"
                >
                  {runningReconciliation ? (
                    <>
                      <RefreshCw className="w-5 h-5 animate-spin" />
                      <span>Running...</span>
                    </>
                  ) : (
                    <>
                      <CheckCircle2 className="w-5 h-5" />
                      <span>Run Now</span>
                    </>
                  )}
                </button>
              </div>

              {/* Latest Run Summary */}
              {selectedRun && (
                <div className="grid md:grid-cols-4 gap-4 mt-6">
                  <div className="bg-gray-50 p-4 rounded-lg">
                    <p className="text-sm text-gray-600 mb-1">Status</p>
                    <p
                      className={`text-2xl font-bold ${
                        selectedRun.Status === "completed"
                          ? "text-green-600"
                          : selectedRun.Status === "running"
                          ? "text-blue-600"
                          : "text-red-600"
                      }`}
                    >
                      {selectedRun.Status.toUpperCase()}
                    </p>
                  </div>
                  <div className="bg-green-50 p-4 rounded-lg">
                    <p className="text-sm text-green-600 mb-1">Passed</p>
                    <p className="text-2xl font-bold text-green-700">
                      {selectedRun.PassedChecks}/{selectedRun.TotalChecks}
                    </p>
                  </div>
                  <div className="bg-red-50 p-4 rounded-lg">
                    <p className="text-sm text-red-600 mb-1">Failed</p>
                    <p className="text-2xl font-bold text-red-700">
                      {selectedRun.FailedChecks}
                    </p>
                  </div>
                  <div className="bg-blue-50 p-4 rounded-lg">
                    <p className="text-sm text-blue-600 mb-1">Duration</p>
                    <p className="text-2xl font-bold text-blue-700">
                      {selectedRun.DurationMs || 0}ms
                    </p>
                  </div>
                </div>
              )}
            </div>

            {/* Issues */}
            {reconciliationIssues.length > 0 && (
              <div className="bg-white rounded-xl shadow-lg p-6">
                <h3 className="text-lg font-bold mb-4 flex items-center space-x-2">
                  <AlertTriangle className="w-5 h-5 text-red-600" />
                  <span>Issues Found ({reconciliationIssues.length})</span>
                </h3>
                <div className="space-y-3">
                  {reconciliationIssues.map((issue) => (
                    <div
                      key={issue.ID}
                      className={`border-l-4 p-4 rounded ${
                        issue.Severity === "critical"
                          ? "border-red-500 bg-red-50"
                          : issue.Severity === "warning"
                          ? "border-yellow-500 bg-yellow-50"
                          : "border-blue-500 bg-blue-50"
                      }`}
                    >
                      <div className="flex justify-between items-start mb-2">
                        <span
                          className={`px-2 py-1 rounded text-xs font-semibold ${
                            issue.Severity === "critical"
                              ? "bg-red-200 text-red-800"
                              : issue.Severity === "warning"
                              ? "bg-yellow-200 text-yellow-800"
                              : "bg-blue-200 text-blue-800"
                          }`}
                        >
                          {issue.Severity.toUpperCase()}
                        </span>
                        <span className="text-xs text-gray-500">
                          {format(
                            new Date(issue.DetectedAt),
                            "MMM dd, HH:mm:ss"
                          )}
                        </span>
                      </div>
                      <p className="text-sm font-medium text-gray-900 mb-1">
                        {issue.Description}
                      </p>
                      {issue.Difference && (
                        <p className="text-xs text-gray-600">
                          Difference: {issue.Difference}
                        </p>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            )}

            {/* No Issues */}
            {reconciliationIssues.length === 0 && selectedRun && (
              <div className="bg-white rounded-xl shadow-lg p-6">
                <div className="text-center py-8">
                  <CheckCircle2 className="w-16 h-16 text-green-600 mx-auto mb-4" />
                  <h3 className="text-xl font-bold text-green-900 mb-2">
                    All Checks Passed!
                  </h3>
                  <p className="text-gray-600">
                    System integrity verified. No issues found.
                  </p>
                </div>
              </div>
            )}

            {/* Recent Runs */}
            <div className="bg-white rounded-xl shadow-lg p-6">
              <h3 className="text-lg font-bold mb-4">
                Recent Reconciliation Runs
              </h3>
              <div className="space-y-2">
                {reconciliationRuns.length === 0 ? (
                  <p className="text-center text-gray-500 py-4">
                    No reconciliation runs yet
                  </p>
                ) : (
                  reconciliationRuns.map((run) => (
                    <div
                      key={run.ID}
                      onClick={() => handleViewRunDetails(run)}
                      className={`border rounded-lg p-4 cursor-pointer transition-all hover:shadow-md ${
                        selectedRun?.ID === run.ID
                          ? "border-purple-500 bg-purple-50"
                          : "border-gray-200"
                      }`}
                    >
                      <div className="flex justify-between items-center">
                        <div className="flex items-center space-x-4">
                          <div>
                            {run.FailedChecks === 0 ? (
                              <CheckCircle2 className="w-6 h-6 text-green-600" />
                            ) : (
                              <XCircle className="w-6 h-6 text-red-600" />
                            )}
                          </div>
                          <div>
                            <p className="font-semibold">Run #{run.ID}</p>
                            <p className="text-sm text-gray-600">
                              {format(
                                new Date(run.StartedAt),
                                "MMM dd, yyyy HH:mm:ss"
                              )}
                            </p>
                          </div>
                        </div>
                        <div className="text-right">
                          <p className="text-sm font-semibold">
                            <span className="text-green-600">
                              {run.PassedChecks}
                            </span>{" "}
                            / {run.TotalChecks}
                          </p>
                          <p className="text-xs text-gray-500">
                            {run.DurationMs}ms
                          </p>
                        </div>
                      </div>
                    </div>
                  ))
                )}
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Deposit Modal */}
      {showDeposit && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-xl shadow-2xl max-w-md w-full p-6">
            <div className="flex justify-between items-center mb-6">
              <h3 className="text-xl font-bold">Deposit {selectedAsset}</h3>
              <button
                onClick={() => setShowDeposit(false)}
                className="text-gray-500 hover:text-gray-700"
              >
                ✕
              </button>
            </div>
            <div className="space-y-4">
              <div className="bg-gray-50 p-4 rounded-lg flex justify-center">
                <QRCodeSVG value={depositAddress} size={200} />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Your Deposit Address
                </label>
                <div className="flex space-x-2">
                  <input
                    type="text"
                    value={depositAddress}
                    readOnly
                    className="flex-1 px-3 py-2 border border-gray-300 rounded-lg bg-gray-50 text-sm font-mono"
                  />
                  <button
                    onClick={copyAddress}
                    className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors"
                  >
                    {copied ? (
                      <Check className="w-4 h-4" />
                    ) : (
                      <Copy className="w-4 h-4" />
                    )}
                  </button>
                </div>
              </div>
              <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-3">
                <p className="text-xs text-yellow-800">
                  <strong>Note:</strong> Send only {selectedAsset} to this
                  address. Funds will be credited after{" "}
                  {selectedAsset === "SAT"
                    ? "6"
                    : selectedAsset === "WEI"
                    ? "12"
                    : "1"}{" "}
                  confirmations.
                </p>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Withdraw Modal */}
      {showWithdraw && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-xl shadow-2xl max-w-md w-full p-6">
            <div className="flex justify-between items-center mb-6">
              <h3 className="text-xl font-bold">Withdraw {selectedAsset}</h3>
              <button
                onClick={() => setShowWithdraw(false)}
                className="text-gray-500 hover:text-gray-700"
              >
                ✕
              </button>
            </div>
            <form onSubmit={handleWithdraw} className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Destination Address
                </label>
                <input
                  type="text"
                  value={withdrawAddress}
                  onChange={(e) => setWithdrawAddress(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                  placeholder={
                    selectedAsset === "SAT"
                      ? "bc1q..."
                      : selectedAsset === "WEI"
                      ? "0x..."
                      : "0x..."
                  }
                  required
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Amount ({selectedAsset})
                </label>
                <input
                  type="number"
                  step="any"
                  value={withdrawAmount}
                  onChange={(e) => setWithdrawAmount(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                  placeholder="0.01"
                  required
                />
              </div>
              <div className="bg-blue-50 border border-blue-200 rounded-lg p-3">
                <p className="text-xs text-blue-800">
                  Network fees will be estimated and deducted from your balance.
                </p>
              </div>
              <button
                type="submit"
                className="w-full bg-red-600 text-white py-3 rounded-lg font-semibold hover:bg-red-700 transition-colors"
              >
                Confirm Withdrawal
              </button>
            </form>
          </div>
        </div>
      )}

      {/* Send Modal */}
      {showSend && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-xl shadow-2xl max-w-md w-full p-6">
            <div className="flex justify-between items-center mb-6">
              <h3 className="text-xl font-bold">Send {sendAsset}</h3>
              <button
                onClick={() => setShowSend(false)}
                className="text-gray-500 hover:text-gray-700"
              >
                ✕
              </button>
            </div>
            <form onSubmit={handleSend} className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Recipient User ID
                </label>
                <input
                  type="number"
                  value={sendToUserId}
                  onChange={(e) => setSendToUserId(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                  placeholder="123"
                  required
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Amount ({sendAsset})
                </label>
                <input
                  type="number"
                  step="any"
                  value={sendAmount}
                  onChange={(e) => setSendAmount(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
                  placeholder="0.01"
                  required
                />
              </div>
              <div className="bg-green-50 border border-green-200 rounded-lg p-3">
                <p className="text-xs text-green-800">
                  <strong>Instant transfer</strong> - No network fees for
                  internal transfers!
                </p>
              </div>
              <button
                type="submit"
                className="w-full bg-blue-600 text-white py-3 rounded-lg font-semibold hover:bg-blue-700 transition-colors"
              >
                Send {sendAsset}
              </button>
            </form>
          </div>
        </div>
      )}

      {/* Swap Modal */}
      {showSwap && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-xl shadow-2xl max-w-md w-full p-6">
            {/* Header */}
            <div className="flex justify-between items-center mb-6">
              <h3 className="text-xl font-bold">
                Swap {swapFromAsset} → {swapToAsset}
              </h3>
              <button
                onClick={() => setShowSwap(false)}
                className="text-gray-500 hover:text-gray-700"
              >
                ✕
              </button>
            </div>

            <form onSubmit={handleSwap} className="space-y-5">
              {/* From Asset */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  From
                </label>
                <div className="flex space-x-2">
                  <select
                    value={swapFromAsset}
                    onChange={(e) => {
                      const from = e.target.value as "SAT" | "WEI" | "MFD";
                      setSwapFromAsset(from);

                      const assets: Array<"SAT" | "WEI" | "MFD"> = [
                        "SAT",
                        "WEI",
                        "MFD",
                      ];
                      setSwapToAsset(assets.find((a) => a !== from)!);
                      setSwapFromAmount("");
                      setSwapQuote(null);
                    }}
                    className="w-28 px-3 py-2 border border-gray-300 rounded-lg bg-gray-50"
                  >
                    <option value="SAT">SAT</option>
                    <option value="WEI">WEI</option>
                    <option value="MFD">MFD</option>
                  </select>

                  <input
                    type="number"
                    step="any"
                    value={swapFromAmount}
                    onChange={(e) => {
                      setSwapFromAmount(e.target.value);
                      fetchSwapQuote(
                        swapFromAsset,
                        swapToAsset,
                        e.target.value
                      );
                    }}
                    className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-purple-500"
                    placeholder="0.00"
                    required
                  />
                </div>
              </div>

              {/* To Asset */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  To
                </label>
                <select
                  value={swapToAsset}
                  onChange={(e) => {
                    setSwapToAsset(e.target.value as "SAT" | "WEI" | "MFD");
                    setSwapQuote(null);
                    if (swapFromAmount) {
                      fetchSwapQuote(
                        swapFromAsset,
                        e.target.value,
                        swapFromAmount
                      );
                    }
                  }}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg bg-gray-50"
                >
                  {["SAT", "WEI", "MFD"]
                    .filter((a) => a !== swapFromAsset)
                    .map((asset) => (
                      <option key={asset} value={asset}>
                        {asset}
                      </option>
                    ))}
                </select>
              </div>

              {/* Quote */}
              <div className="bg-gray-50 border border-gray-200 rounded-lg p-4">
                {loadingQuote ? (
                  <div className="flex items-center space-x-2 text-sm text-gray-600">
                    <RefreshCw className="w-4 h-4 animate-spin" />
                    <span>Fetching best rate…</span>
                  </div>
                ) : swapQuote ? (
                  <div className="space-y-1 text-sm">
                    <div className="flex justify-between">
                      <span className="text-gray-600">You receive</span>
                      <span className="font-semibold">
                        {swapQuote.to_amount} {swapToAsset}
                      </span>
                    </div>
                    <div className="flex justify-between text-xs text-gray-500">
                      <span>Rate</span>
                      <span>
                        1 {swapFromAsset} ≈ {swapQuote.rate} {swapToAsset}, 5%
                        Swap Fee
                      </span>
                    </div>
                  </div>
                ) : (
                  <p className="text-sm text-gray-500">
                    Enter an amount to see the rate
                  </p>
                )}
              </div>

              {/* Warning */}
              <div className="bg-purple-50 border border-purple-200 rounded-lg p-3">
                <p className="text-xs text-purple-800">
                  Rates are locked at execution time. Slippage protection is
                  applied automatically.
                </p>
              </div>

              {/* Submit */}
              <button
                type="submit"
                disabled={!swapQuote}
                className="w-full bg-gradient-to-r from-purple-600 to-indigo-600 text-white py-3 rounded-lg font-semibold hover:from-purple-700 hover:to-indigo-700 transition-colors disabled:opacity-50"
              >
                Confirm Swap
              </button>
            </form>
          </div>
        </div>
      )}

      {/* Admin Transfer Modal */}
      {showTransfer && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center p-4 z-50">
          <div className="bg-white rounded-xl shadow-2xl max-w-md w-full p-6">
            <div className="flex justify-between items-center mb-6">
              <h3 className="text-xl font-bold">Wallet Transfer</h3>
              <button
                onClick={() => setShowTransfer(false)}
                className="text-gray-500 hover:text-gray-700"
              >
                ✕
              </button>
            </div>
            <form onSubmit={handleAdminTransfer} className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Asset
                </label>
                <div className="grid grid-cols-2 gap-2">
                  <button
                    type="button"
                    onClick={() => setTransferAsset("SAT")}
                    className={`py-2 rounded-lg font-semibold transition-colors ${
                      transferAsset === "SAT"
                        ? "bg-orange-600 text-white"
                        : "bg-gray-100 text-gray-700 hover:bg-gray-200"
                    }`}
                  >
                    SAT
                  </button>
                  <button
                    type="button"
                    onClick={() => setTransferAsset("WEI")}
                    className={`py-2 rounded-lg font-semibold transition-colors ${
                      transferAsset === "WEI"
                        ? "bg-purple-600 text-white"
                        : "bg-gray-100 text-gray-700 hover:bg-gray-200"
                    }`}
                  >
                    WEI
                  </button>
                  <button
                    type="button"
                    onClick={() => setTransferAsset("MFD")}
                    className={`py-2 rounded-lg font-semibold transition-colors ${
                      transferAsset === "MFD"
                        ? "bg-green-600 text-white"
                        : "bg-gray-100 text-gray-700 hover:bg-gray-200"
                    }`}
                  >
                    MFD
                  </button>
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Direction
                </label>
                <div className="grid grid-cols-2 gap-2">
                  <button
                    type="button"
                    onClick={() => setTransferDirection("to-cold")}
                    className={`py-2 rounded-lg font-semibold transition-colors ${
                      transferDirection === "to-cold"
                        ? "bg-blue-600 text-white"
                        : "bg-gray-100 text-gray-700 hover:bg-gray-200"
                    }`}
                  >
                    Hot → Cold
                  </button>
                  <button
                    type="button"
                    onClick={() => setTransferDirection("to-hot")}
                    className={`py-2 rounded-lg font-semibold transition-colors ${
                      transferDirection === "to-hot"
                        ? "bg-orange-600 text-white"
                        : "bg-gray-100 text-gray-700 hover:bg-gray-200"
                    }`}
                  >
                    Cold → Hot
                  </button>
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Amount ({transferAsset})
                </label>
                <input
                  type="number"
                  step="any"
                  value={transferAmount}
                  onChange={(e) => setTransferAmount(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-purple-500"
                  placeholder="1.0"
                  required
                />
              </div>

              <div className="bg-purple-50 border border-purple-200 rounded-lg p-3">
                <p className="text-xs text-purple-800">
                  This will create a blockchain transaction. Wait for
                  confirmations before funds are available.
                </p>
              </div>

              <button
                type="submit"
                className="w-full bg-gradient-to-r from-purple-600 to-indigo-600 text-white py-3 rounded-lg font-semibold hover:from-purple-700 hover:to-indigo-700 transition-colors"
              >
                Initiate Transfer
              </button>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
