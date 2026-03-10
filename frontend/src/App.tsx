import { useEffect, useState } from "react";
import logo from "./assets/images/logo-universal.png";
import "./App.css";
import { Greet, StartV1 } from "../wailsjs/go/main/App";

type Account = {
  id: number;
  name: string;
  username: string;
  password: string;
};

function App() {
  const [resultText, setResultText] = useState(
    "Please enter your name below 👇",
  );
  const [name, setName] = useState("");
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [showAdd, setShowAdd] = useState(false);
  const [newName, setNewName] = useState("");
  const [newUser, setNewUser] = useState("");
  const [newPass, setNewPass] = useState("");

  useEffect(() => {
    try {
      const raw = localStorage.getItem("lswitch.accounts");
      if (raw) setAccounts(JSON.parse(raw));
    } catch (e) {
      console.warn("Failed to load accounts", e);
    }
  }, []);

  useEffect(() => {
    try {
      localStorage.setItem("lswitch.accounts", JSON.stringify(accounts));
    } catch (e) {
      console.warn("Failed to save accounts", e);
    }
  }, [accounts]);

  const updateResultText = (result: string) => setResultText(result);
  const updateName = (e: any) => setName(e.target.value);

  function greet() {
    Greet(name).then(updateResultText);
  }

  function saveNewAccount() {
    const acc: Account = {
      id: Date.now(),
      name: newName || newUser,
      username: newUser,
      password: newPass,
    };
    setAccounts((s) => [...s, acc]);
    setNewName("");
    setNewUser("");
    setNewPass("");
    setShowAdd(false);
    setSelectedId(acc.id);
  }

  function cancelNewAccount() {
    setNewName("");
    setNewUser("");
    setNewPass("");
    setShowAdd(false);
  }

  function deleteAccount(id: number) {
    setAccounts((s) => s.filter((a) => a.id !== id));
    if (selectedId === id) setSelectedId(null);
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
    <div
      id="App"
      className="min-h-screen flex flex-col items-center justify-start p-6 bg-gray-900 text-white"
    >
      <img src={logo} id="logo" alt="logo" className="h-24 mb-4" />

      <div className="max-w-2xl w-full bg-gray-800 p-6 rounded-lg shadow-md">
        <div id="result" className="result mb-4 text-sm text-gray-200">
          {resultText}
        </div>

        <div className="mb-4 flex gap-2">
          <input
            id="name"
            className="input flex-1 p-2 rounded bg-gray-700 border border-gray-600"
            onChange={updateName}
            autoComplete="off"
            name="input"
            type="text"
            placeholder="Your name (for greeting)"
          />
          <button
            className="btn bg-indigo-600 px-3 py-2 rounded"
            onClick={greet}
          >
            Greet
          </button>
          <button
            className="btn bg-green-600 px-3 py-2 rounded"
            onClick={() => setShowAdd(true)}
          >
            Add Account
          </button>
        </div>

        <div className="mb-4">
          <div className="flex items-center justify-between mb-2">
            <div className="text-sm font-semibold">Accounts</div>
            <div>
              <button
                className="bg-yellow-600 px-3 py-1 rounded mr-2"
                onClick={() => {
                  setAccounts([]);
                  setSelectedId(null);
                }}
              >
                Clear All
              </button>
              <button
                className="bg-blue-600 px-3 py-1 rounded"
                onClick={startWithSelected}
              >
                Start with Selected
              </button>
            </div>
          </div>

          <div className="space-y-2">
            {accounts.length === 0 && (
              <div className="text-gray-400">No accounts yet.</div>
            )}
            {accounts.map((a) => (
              <div
                key={a.id}
                className={`flex items-center justify-between p-2 rounded ${selectedId === a.id ? "bg-gray-700" : "bg-gray-800"}`}
              >
                <label className="flex items-center gap-3">
                  <input
                    type="radio"
                    name="selectedAccount"
                    checked={selectedId === a.id}
                    onChange={() => setSelectedId(a.id)}
                  />
                  <div>
                    <div className="font-medium">{a.name}</div>
                    <div className="text-xs text-gray-400">{a.username}</div>
                  </div>
                </label>
                <div className="flex items-center gap-2">
                  <button
                    className="bg-red-600 px-2 py-1 rounded text-sm"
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
        <div className="fixed inset-0 flex items-center justify-center bg-black bg-opacity-50">
          <div className="bg-gray-800 p-6 rounded w-full max-w-md">
            <h3 className="text-lg mb-3">Add Account</h3>
            <input
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              placeholder="Account name (optional)"
              className="w-full mb-2 p-2 rounded bg-gray-700"
            />
            <input
              value={newUser}
              onChange={(e) => setNewUser(e.target.value)}
              placeholder="Username"
              className="w-full mb-2 p-2 rounded bg-gray-700"
            />
            <input
              value={newPass}
              onChange={(e) => setNewPass(e.target.value)}
              placeholder="Password"
              type="password"
              className="w-full mb-4 p-2 rounded bg-gray-700"
            />
            <div className="flex justify-end gap-2">
              <button
                className="px-3 py-1 rounded bg-gray-600"
                onClick={cancelNewAccount}
              >
                Cancel
              </button>
              <button
                className="px-3 py-1 rounded bg-green-600"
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
