import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type ConversaChat = components["schemas"]["ConversaChat"];
export type CorpoNova =
  paths["/v1/chat/conversas"]["post"]["requestBody"]["content"]["application/json"];
export type FiltroChat = "todas" | "nao_lidas" | "grupos" | "diretas" | "canais";

export const chaves = {
  listas: ["chat", "conversas"] as const,
  conversas: (filtro: FiltroChat, busca: string) => ["chat", "conversas", filtro, busca] as const,
  naoLidas: ["chat", "nao-lidas"] as const,
  equipe: ["chat", "equipe"] as const,
};

function releLista(qc: ReturnType<typeof useQueryClient>) {
  void qc.invalidateQueries({ queryKey: chaves.listas });
  void qc.invalidateQueries({ queryKey: chaves.naoLidas });
}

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

export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}

export function useAbrirDireta() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (usuarioId: string) =>
      exigir(
        await cliente.POST("/v1/chat/diretas", { body: { usuarioId } }),
        "abrir conversa direta",
      ),
    onSuccess: () => releLista(qc),
  });
}

export function useCriarConversa() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: CorpoNova) =>
      exigir(await cliente.POST("/v1/chat/conversas", { body }), "criar conversa"),
    onSuccess: () => releLista(qc),
  });
}
