import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type PendenciasDaEquipe = components["schemas"]["PendenciasDaEquipe"];
export type PessoaComPendencias = PendenciasDaEquipe["pessoas"][number];
export type ItemPendente = components["schemas"]["ItemPendente"];

// spec 096/097: o que a pessoa logada tem para fazer, vindo da controladoria e das tarefas;
// sempre uma linha só, a dela, para todo papel (admin também)
export function usePendenciasDaEquipe() {
  return useQuery({
    queryKey: ["painel", "pendencias-equipe"] as const,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/painel/pendencias-equipe"), "ver as pendências da equipe"),
  });
}
