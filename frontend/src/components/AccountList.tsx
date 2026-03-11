import { Account } from "../types/accounts";
import { cn } from "../lib/cn";
import { Button } from "./ui";

type AccountListProps = {
  accounts: Account[];
  selectedId: number | null;
  onSelect: (id: number) => void;
  onDelete: (id: number) => void;
};

export function AccountList({
  accounts,
  selectedId,
  onSelect,
  onDelete,
}: AccountListProps) {
  if (accounts.length === 0) {
    return (
      <div className="rounded-xl border border-dashed border-slate-700 bg-slate-900/50 p-4 text-sm text-slate-400">
        No accounts yet. Add one to get started.
      </div>
    );
  }

  return (
    <ul className="space-y-2">
      {accounts.map((account) => {
        const isActive = selectedId === account.id;

        return (
          <li
            key={account.id}
            className={cn(
              "group rounded-xl border p-3 transition",
              isActive
                ? "border-sky-400/50 bg-sky-400/10"
                : "border-slate-700 bg-slate-900/50 hover:border-slate-500",
            )}
          >
            <div className="flex items-start justify-between gap-3">
              <label className="flex flex-1 cursor-pointer items-start gap-3">
                <input
                  type="radio"
                  name="selected-account"
                  checked={isActive}
                  onChange={() => onSelect(account.id)}
                  className="mt-1 h-4 w-4 border-slate-600 bg-slate-900 text-sky-400"
                />
                <div className="min-w-0">
                  <p className="truncate text-sm font-semibold text-slate-100">
                    {account.username}
                  </p>
                  <p className="mt-1 text-xs text-slate-400">
                    {account.notes || "No notes"}
                  </p>
                </div>
              </label>

              <Button
                onClick={() => onDelete(account.id)}
                variant="danger"
                className="px-2 py-1 text-xs"
              >
                Delete
              </Button>
            </div>
          </li>
        );
      })}
    </ul>
  );
}
