import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type UsoDoMes = components["schemas"]["UsoDoMes"];

export const chaveDoUso = ["agentes", "uso-do-mes"] as const;

export function useUsoDoMes() {
  return useQuery({
    queryKey: chaveDoUso,
    queryFn: async () => exigir(await cliente.GET("/v1/agentes/uso-do-mes"), "ver uso do mês"),
  });
}
