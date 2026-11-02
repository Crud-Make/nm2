import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type ConversaChat = components["schemas"]["ConversaChat"];
export type FiltroChat = "todas" | "nao_lidas" | "grupos" | "diretas" | "canais";

export const chaves = {
  listas: ["chat", "conversas"] as const,
  conversas: (filtro: FiltroChat, busca: string) => ["chat", "conversas", filtro, busca] as const,
  naoLidas: ["chat", "nao-lidas"] as const,
};

export function useConversas(filtro: FiltroChat, busca: string) {
  return useQuery({
    queryKey: chaves.conversas(filtro, busca),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/chat/conversas", {
          params: { query: busca === "" ? { filtro } : { filtro, busca } },
        }),
        "listar conversas",
      ).itens,
  });
}

export function useNaoLidas() {
  return useQuery({
    queryKey: chaves.naoLidas,
    queryFn: async () => exigir(await cliente.GET("/v1/chat/nao-lidas"), "contar não lidas").total,
  });
}
