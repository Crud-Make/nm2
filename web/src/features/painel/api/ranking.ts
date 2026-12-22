import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type RankingDaSemana = components["schemas"]["RankingDaSemana"];
export type PessoaDoRanking = RankingDaSemana["pessoas"][number];

// spec 095, item 4: segunda a domingo em São Paulo, visível para toda a equipe
export function useRankingDaSemana() {
  return useQuery({
    queryKey: ["painel", "ranking-semana"] as const,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/painel/ranking-semana"), "ver o ranking da semana"),
  });
}
