import { useCallback, useState } from "react";
import { Button, Input, Textarea } from "./ui";

type AddAccountModalProps = {
  onClose: () => void;
  onSave: (username: string, password: string, notes: string) => Promise<void>;
};

export function AddAccountModal({ onClose, onSave }: AddAccountModalProps) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [notes, setNotes] = useState("");
  const [isSaving, setIsSaving] = useState(false);

  const handleSave = useCallback(async () => {
    if (!username || !password) return;

    setIsSaving(true);
    try {
      await onSave(username, password, notes);
    } finally {
      setIsSaving(false);
    }
  }, [notes, onSave, password, username]);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/75 p-4 backdrop-blur-sm">
      <div className="w-full max-w-md rounded-2xl border border-slate-700 bg-slate-900 p-5 shadow-2xl shadow-slate-950/70">
        <div className="mb-4">
          <h3 className="text-lg font-semibold text-slate-100">Add Account</h3>
          <p className="mt-1 text-sm text-slate-400">
            Save Riot credentials for one-click login automation.
          </p>
        </div>

        <div className="space-y-3">
          <Input
            value={username}
            onChange={setUsername}
            placeholder="Username"
          />
          <Input
            value={password}
            onChange={setPassword}
            placeholder="Password"
            type="password"
          />
          <Textarea
            value={notes}
            onChange={setNotes}
            placeholder="Notes (optional)"
            rows={3}
          />
        </div>

        <div className="mt-5 flex items-center justify-end gap-2">
          <Button onClick={onClose} variant="ghost" disabled={isSaving}>
            Cancel
          </Button>
          <Button
            onClick={handleSave}
            disabled={isSaving || !username || !password}
            variant="primary"
          >
            {isSaving ? "Saving..." : "Save Account"}
          </Button>
        </div>
      </div>
    </div>
  );
}
