export type LogLevel = "DEBUG" | "INFO" | "WARN" | "ERROR";

export type LogEntry = {
  level: LogLevel;
  component: string;
  message: string;
  timestamp: string;
};

type UnknownRecord = Record<string, unknown>;

function isKnownLevel(value: unknown): value is LogLevel {
  return (
    value === "DEBUG" ||
    value === "INFO" ||
    value === "WARN" ||
    value === "ERROR"
  );
}

export function toLogEntry(value: unknown): LogEntry | null {
  if (!value || typeof value !== "object") return null;

  const entry = value as UnknownRecord;
  const level = entry.level;
  const component = entry.component;
  const message = entry.message;
  const timestamp = entry.timestamp;

  if (!isKnownLevel(level)) return null;
  if (typeof component !== "string") return null;
  if (typeof message !== "string") return null;
  if (typeof timestamp !== "string") return null;

  return { level, component, message, timestamp };
}
