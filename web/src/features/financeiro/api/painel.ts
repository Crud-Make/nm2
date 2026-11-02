import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Resposta =
  paths["/v1/financeiro/painel"]["get"]["responses"]["200"]["content"]["application/json"];

export type PainelFinanceiro = Resposta;
export type DiaDaAgenda = Resposta["agenda"][number];
export type PontoDaSerie = Resposta["serie"][number];
export type Periodo = Resposta["periodo"];

export function usePainelFinanceiro(periodo: Periodo) {
  return useQuery({
    queryKey: ["financeiro", "painel", periodo] as const,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/financeiro/painel", { params: { query: { periodo } } }),
        "ver painel financeiro",
      ),
  });
}
