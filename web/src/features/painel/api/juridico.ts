import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type PainelJuridico =
  paths["/v1/painel/juridico"]["get"]["responses"]["200"]["content"]["application/json"];

export function usePainelJuridico() {
  return useQuery({
    queryKey: ["painel", "juridico"] as const,
    queryFn: async () => exigir(await cliente.GET("/v1/painel/juridico"), "ver painel juridico"),
  });
}
