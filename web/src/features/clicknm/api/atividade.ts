import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

type Esquemas = components["schemas"];
export type ItemAtividade = Esquemas["ItemAtividade"];
export type Comentario = Esquemas["ComentarioTarefa"];
export type Historico = Esquemas["HistoricoTarefa"];
export type Filtro = "tudo" | "comentarios" | "historico";

// sob ["clicknm"]: o aviso clicknm.mudou.v1 do tempo real também recarrega a atividade
export const chaveAtividade = (tarefaId: string) => ["clicknm", "atividade", tarefaId] as const;
// a ficha do painel é do front-b1; anexo e comentário mexem nela
export const chaveFicha = (tarefaId: string) => ["clicknm", "tarefa", tarefaId] as const;

async function lerAtividade(tarefaId: string, filtro: Filtro, antesDe: string | undefined) {
  const r = await cliente.GET("/v1/tarefas/{id}/atividade", {
    params: { path: { id: tarefaId }, query: { filtro, antesDe } },
  });
  return exigir(r, "ver a atividade da tarefa");
}

// 50 por vez, do mais novo para o mais velho; "carregar mais" pede os antes do último
export function useAtividade(tarefaId: string, filtro: Filtro) {
  return useInfiniteQuery({
    queryKey: [...chaveAtividade(tarefaId), filtro],
    queryFn: ({ pageParam }) => lerAtividade(tarefaId, filtro, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (ultima) => (ultima.temMais ? ultima.itens.at(-1)?.em : undefined),
  });
}

// comentário, resposta e anexo mudam a atividade, as respostas e a ficha
export function useRecarregarTarefa(tarefaId: string) {
  const qc = useQueryClient();
  return () =>
    Promise.all([
      qc.invalidateQueries({ queryKey: chaveAtividade(tarefaId) }),
      qc.invalidateQueries({ queryKey: ["clicknm", "comentarios", tarefaId] }),
      qc.invalidateQueries({ queryKey: chaveFicha(tarefaId) }),
    ]);
}
