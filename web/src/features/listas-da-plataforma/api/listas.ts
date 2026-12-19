import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Opcao = components["schemas"]["OpcaoDeLista"];
export type TipoDeLista = components["schemas"]["TipoDeLista"];

const chave = (tipo: TipoDeLista) => ["listas", tipo] as const;

export function useOpcoes(tipo: TipoDeLista) {
  return useQuery({
    queryKey: chave(tipo),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/listas/{tipo}", { params: { path: { tipo } } }),
        "ler lista",
      ),
  });
}

function useRecarregar(tipo: TipoDeLista) {
  const qc = useQueryClient();
  return () => qc.invalidateQueries({ queryKey: chave(tipo) });
}

export function useCriarOpcao(tipo: TipoDeLista) {
  const recarregar = useRecarregar(tipo);
  return useMutation({
    mutationFn: async (rotulo: string) =>
      exigir(
        await cliente.POST("/v1/listas/{tipo}", {
          params: { path: { tipo } },
          body: { rotulo },
        }),
        "acrescentar opção",
      ),
    onSuccess: recarregar,
  });
}

export function useAjustarOpcao(tipo: TipoDeLista) {
  const recarregar = useRecarregar(tipo);
  return useMutation({
    mutationFn: async ({
      id,
      ...corpo
    }: {
      id: string;
      rotulo?: string;
      ativa?: boolean;
    }) =>
      exigir(
        await cliente.PATCH("/v1/listas/opcoes/{id}", {
          params: { path: { id } },
          body: corpo,
        }),
        "ajustar opção",
      ),
    onSuccess: recarregar,
  });
}

export function useOrdenar(tipo: TipoDeLista) {
  const recarregar = useRecarregar(tipo);
  return useMutation({
    mutationFn: async (ids: string[]) => {
      const { response } = await cliente.PUT("/v1/listas/{tipo}/ordem", {
        params: { path: { tipo } },
        body: { ids },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "ordenar lista");
    },
    onSettled: recarregar,
  });
}
