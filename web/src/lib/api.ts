export type Direction = "in" | "out" | "unknown";
export type TransferKind = "native" | "token";

export type Transaction = {
  hash: string;
  chain: string;
  wallet: string;
  from: string;
  to: string;
  valueWei: string;
  tokenSymbol?: string;
  tokenName?: string;
  contract?: string;
  blockNumber: number;
  timestamp: string;
  direction: Direction;
  kind: TransferKind;
};

export type WalletSummary = {
  wallet: string;
  chain: string;
  total: number;
  incoming: number;
  outgoing: number;
  nativeTransfers: number;
  tokenTransfers: number;
  lastSeenAt?: string;
};

export type SyncResult = {
  address: string;
  chain: string;
  stored: number;
  nativeFetched: number;
  tokenFetched: number;
};

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

export async function syncWallet(address: string, chain = "ethereum", limit = 10): Promise<SyncResult> {
  const response = await fetch(`${API_BASE_URL}/api/v1/sync`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    },
    body: JSON.stringify({ address, chain, limit })
  });

  return parseJSON<SyncResult>(response);
}

export async function getSummary(address: string, chain = "ethereum"): Promise<WalletSummary> {
  const response = await fetch(`${API_BASE_URL}/api/v1/wallets/${address}/summary?chain=${chain}`);
  return parseJSON<WalletSummary>(response);
}

export async function getTransactions(address: string, chain = "ethereum", limit = 20): Promise<Transaction[]> {
  const params = new URLSearchParams({ chain, limit: String(limit) });
  const response = await fetch(`${API_BASE_URL}/api/v1/wallets/${address}/transactions?${params}`);
  return parseJSON<Transaction[]>(response);
}

async function parseJSON<T>(response: Response): Promise<T> {
  const payload = await response.json();
  if (!response.ok) {
    throw new Error(payload.error ?? "Request failed");
  }
  return payload as T;
}
