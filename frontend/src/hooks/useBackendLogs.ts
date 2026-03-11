import { useEffect, useMemo, useState } from "react";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { LogEntry, toLogEntry } from "../types/logs";

type UseBackendLogsResult = {
  logs: LogEntry[];
  clearLogs: () => void;
  hasErrors: boolean;
};

const MAX_LOG_ENTRIES = 400;

export function useBackendLogs(): UseBackendLogsResult {
  const [logs, setLogs] = useState<LogEntry[]>([]);

  useEffect(() => {
    const unsubscribe = EventsOn("app:log", (payload: unknown) => {
      const parsed = toLogEntry(payload);
      if (!parsed) return;

      setLogs((prev) => {
        const next = [...prev, parsed];
        if (next.length <= MAX_LOG_ENTRIES) return next;
        return next.slice(next.length - MAX_LOG_ENTRIES);
      });
    });

    return () => {
      unsubscribe();
    };
  }, []);

  const hasErrors = useMemo(
    () => logs.some((entry) => entry.level === "ERROR"),
    [logs],
  );

  return {
    logs,
    clearLogs: () => setLogs([]),
    hasErrors,
  };
}
