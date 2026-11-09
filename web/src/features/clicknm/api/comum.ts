import { useQueryClient } from "@tanstack/react-query";

import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";

export function chaveNova() {
  return { "Idempotency-Key": crypto.randomUUID() };
}

// relê tudo do ClickNM: lista, árvore e a ficha aberta andam juntas
export function useReler() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export type Corpo<P extends keyof paths, M extends "post" | "patch"> = paths[P][M] extends {
  requestBody?: { content: { "application/json": infer C } };
}
  ? C
  : never;

// DELETE responde 204 sem corpo: confere só o status
export function semCorpo(r: { error?: unknown; response: Response }, operacao: string) {
  exigir({ data: true, error: r.error, response: r.response }, operacao);
}

// lê title ou detail do Problem Details sem confiar no formato
export function texto(erro: unknown, chave: "title" | "detail"): string | undefined {
  if (typeof erro !== "object" || erro === null || !(chave in erro)) return undefined;
  const v: unknown = Reflect.get(erro, chave);
  return typeof v === "string" ? v : undefined;
}
