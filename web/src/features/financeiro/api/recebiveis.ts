import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Resposta = paths["/v1/parcelas"]["get"]["responses"]["200"]["content"]["application/json"];
export type Recebivel = Resposta["itens"][number];

// parcelas em aberto que vencem no dia escolhido na agenda (spec 038, critério 14)
export function useAbertasDoDia(dia: string | null) {
  return useQuery({
    queryKey: ["financeiro", "abertas-do-dia", dia] as const,
    enabled: dia !== null,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/parcelas", {
          params: {
            query: {
              venceDe: dia ?? "",
              venceAte: dia ?? "",
              situacao: "aberta",
            },
          },
        }),
        "listar os clientes do dia",
      ),
  });
}
