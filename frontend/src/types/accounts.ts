export type Account = {
  id: number;
  username: string;
  password: string;
  notes: string;
};

type AccountPayload = Record<string, unknown>;

export function toAccount(payload: AccountPayload): Account | null {
  const id = payload.id;
  const username = payload.username;
  const password = payload.password;
  const notes = payload.notes;

  if (typeof id !== "number") return null;
  if (typeof username !== "string") return null;
  if (typeof password !== "string") return null;

  return {
    id,
    username,
    password,
    notes: typeof notes === "string" ? notes : "",
  };
}
