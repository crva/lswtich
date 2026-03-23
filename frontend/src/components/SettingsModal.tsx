import { useCallback, useState } from "react";
import { Button, Input } from "./ui";

type SettingsModalProps = {
  initialRiotClientPath: string;
  initialShowLogsPanel: boolean;
  onBrowse: () => Promise<string>;
  onSave: (settings: {
    riotClientPath: string;
    showLogsPanel: boolean;
  }) => Promise<void>;
  onClose?: () => void;
  canClose?: boolean;
};

export function SettingsModal({
  initialRiotClientPath,
  initialShowLogsPanel,
  onBrowse,
  onSave,
  onClose,
  canClose = true,
}: SettingsModalProps) {
  const [riotClientPath, setRiotClientPath] = useState(initialRiotClientPath);
  const [showLogsPanel, setShowLogsPanel] = useState(initialShowLogsPanel);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState("");

  const handleBrowse = useCallback(async () => {
    setError("");
    const selected = await onBrowse();
    if (selected) {
      setRiotClientPath(selected);
    }
  }, [onBrowse]);

  const handleSave = useCallback(async () => {
    if (!riotClientPath.trim()) {
      setError("Riot client executable path is required");
      return;
    }

    setIsSaving(true);
    setError("");
    try {
      await onSave({
        riotClientPath: riotClientPath.trim(),
        showLogsPanel,
      });
      onClose?.();
    } catch (saveError) {
      setError(String(saveError));
    } finally {
      setIsSaving(false);
    }
  }, [onClose, onSave, riotClientPath, showLogsPanel]);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/75 p-4 backdrop-blur-sm">
      <div className="w-full max-w-xl rounded-2xl border border-slate-700 bg-slate-900 p-5 shadow-2xl shadow-slate-950/70">
        <div className="mb-4">
          <h3 className="text-lg font-semibold text-slate-100">Settings</h3>
          <p className="mt-1 text-sm text-slate-400">
            Configure the Riot client executable used by automation.
          </p>
          {!canClose ? (
            <p className="mt-2 text-sm text-amber-300">
              This setup is required before using the app.
            </p>
          ) : null}
        </div>

        <div className="space-y-3">
          <label className="block text-xs uppercase tracking-[0.14em] text-slate-400">
            Riot Client Path
          </label>
          <Input
            value={riotClientPath}
            onChange={setRiotClientPath}
            placeholder="C:\\Riot Games\\Riot Client\\RiotClientServices.exe"
          />

          <label className="mt-1 flex cursor-pointer items-center gap-2 rounded-lg border border-slate-700 bg-slate-950/40 px-3 py-2 text-sm text-slate-200">
            <input
              type="checkbox"
              checked={showLogsPanel}
              onChange={(event) => setShowLogsPanel(event.target.checked)}
              disabled={isSaving}
              className="h-4 w-4 rounded border-slate-600 bg-slate-900 accent-sky-400"
            />
            Show runtime logs panel (uses expanded window size)
          </label>

          {error ? <p className="text-sm text-rose-300">{error}</p> : null}
        </div>

        <div className="mt-5 flex flex-wrap items-center justify-end gap-2">
          <Button
            onClick={handleBrowse}
            variant="secondary"
            disabled={isSaving}
          >
            Browse...
          </Button>
          {canClose ? (
            <Button onClick={onClose} variant="ghost" disabled={isSaving}>
              Cancel
            </Button>
          ) : null}
          <Button onClick={handleSave} disabled={isSaving} variant="primary">
            {isSaving ? "Saving..." : "Save Settings"}
          </Button>
        </div>
      </div>
    </div>
  );
}
