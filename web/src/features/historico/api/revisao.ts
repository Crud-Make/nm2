import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

import { chavesDoHistorico } from "./fotografias";
import { TAMANHO_DA_PAGINA } from "./permissoes";
import { exigirDoHistorico, type ErroDoHistorico } from "./tipos";

export type SituacaoDaRevisao = "a_revisar" | "revisados" | "todos";
export type DecisaoDaRevisao = "liberar" | "manter_restrito";

export interface PedidoDeRevisao {
  idsExternos: string[];
  decisao: DecisaoDaRevisao;
  motivo: string;
  versaoPermissoes: number;
}

const chave = (id: string) => ["historico", "revisao", id] as const;

// só a cópia mascarada e os caminhos; o original nunca vem nesta rota (spec 094, Fase 2, item 4)
export function useRegistrosEmRevisao(id: string, situacao: SituacaoDaRevisao, cursor?: string) {
  return useQuery({
    queryKey: [...chave(id), situacao, cursor ?? ""],
    placeholderData: keepPreviousData,
    queryFn: async () =>
      exigirDoHistorico(
        await cliente.GET("/v1/historico/fotografias/{id}/revisao", {
          params: { path: { id }, query: { situacao, cursor, tamanho: TAMANHO_DA_PAGINA } },
        }),
      ),
  });
}

export function useRevisar(id: string) {
  const qc = useQueryClient();
  return useMutation<
    { revisados: number; versaoPermissoes: number },
    ErroDoHistorico,
    PedidoDeRevisao
  >({
    mutationFn: async (corpo) =>
      exigirDoHistorico(
        await cliente.POST("/v1/historico/fotografias/{id}/revisao", {
          params: { path: { id }, header: { "Idempotency-Key": crypto.randomUUID() } },
          body: corpo,
        }),
        {
          409: "Outra pessoa mudou as permissões enquanto você revisava. Recarregue a lista e refaça a seleção.",
          413: "Lote grande demais. Revise até 200 registros por vez.",
        },
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: chave(id) });
      void qc.invalidateQueries({ queryKey: chavesDoHistorico.permissoes(id) });
    },
    retry: false,
  });
}
