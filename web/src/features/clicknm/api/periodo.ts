import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";
import type { EdicaoDaTarefa } from "./ficha";
import type { ConfigVisualizacao, DonoVisualizacao } from "./visualizacoes";

// datas sem hora (YYYY-MM-DD), como o contrato pede no periodo da consulta
export interface Periodo {
  de: string;
  ate: string;
}

// 055-D2: com periodo a consulta vem num grupo só (até 500 tarefas); o Gantt pede as dependências junto
export function useConsultaDoPeriodo(
  dono: DonoVisualizacao,
  config: ConfigVisualizacao,
  periodo: Periodo,
  comDependencias: boolean,
) {
  return useQuery({
    queryKey: [...chaves.consulta(dono, config), "periodo", periodo, comDependencias],
    queryFn: async () =>
      exigir(
        await cliente.POST("/v1/clicknm/consulta-tarefas", {
          body: { dono, config, periodo, comDependencias },
        }),
        "ver as tarefas do período",
      ),
    placeholderData: keepPreviousData,
  });
}

// o PATCH da tarefa, para quem muda a tarefa pelo id da linha (datas no Gantt, células na Tabela)
export function useMudarTarefa() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, corpo }: { id: string; corpo: EdicaoDaTarefa }) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", { params: { path: { id } }, body: corpo }),
        "mudar a tarefa",
      ),
    onSettled: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}
