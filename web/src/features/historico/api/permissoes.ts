import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

import { chavesDoHistorico } from "./fotografias";
import {
  exigirDoHistorico,
  type Categoria,
  type Dimensao,
  type ErroDoHistorico,
  type NomeDaDimensao,
  type Situacao,
} from "./tipos";

export const TAMANHO_DA_PAGINA = 50;

export function usePermissoes(id: string, situacao: Situacao | undefined, cursor?: string) {
  return useQuery({
    queryKey: [...chavesDoHistorico.permissoes(id), situacao ?? "todas", cursor ?? ""],
    placeholderData: keepPreviousData,
    queryFn: async () =>
      exigirDoHistorico(
        await cliente.GET("/v1/historico/fotografias/{id}/permissoes", {
          params: {
            path: { id },
            query: { situacao, cursor, tamanho: TAMANHO_DA_PAGINA },
          },
        }),
      ),
  });
}

export type Lote = { idsExternos: string[]; versaoPermissoes: number } & Partial<
  Record<NomeDaDimensao, Dimensao>
>;

export function useSalvarPermissoes(id: string) {
  const qc = useQueryClient();
  return useMutation<{ atualizados: number; versaoPermissoes: number }, ErroDoHistorico, Lote>({
    mutationFn: async (lote) =>
      exigirDoHistorico(
        await cliente.PUT("/v1/historico/fotografias/{id}/permissoes", {
          params: { path: { id }, header: { "Idempotency-Key": crypto.randomUUID() } },
          body: lote,
        }),
        {
          409: "Outra pessoa mudou as permissões enquanto você editava. Recarregue a lista e refaça a seleção.",
          413: "Lote grande demais. Envie até 600 registros por vez.",
        },
      ),
    onSuccess: () => void qc.invalidateQueries({ queryKey: chavesDoHistorico.permissoes(id) }),
    retry: false,
  });
}

export function useReconciliacao(id: string, categoria: Categoria | undefined, cursor?: string) {
  return useQuery({
    queryKey: [...chavesDoHistorico.reconciliacao(id), categoria ?? "todas", cursor ?? ""],
    placeholderData: keepPreviousData,
    queryFn: async () =>
      exigirDoHistorico(
        await cliente.GET("/v1/historico/fotografias/{id}/reconciliacao", {
          params: { path: { id }, query: { categoria, cursor, tamanho: TAMANHO_DA_PAGINA } },
        }),
      ),
  });
}

export function useChaveDoCaco() {
  return useQuery({
    queryKey: chavesDoHistorico.chave,
    queryFn: async () =>
      exigirDoHistorico(await cliente.GET("/v1/caco/consulta-estruturada")).ligada,
  });
}

export function useTrocarChaveDoCaco() {
  const qc = useQueryClient();
  return useMutation<boolean, ErroDoHistorico, boolean>({
    mutationFn: async (ligada) =>
      exigirDoHistorico(await cliente.PUT("/v1/caco/consulta-estruturada", { body: { ligada } }))
        .ligada,
    onSuccess: (ligada) => qc.setQueryData(chavesDoHistorico.chave, ligada),
    retry: false,
  });
}
