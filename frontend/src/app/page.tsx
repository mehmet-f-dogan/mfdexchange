"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { auth } from "@/lib/api";
import { Bitcoin, TrendingUp, Shield, Zap } from "lucide-react";

export default function Home() {
  const router = useRouter();
  const [isLogin, setIsLogin] = useState(true);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [registerAsAdmin, setRegisterAsAdmin] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);

    try {
      if (isLogin) {
        const loginresp = await auth.login(email, password);
        document.cookie = `admin=${loginresp.role == "ADMIN"}; path=/`;
        router.push("/dashboard");
      } else {
        const registerresp = await auth.register(
          email,
          password,
          registerAsAdmin
        );
        document.cookie = `admin=${registerresp.role == "ADMIN"}; path=/`;
        router.push("/dashboard");
      }
    } catch (err: any) {
      setError(err.response?.data?.error || "An error occurred");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex flex-col">
      {/* Header */}
      <header className="absolute top-0 left-0 right-0 z-10">
        <div className="container mx-auto px-6 py-6 flex justify-between items-center">
          <div className="flex items-center space-x-2">
            <div className="bg-gradient-to-r from-blue-600 to-indigo-600 p-2 rounded-lg">
              <Bitcoin className="w-6 h-6 text-white" />
            </div>
            <span className="text-2xl font-bold bg-gradient-to-r from-blue-600 to-indigo-600 bg-clip-text text-transparent">
              mfdexchange
            </span>
          </div>
        </div>
      </header>

      <div className="flex-1 flex items-center justify-center px-4">
        <div className="w-full max-w-6xl grid md:grid-cols-2 gap-12 items-center">
          {/* Left side - Features */}
          <div className="space-y-8 animate-fade-in">
            <div>
              <h1 className="text-5xl font-bold mb-4 py-4 bg-gradient-to-r from-blue-600 to-indigo-600 bg-clip-text text-transparent">
                Professional Cryptocurrency Exchange
              </h1>
              <p className="text-xl text-gray-600">
                Trade Bitcoin and Ethereum with enterprise-grade security and
                instant settlements
              </p>
            </div>

            <div className="grid grid-cols-2 gap-6">
              <div className="space-y-2">
                <div className="bg-blue-100 w-12 h-12 rounded-lg flex items-center justify-center">
                  <TrendingUp className="w-6 h-6 text-blue-600" />
                </div>
                <h3 className="font-semibold">Instant Transfers</h3>
                <p className="text-sm text-gray-600">
                  Lightning-fast internal transfers between users
                </p>
              </div>

              <div className="space-y-2">
                <div className="bg-green-100 w-12 h-12 rounded-lg flex items-center justify-center">
                  <Shield className="w-6 h-6 text-green-600" />
                </div>
                <h3 className="font-semibold">Secure Wallets</h3>
                <p className="text-sm text-gray-600">
                  Hot & cold storage with multi-layer security
                </p>
              </div>

              <div className="space-y-2">
                <div className="bg-purple-100 w-12 h-12 rounded-lg flex items-center justify-center">
                  <Zap className="w-6 h-6 text-purple-600" />
                </div>
                <h3 className="font-semibold">Low Fees</h3>
                <p className="text-sm text-gray-600">
                  Competitive rates with transparent pricing
                </p>
              </div>

              <div className="space-y-2">
                <div className="bg-orange-100 w-12 h-12 rounded-lg flex items-center justify-center">
                  <Bitcoin className="w-6 h-6 text-orange-600" />
                </div>
                <h3 className="font-semibold">BTC & ETH & MFD</h3>
                <p className="text-sm text-gray-600">
                  Support for major cryptocurrencies
                </p>
              </div>
            </div>
          </div>

          {/* Right side - Auth Form */}
          <div className="bg-white rounded-2xl shadow-2xl p-8 animate-slide-up">
            <div className="mb-8">
              <h2 className="text-3xl font-bold mb-2">
                {isLogin ? "Welcome Back" : "Create Account"}
              </h2>
              <p className="text-gray-600">
                {isLogin
                  ? "Sign in to manage your crypto"
                  : "Start your crypto journey today"}
              </p>
            </div>

            {error && (
              <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-red-600 text-sm">
                {error}
              </div>
            )}

            <form onSubmit={handleSubmit} className="space-y-4">
              <div>
                <label
                  htmlFor="email"
                  className="block text-sm font-medium text-gray-700 mb-1"
                >
                  Email Address
                </label>
                <input
                  id="email"
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
                  placeholder="you@example.com"
                  required
                />
              </div>

              <div>
                <label
                  htmlFor="password"
                  className="block text-sm font-medium text-gray-700 mb-1"
                >
                  Password
                </label>
                <input
                  id="password"
                  type="password"
                  minLength={6}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="w-full px-4 py-3 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all"
                  placeholder="••••••••"
                  required
                />
              </div>

              <div className="flex items-center space-x-2 py-2">
                {!isLogin ? (
                  <>
                    <input
                      id="admin-mode"
                      type="checkbox"
                      checked={registerAsAdmin}
                      onChange={(e) => setRegisterAsAdmin(e.target.checked)}
                      className="w-4 h-4 text-purple-600 border-gray-300 rounded focus:ring-purple-500"
                    />
                    <label
                      htmlFor="admin-mode"
                      className="text-sm text-gray-700 cursor-pointer"
                    >
                      <span className="font-medium">Register as Admin</span>
                    </label>
                  </>
                ) : (
                  <></>
                )}
              </div>

              <button
                type="submit"
                disabled={loading}
                className="w-full bg-gradient-to-r from-blue-600 to-indigo-600 text-white py-3 rounded-lg font-semibold hover:from-blue-700 hover:to-indigo-700 transition-all disabled:opacity-50 disabled:cursor-not-allowed shadow-lg"
              >
                {loading
                  ? "Processing..."
                  : isLogin
                  ? "Sign In"
                  : "Create Account"}
              </button>
            </form>

            <div className="mt-6 text-center">
              <button
                onClick={() => {
                  setIsLogin(!isLogin);
                  setError("");
                }}
                className="text-blue-600 hover:text-blue-700 font-medium"
              >
                {isLogin
                  ? "Don't have an account? Sign up"
                  : "Already have an account? Sign in"}
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Footer */}
      <footer className="py-6 text-center text-sm text-gray-500">
        <p>
          Built by{" "}
          <span className="text-blue-600 hover:underline hover:underline-offset-2">
            <a href="https://github.com/mehmet-f-dogan">mehmet</a>
          </span>{" "}
          with Next.js, Go, PostgreSQL, Bitcoin & Ethereum
        </p>
      </footer>
    </div>
  );
}
