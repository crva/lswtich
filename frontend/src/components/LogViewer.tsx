import { useEffect, useMemo, useRef } from "react";
import { LogEntry } from "../types/logs";
import { Button } from "./ui";
import { cn } from "../lib/cn";

type LogViewerProps = {
  logs: LogEntry[];
  onClear: () => void;
};

const levelClassMap: Record<LogEntry["level"], string> = {
  DEBUG: "text-slate-400 border-slate-600",
  INFO: "text-sky-300 border-sky-400/50",
  WARN: "text-amber-300 border-amber-400/50",
  ERROR: "text-rose-300 border-rose-400/60",
};

function formatTimestamp(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;

  return date.toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  });
}

export function LogViewer({ logs, onClear }: LogViewerProps) {
  const scrollerRef = useRef<HTMLDivElement | null>(null);
  const shouldStickToBottomRef = useRef(true);

  useEffect(() => {
    const scroller = scrollerRef.current;
    if (!scroller) return;

    const onScroll = () => {
      const offsetFromBottom =
        scroller.scrollHeight - scroller.clientHeight - scroller.scrollTop;
      shouldStickToBottomRef.current = offsetFromBottom < 24;
    };

    scroller.addEventListener("scroll", onScroll);
    return () => scroller.removeEventListener("scroll", onScroll);
  }, []);

  useEffect(() => {
    const scroller = scrollerRef.current;
    if (!scroller || !shouldStickToBottomRef.current) return;

    scroller.scrollTop = scroller.scrollHeight;
  }, [logs]);

  const stats = useMemo(() => {
    const info = logs.filter((item) => item.level === "INFO").length;
    const warn = logs.filter((item) => item.level === "WARN").length;
    const error = logs.filter((item) => item.level === "ERROR").length;
    return { info, warn, error };
  }, [logs]);

  return (
    <section className="flex h-full min-h-0 flex-col rounded-2xl border border-slate-700 bg-slate-900/65 shadow-lg shadow-slate-950/40">
      <header className="flex items-center justify-between border-b border-slate-700 px-4 py-3">
        <div>
          <h2 className="text-sm font-semibold text-slate-100">Runtime Logs</h2>
          <p className="text-xs text-slate-400">
            Live stream from Go backend logger
          </p>
        </div>

        <div className="flex items-center gap-2 text-xs text-slate-400">
          <span>{stats.info} info</span>
          <span>{stats.warn} warn</span>
          <span>{stats.error} error</span>
          <Button
            onClick={onClear}
            variant="ghost"
            className="px-2 py-1 text-xs"
          >
            Clear
          </Button>
        </div>
      </header>

      <div ref={scrollerRef} className="min-h-0 flex-1 overflow-auto p-3">
        {logs.length === 0 ? (
          <div className="rounded-lg border border-dashed border-slate-700 p-4 font-mono text-xs text-slate-500">
            Waiting for backend events...
          </div>
        ) : (
          <ul className="space-y-1.5 font-mono text-xs leading-5 text-slate-300">
            {logs.map((entry, index) => (
              <li
                key={`${entry.timestamp}-${index}`}
                className="grid grid-cols-[auto_auto_1fr] gap-2 rounded-md border border-slate-800 bg-slate-950/60 px-2 py-1.5"
              >
                <span className="text-slate-500">
                  {formatTimestamp(entry.timestamp)}
                </span>
                <span
                  className={cn(
                    "rounded border px-1.5 py-0.5 text-[10px] font-semibold tracking-wide",
                    levelClassMap[entry.level],
                  )}
                >
                  {entry.level}
                </span>
                <span className="truncate text-slate-200">
                  <span className="text-slate-500">[{entry.component}]</span>{" "}
                  {entry.message}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  );
}
