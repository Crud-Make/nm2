import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type ConfigFinanceiro = components["schemas"]["ConfigFinanceiro"];
export type CorpoDaConfig =
  paths["/v1/financeiro/config"]["put"]["requestBody"]["content"]["application/json"];
export type TipoPix = NonNullable<ConfigFinanceiro["pixTipo"]>;

const chave = ["financeiro", "config"] as const;

export function useConfigFinanceiro(ligado: boolean) {
  return useQuery({
    queryKey: chave,
    enabled: ligado,
    queryFn: async () => exigir(await cliente.GET("/v1/financeiro/config"), "ver dados do PIX"),
  });
}

export function useSalvarConfig() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (v: { chave: string; corpo: CorpoDaConfig }) =>
      exigir(
        await cliente.PUT("/v1/financeiro/config", {
          params: { header: { "Idempotency-Key": v.chave } },
          body: v.corpo,
        }),
        "salvar dados do PIX",
      ),
    onSuccess: (dados) => qc.setQueryData(chave, dados),
  });
}
