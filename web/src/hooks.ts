import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createContext, useContext } from "react";
import { api, withQuery, type Page, type Session } from "./api";

export const SessionContext = createContext<Session | null>(null);

/** The signed-in person. The server checks every request again. */
export function useSession(): { session: Session; can: (permission: string) => boolean } {
  const session = useContext(SessionContext);
  if (!session) throw new Error("useSession needs a signed-in person");
  return { session, can: (permission) => session.can.includes(permission) };
}

export function useGet<T>(path: string) {
  return useQuery({
    queryKey: [path],
    queryFn: () => api<T>("GET", path),
    placeholderData: keepPreviousData,
  });
}

export function useList<T>(path: string, query: Record<string, string | number> = {}) {
  return useGet<Page<T>>(withQuery(path, query));
}

/** Sends one change, and reads everything on the screen again after it. */
export function useChange(onDone?: () => void) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (c: { method: "POST" | "PATCH" | "DELETE"; path: string; body?: unknown }) =>
      api<unknown>(c.method, c.path, c.body),
    onSuccess: onDone,
    onSettled: () => client.invalidateQueries(),
  });
}
