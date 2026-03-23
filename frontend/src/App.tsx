import { useCallback, useEffect, useMemo, useState } from "react";
import {
  AddAccount,
  ChooseRiotClientPath,
  GetAllAccounts,
  GetShowLogsPanel,
  GetRiotClientPath,
  RemoveAccount,
  SaveRiotClientPath,
  SaveShowLogsPanel,
  StartV1,
} from "../wailsjs/go/main/App";
import { WindowSetMinSize, WindowSetSize } from "../wailsjs/runtime/runtime";
import { main } from "../wailsjs/go/models";
import { AccountList } from "./components/AccountList";
import { AddAccountModal } from "./components/AddAccountModal";
import { LogViewer } from "./components/LogViewer";
import { SettingsModal } from "./components/SettingsModal";
import { Button } from "./components/ui";
import { useBackendLogs } from "./hooks/useBackendLogs";
import { Account, toAccount } from "./types/accounts";

const EXPANDED_WINDOW_SIZE = { width: 1120, height: 760, minWidth: 960 };
const COMPACT_WINDOW_SIZE = { width: 500, height: 760, minWidth: 460 };

function App() {
  const [statusText, setStatusText] = useState("Ready");
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [showAddModal, setShowAddModal] = useState(false);
  const [showSettingsModal, setShowSettingsModal] = useState(false);
  const [isLoadingAccounts, setIsLoadingAccounts] = useState(true);
  const [isLoadingSettings, setIsLoadingSettings] = useState(true);
  const [isLaunching, setIsLaunching] = useState(false);
  const [riotClientPath, setRiotClientPath] = useState("");
  const [showLogsPanel, setShowLogsPanel] = useState(false);

  const { logs, clearLogs, hasErrors } = useBackendLogs();

  const loadAccounts = useCallback(async () => {
    setIsLoadingAccounts(true);
    try {
      const result = await GetAllAccounts();
      if (!Array.isArray(result)) {
        setAccounts([]);
        return;
      }

      const normalized = result
        .map((account) => toAccount(account as Record<string, unknown>))
        .filter((account): account is Account => account !== null);

      setAccounts(normalized);
    } catch {
      setStatusText("Failed to load accounts");
      setAccounts([]);
    } finally {
      setIsLoadingAccounts(false);
    }
  }, []);

  const loadSettings = useCallback(async () => {
    setIsLoadingSettings(true);
    try {
      const [pathResult, showLogsResult] = await Promise.all([
        GetRiotClientPath(),
        GetShowLogsPanel(),
      ]);

      setRiotClientPath(typeof pathResult === "string" ? pathResult : "");
      setShowLogsPanel(Boolean(showLogsResult));
    } catch {
      setRiotClientPath("");
      setShowLogsPanel(false);
    } finally {
      setIsLoadingSettings(false);
    }
  }, []);

  useEffect(() => {
    void loadAccounts();
    void loadSettings();
  }, [loadAccounts, loadSettings]);

  useEffect(() => {
    if (isLoadingSettings) {
      return;
    }

    const windowSize = showLogsPanel
      ? EXPANDED_WINDOW_SIZE
      : COMPACT_WINDOW_SIZE;
    WindowSetMinSize(windowSize.minWidth, 620);
    WindowSetSize(windowSize.width, windowSize.height);
  }, [isLoadingSettings, showLogsPanel]);

  const selectedAccount = useMemo(
    () => accounts.find((account) => account.id === selectedId) ?? null,
    [accounts, selectedId],
  );

  const requiresRiotPathSetup =
    !isLoadingSettings && riotClientPath.trim().length === 0;

  const handleSaveAccount = useCallback(
    async (username: string, password: string, notes: string) => {
      try {
        await AddAccount(username, password, notes);
        setStatusText(`Saved account '${username}'`);
        setShowAddModal(false);
        await loadAccounts();
      } catch (error) {
        setStatusText(`Failed to save account: ${String(error)}`);
      }
    },
    [loadAccounts],
  );

  const handleDelete = useCallback(
    async (id: number) => {
      try {
        await RemoveAccount(id);
        setAccounts((prev) => prev.filter((item) => item.id !== id));
        if (selectedId === id) setSelectedId(null);
        setStatusText("Account deleted");
      } catch {
        setStatusText("Failed to delete account");
      }
    },
    [selectedId],
  );

  const handleStart = useCallback(async () => {
    if (!selectedAccount) {
      setStatusText("Select an account first");
      return;
    }

    const options: main.V1Options = {
      GridSize: 30,
      BetweenClickMs: 1500,
      Click1: "25,3",
      Click2: "21,12",
      LoginUserCell: "2,10",
      LoginPassCell: "2,12",
      LoginButtonCell: "4,25",
      AccountUsername: selectedAccount.username,
      AccountPassword: selectedAccount.password,
    };

    setIsLaunching(true);
    try {
      if (!riotClientPath) {
        setStatusText("Set Riot client path in Settings before launching");
        return;
      }

      const message = await StartV1(options);
      setStatusText(message);
    } catch (error) {
      setStatusText(String(error));
    } finally {
      setIsLaunching(false);
    }
  }, [riotClientPath, selectedAccount]);

  const handleBrowseRiotClientPath = useCallback(async () => {
    try {
      const chosenPath = await ChooseRiotClientPath();
      return chosenPath ?? "";
    } catch (error) {
      setStatusText(`Failed to choose Riot client path: ${String(error)}`);
      return "";
    }
  }, []);

  const handleSaveSettings = useCallback(
    async (settings: { riotClientPath: string; showLogsPanel: boolean }) => {
      await Promise.all([
        SaveRiotClientPath(settings.riotClientPath),
        SaveShowLogsPanel(settings.showLogsPanel),
      ]);
      setRiotClientPath(settings.riotClientPath);
      setShowLogsPanel(settings.showLogsPanel);
      setStatusText("Saved settings");
    },
    [],
  );

  return (
    <main className="relative min-h-screen overflow-hidden p-4 text-slate-100 md:p-6">
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_20%_10%,rgba(56,189,248,0.24),transparent_35%),radial-gradient(circle_at_85%_20%,rgba(14,165,233,0.16),transparent_30%)]" />

      <div
        className={`relative mx-auto h-[calc(100vh-2rem)] min-h-[620px] gap-4 md:h-[calc(100vh-3rem)] ${
          showLogsPanel
            ? "flex max-w-7xl flex-col lg:grid lg:grid-cols-[360px_1fr]"
            : "flex max-w-[500px] flex-col"
        }`}
      >
        <section className="flex min-h-0 flex-col rounded-2xl border border-slate-700 bg-slate-900/70 p-4 shadow-xl shadow-slate-950/40 backdrop-blur">
          <header className="mb-4 border-b border-slate-700 pb-4">
            <p className="text-xs uppercase tracking-[0.18em] text-sky-300">
              lswitch desktop
            </p>
            <h1 className="mt-1 text-2xl font-semibold">Account Launcher</h1>
            <p className="mt-2 text-sm text-slate-400">
              Manage stored credentials and launch Riot sign-in automation
              quickly.
            </p>
          </header>

          <div className="mb-3 rounded-lg border border-slate-700 bg-slate-950/60 px-3 py-2 text-sm">
            <span className="text-slate-400">Status: </span>
            <span className={hasErrors ? "text-rose-300" : "text-slate-100"}>
              {statusText}
            </span>
          </div>

          <div className="mb-3 flex gap-2">
            <Button onClick={() => setShowAddModal(true)} className="flex-1">
              Add Account
            </Button>
            <Button
              onClick={() => setShowSettingsModal(true)}
              variant="ghost"
              className="flex-1"
            >
              Settings
            </Button>
            <Button
              onClick={handleStart}
              disabled={!selectedAccount || isLaunching}
              variant="secondary"
              className="flex-1"
            >
              {isLaunching ? "Launching..." : "Log In"}
            </Button>
          </div>

          <div className="min-h-0 flex-1 overflow-auto pr-1">
            {isLoadingAccounts ? (
              <div className="rounded-xl border border-slate-700 bg-slate-950/50 p-4 text-sm text-slate-400">
                Loading accounts...
              </div>
            ) : (
              <AccountList
                accounts={accounts}
                selectedId={selectedId}
                onSelect={setSelectedId}
                onDelete={(id) => {
                  void handleDelete(id);
                }}
              />
            )}
          </div>
        </section>

        {showLogsPanel ? <LogViewer logs={logs} onClear={clearLogs} /> : null}
      </div>

      {showAddModal && (
        <AddAccountModal
          onClose={() => setShowAddModal(false)}
          onSave={handleSaveAccount}
        />
      )}

      {showSettingsModal && (
        <SettingsModal
          initialRiotClientPath={riotClientPath}
          initialShowLogsPanel={showLogsPanel}
          onBrowse={handleBrowseRiotClientPath}
          onSave={handleSaveSettings}
          onClose={() => setShowSettingsModal(false)}
        />
      )}

      {requiresRiotPathSetup && (
        <SettingsModal
          initialRiotClientPath={riotClientPath}
          initialShowLogsPanel={showLogsPanel}
          onBrowse={handleBrowseRiotClientPath}
          onSave={handleSaveSettings}
          canClose={false}
        />
      )}
    </main>
  );
}

export default App;
