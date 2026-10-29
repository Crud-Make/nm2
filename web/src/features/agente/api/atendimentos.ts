import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Atendimento = components["schemas"]["Atendimento"];
export type AtendimentoDetalhe = components["schemas"]["AtendimentoDetalhe"];
export type MensagemDoAtendimento = components["schemas"]["MensagemDoAtendimento"];
export type ResumoAtendimentos = components["schemas"]["ResumoAtendimentos"];
export type Resultado = Atendimento["resultado"];
export type FiltroDeResultado = Exclude<Resultado, "em_andamento">;

export interface FiltrosDosAtendimentos {
  resultado?: FiltroDeResultado;
  conversa?: string;
  // id do agente criado aberto: só os atendimentos dele (spec 029); ausente = o escritório inteiro
  agente?: string;
}

const chaves = {
  resumo: (agente: string | undefined) => ["atendimentos", "resumo", agente] as const,
  lista: (filtros: FiltrosDosAtendimentos) => ["atendimentos", "lista", filtros] as const,
  item: (id: string) => ["atendimentos", "item", id] as const,
};

export function useResumoDosAtendimentos(agente: string | undefined) {
  return useQuery({
    queryKey: chaves.resumo(agente),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/atendimentos/resumo", { params: { query: { agente } } }),
        "resumir atendimentos",
      ),
  });
}

// 50 por página, o mais novo primeiro; "proximo" ausente = última página
export function useAtendimentos({ resultado, conversa, agente }: FiltrosDosAtendimentos) {
  return useInfiniteQuery({
    queryKey: chaves.lista({ resultado, conversa, agente }),
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/atendimentos", {
          params: {
            query: {
              resultado,
              conversa,
              agente,
              depois: pageParam === "" ? undefined : pageParam,
            },
          },
        }),
        "listar atendimentos",
      ),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximo,
    placeholderData: keepPreviousData,
  });
}

export function useAtendimento(id: string) {
  return useQuery({
    queryKey: chaves.item(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/atendimentos/{id}", { params: { path: { id } } }),
        "ver atendimento",
      ),
  });
}
