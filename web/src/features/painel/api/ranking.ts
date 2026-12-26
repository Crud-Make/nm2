import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type RankingDaSemana = components["schemas"]["RankingDaSemana"];
export type PessoaDoRanking = RankingDaSemana["pessoas"][number];
export type PeriodoDoRanking = "semana" | "mes";

// spec 095, item 4 e spec 097, item 4: semana (segunda a domingo) ou mês corrente em São Paulo, para toda a equipe
export function useRankingDaSemana(periodo: PeriodoDoRanking = "semana") {
  return useQuery({
    queryKey: ["painel", "ranking-semana", periodo] as const,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/painel/ranking-semana", { params: { query: { periodo } } }),
        "ver o ranking",
      ),
    placeholderData: keepPreviousData,
  });
}
