import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type MaterialDoAgente = components["schemas"]["FonteConhecimento"];

// papel: "atendimento" ou o id do agente criado (spec 029)
const chaveDaEscolha = (papel: string) => ["agentes", papel, "fontes-conhecimento"] as const;

export function useMateriaisDisponiveis() {
  return useQuery({
    queryKey: ["agentes", "materiais-disponiveis"],
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conhecimento/fontes"), "listar materiais").itens.filter(
        (m) => m.estado !== "arquivada",
      ),
  });
}

export function useMateriaisDoAgente(papel: string) {
  return useQuery({
    queryKey: chaveDaEscolha(papel),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/agentes/{papel}/fontes-conhecimento", {
          params: { path: { papel } },
        }),
        "ler materiais do agente",
      ).fonteIds,
  });
}

export function useDefinirMateriais(papel: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (fonteIds: string[]) =>
      exigir(
        await cliente.PUT("/v1/agentes/{papel}/fontes-conhecimento", {
          params: { path: { papel } },
          body: { fonteIds },
        }),
        "definir materiais do agente",
      ).fonteIds,
    onSuccess: (ids) => queryClient.setQueryData(chaveDaEscolha(papel), ids),
  });
}
