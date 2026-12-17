import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type PainelDaSemana =
  paths["/v1/painel/semana"]["get"]["responses"]["200"]["content"]["application/json"];

// o painel é "vivo": atualiza sozinho a cada minuto (spec 088, item 6)
export function usePainelDaSemana() {
  return useQuery({
    queryKey: ["painel", "semana"] as const,
    queryFn: async () => exigir(await cliente.GET("/v1/painel/semana"), "ver painel da semana"),
    refetchInterval: 60_000,
  });
}
