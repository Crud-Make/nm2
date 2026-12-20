import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type BomDia =
  paths["/v1/painel/bom-dia"]["get"]["responses"]["200"]["content"]["application/json"];
export type Situacao = BomDia["situacoes"][number];
export type TipoSituacao = Situacao["tipo"];

const CHAVE = ["painel", "bom-dia"] as const;

export function useBomDia() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () => exigir(await cliente.GET("/v1/painel/bom-dia"), "ver bom dia"),
    retry: false,
  });
}

export function useRegistrosDaSituacao(tipo: TipoSituacao) {
  return useQuery({
    queryKey: [...CHAVE, "situacao", tipo],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/painel/bom-dia/situacoes/{tipo}", {
          params: { path: { tipo } },
        }),
        "ver registros da situação",
      ),
  });
}

export function useRefazerBomDia() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(await cliente.POST("/v1/painel/bom-dia/refazer"), "refazer bom dia"),
    onSuccess: (dados) => qc.setQueryData(CHAVE, dados),
  });
}

export function useAprovarPrioridades() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (textos: string[]) =>
      exigir(
        await cliente.PUT("/v1/painel/bom-dia/prioridades", {
          body: { prioridades: textos.map((texto, i) => ({ ordem: i + 1, texto })) },
        }),
        "aprovar prioridades",
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: CHAVE }),
  });
}
