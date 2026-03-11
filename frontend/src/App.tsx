import { useEffect, useState } from "react";
import {
  StartV1,
  AddAccount,
  GetAllAccounts,
  RemoveAccount,
} from "../wailsjs/go/main/App";

type Account = {
  id: number;
  username: string;
  password: string;
  notes?: string;
};

function App() {
  const [resultText, setResultText] = useState("");
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [showAdd, setShowAdd] = useState(false);
  const [newUsername, setNewUsername] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [newNotes, setNewNotes] = useState("");

  // Load accounts from database on startup
  useEffect(() => {
    loadAccounts();
  }, []);

  async function loadAccounts() {
    try {
      const result = await GetAllAccounts();
      console.log("Loaded accounts:", result);
      if (result && Array.isArray(result)) {
        setAccounts(result as Account[]);
      } else {
        setAccounts([]);
      }
    } catch (e) {
      console.error("Failed to load accounts from database", e);
      setResultText("Failed to load accounts");
      setAccounts([]);
    }
  }

  const updateResultText = (result: string) => setResultText(result);

  async function saveNewAccount() {
    if (!newUsername || !newPassword) {
      setResultText("Username and password are required");
      return;
    }

    try {
      const result = await AddAccount(newUsername, newPassword, newNotes);
      console.log("Account added:", result);

      // Clear form
      setNewUsername("");
      setNewPassword("");
      setNewNotes("");
      setShowAdd(false);

      // Reload accounts from database
      await loadAccounts();
      setResultText("Account saved successfully!");
    } catch (e) {
      console.error("Failed to save account", e);
      setResultText("Failed to save account: " + String(e));
    }
  }

  function cancelNewAccount() {
    setNewUsername("");
    setNewPassword("");
    setNewNotes("");
    setShowAdd(false);
  }

  async function deleteAccount(id: number) {
    try {
      await RemoveAccount(id);
      console.log("Account deleted:", id);
      setAccounts((s) => s.filter((a) => a.id !== id));
      if (selectedId === id) setSelectedId(null);
      setResultText("Account deleted");
    } catch (e) {
      console.error("Failed to delete account", e);
      setResultText("Failed to delete account");
    }
  }

  function startWithSelected() {
    const acc = accounts.find((a) => a.id === selectedId);
    if (!acc) {
      updateResultText("Please select an account first.");
      return;
    }

    const opts = {
      gridSize: 30,
      betweenClickMs: 1500,
      click1: "25,3",
      click2: "21,12",
      loginUserCell: "2,10",
      loginPassCell: "2,12",
      loginButtonCell: "4,25",
      iconOffsetXPerc: 0.92,
      iconOffsetYPerc: 0.06,
      signOutOffsetXPerc: 0.92,
      signOutOffsetYPerc: 0.18,
      // include account credentials so backend logic can consume them if supported
      accountUsername: acc.username,
      accountPassword: acc.password,
    } as any;

    StartV1(opts)
      .then(updateResultText)
      .catch((e: any) => updateResultText(String(e)));
  }

  return (
    <div id="App" className="min-h-screen flex items-center justify-center p-6">
      <div className="max-w-xl w-full bg-slate-800 p-6 rounded-xl shadow-lg text-slate-100">
        <div id="result" className="mb-4 text-sm text-slate-300">
          {resultText}
        </div>

        <div className="mb-4 flex gap-2">
          <div className="flex-1 text-sm text-slate-300">
            Manage your accounts below.
          </div>
          <button
            className="bg-green-600 text-white px-4 py-2 rounded shadow"
            onClick={() => setShowAdd(true)}
          >
            Add
          </button>
        </div>

        <div className="mb-4">
          <div className="flex items-center justify-between mb-2">
            <div className="text-sm font-semibold">Accounts</div>
            <div className="flex items-center gap-2">
              <button
                className="bg-blue-600 text-white px-3 py-1 rounded"
                onClick={startWithSelected}
              >
                Log In
              </button>
            </div>
          </div>

          <div className="space-y-2">
            {accounts.length === 0 && (
              <div className="text-slate-400">No accounts yet.</div>
            )}
            {accounts.map((a) => (
              <div
                key={a.id}
                className={`flex items-center justify-between p-2 rounded ${selectedId === a.id ? "bg-slate-700" : "bg-slate-800"}`}
              >
                <label className="flex items-center gap-3">
                  <input
                    type="radio"
                    name="selectedAccount"
                    checked={selectedId === a.id}
                    onChange={() => setSelectedId(a.id)}
                  />
                  <div>
                    <div className="font-medium">{a.username}</div>
                  </div>
                </label>
                <div className="flex items-center gap-2">
                  <button
                    className="bg-red-600 text-white px-2 py-1 rounded text-sm"
                    onClick={() => deleteAccount(a.id)}
                  >
                    Delete
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {showAdd && (
        <div className="fixed inset-0 flex items-center justify-center bg-black bg-opacity-60">
          <div className="bg-slate-900 p-6 rounded-lg w-full max-w-md shadow-md text-slate-100">
            <h3 className="text-lg mb-3 text-slate-100">Add Account</h3>
            <input
              value={newUsername}
              onChange={(e) => setNewUsername(e.target.value)}
              placeholder="Username"
              className="w-full mb-2 p-2 rounded bg-slate-800 border border-slate-700 text-slate-100"
            />
            <input
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder="Password"
              type="password"
              className="w-full mb-2 p-2 rounded bg-slate-800 border border-slate-700 text-slate-100"
            />
            <input
              value={newNotes}
              onChange={(e) => setNewNotes(e.target.value)}
              placeholder="Notes (optional)"
              className="w-full mb-4 p-2 rounded bg-slate-800 border border-slate-700 text-slate-100"
            />
            <div className="flex justify-end gap-2">
              <button
                className="px-3 py-1 rounded bg-slate-700 text-slate-200"
                onClick={cancelNewAccount}
              >
                Cancel
              </button>
              <button
                className="px-3 py-1 rounded bg-green-600 text-white"
                onClick={saveNewAccount}
              >
                Save
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default App;
