import { FormEvent, useMemo, useState } from "react";
import { getSummary, getTransactions, syncWallet, Transaction, WalletSummary } from "./lib/api";
import { CountUpStat, ShinyText, SplitHeadline, SpotlightCard } from "./components/ReactBits";
import "./styles.css";

const defaultWallet = "0x742d35cc6634c0532925a3b844bc454e4438f44e";

export default function App() {
  const [wallet, setWallet] = useState(defaultWallet);
  const [summary, setSummary] = useState<WalletSummary | null>(null);
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [status, setStatus] = useState("Ready to sync mock or Etherscan wallet activity.");
  const [isLoading, setIsLoading] = useState(false);

  async function handleSync(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsLoading(true);
    setStatus("Syncing wallet activity...");

    try {
      const result = await syncWallet(wallet);
      const [nextSummary, nextTransactions] = await Promise.all([
        getSummary(result.address, result.chain),
        getTransactions(result.address, result.chain)
      ]);

      setSummary(nextSummary);
      setTransactions(nextTransactions);
      setStatus(`Synced ${result.stored} transfers from ${result.chain}.`);
    } catch (error) {
      setStatus(error instanceof Error ? error.message : "Sync failed.");
    } finally {
      setIsLoading(false);
    }
  }

  const latestLabel = useMemo(() => {
    if (!summary?.lastSeenAt) return "No indexed activity yet";
    return new Intl.DateTimeFormat(undefined, {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit"
    }).format(new Date(summary.lastSeenAt));
  }, [summary]);

  return (
    <main className="app-shell">
      <section className="hero">
        <div className="hero-copy">
          <p className="eyebrow">
            <ShinyText>Go backend + Web3 data indexer</ShinyText>
          </p>
          <SplitHeadline text="Wallet activity, indexed for product teams." />
          <p className="lead">
            A React dashboard for the Go Chain Activity Indexer. Sync wallet transfers, inspect normalized
            blockchain data, and expose the backend work behind crypto products.
          </p>
        </div>

        <SpotlightCard className="sync-panel">
          <form onSubmit={handleSync}>
            <label htmlFor="wallet">Wallet address</label>
            <div className="input-row">
              <input
                id="wallet"
                value={wallet}
                onChange={(event) => setWallet(event.target.value)}
                placeholder="0x..."
              />
              <button disabled={isLoading} type="submit">
                {isLoading ? "Syncing" : "Sync"}
              </button>
            </div>
          </form>
          <p className="status-line">{status}</p>
        </SpotlightCard>
      </section>

      <section className="stats-grid">
        <SpotlightCard>
          <CountUpStat value={summary?.total ?? 0} label="Indexed transfers" />
        </SpotlightCard>
        <SpotlightCard>
          <CountUpStat value={summary?.incoming ?? 0} label="Incoming" />
        </SpotlightCard>
        <SpotlightCard>
          <CountUpStat value={summary?.outgoing ?? 0} label="Outgoing" />
        </SpotlightCard>
        <SpotlightCard>
          <div className="count-up-stat">
            <strong>{latestLabel}</strong>
            <span>Latest activity</span>
          </div>
        </SpotlightCard>
      </section>

      <section className="content-grid">
        <SpotlightCard className="table-card">
          <div className="section-heading">
            <p className="eyebrow">Normalized transactions</p>
            <h2>Backend data shaped for dashboards.</h2>
          </div>

          <div className="transaction-list">
            {transactions.length === 0 ? (
              <div className="empty-state">Sync a wallet to load mock data or live Etherscan activity.</div>
            ) : (
              transactions.map((transaction) => <TransactionRow key={`${transaction.hash}-${transaction.kind}`} transaction={transaction} />)
            )}
          </div>
        </SpotlightCard>

        <SpotlightCard className="architecture-card">
          <p className="eyebrow">System flow</p>
          <h2>React UI -&gt; Go API -&gt; Provider -&gt; Store</h2>
          <ol>
            <li>React submits a wallet address to the Go sync endpoint.</li>
            <li>Go fetches native and token transfers from mock data or Etherscan.</li>
            <li>The service normalizes hash, block, address, direction, and token fields.</li>
            <li>The file store upserts transactions and the dashboard reads the summary.</li>
          </ol>
        </SpotlightCard>
      </section>
    </main>
  );
}

function TransactionRow({ transaction }: { transaction: Transaction }) {
  return (
    <article className="transaction-row">
      <div>
        <div className="hash-line">{shortHash(transaction.hash)}</div>
        <p>
          {transaction.kind === "token" ? transaction.tokenSymbol ?? "TOKEN" : "Native"} transfer · block{" "}
          {transaction.blockNumber.toLocaleString()}
        </p>
      </div>
      <span data-direction={transaction.direction}>{transaction.direction}</span>
    </article>
  );
}

function shortHash(hash: string) {
  if (hash.length <= 16) return hash;
  return `${hash.slice(0, 10)}...${hash.slice(-6)}`;
}
