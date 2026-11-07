import { keepPreviousData, useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";
import { useReler } from "./comum";
import type { EdicaoDaTarefa } from "./ficha";
import type { TarefaNaLista } from "./tipos";
import type { ConfigVisualizacao, DonoVisualizacao } from "./visualizacoes";

export interface Periodo {
  de: string;
  ate: string;
}

// com periodo, a resposta vem num grupo só (até 500 tarefas): achatar não perde nada
export function useConsultaDoPeriodo(
  dono: DonoVisualizacao,
  config: ConfigVisualizacao,
  periodo: Periodo,
) {
  return useQuery({
    queryKey: [...chaves.consulta(dono, config), periodo],
    queryFn: async () => {
      const r = await cliente.POST("/v1/clicknm/consulta-tarefas", {
        body: { dono, config, periodo },
      });
      return exigir(r, "ver as tarefas").grupos.flatMap((g) => g.tarefas);
    },
    placeholderData: keepPreviousData,
  });
}

const VAZIO = ["prazo", "inicio"] as const;

// "sem data": o filtro da visualização mais prazo e início vazios (com ligação "ou" não dá para
// somar a condição, e a tela filtra o que vier)
function configSemData(config: ConfigVisualizacao): ConfigVisualizacao {
  const filtros = config.filtros ?? { ligacao: "e", condicoes: [] };
  if (filtros.ligacao !== "e") return config;
  const condicoes = [
    ...filtros.condicoes,
    ...VAZIO.map((campo) => ({ campo, operador: "vazio" as const })),
  ];
  return { ...config, filtros: { ...filtros, condicoes } };
}

export function semData(t: TarefaNaLista) {
  return t.prazo === undefined && t.inicio === undefined;
}

export function useTarefasSemData(dono: DonoVisualizacao, config: ConfigVisualizacao) {
  const semDatas = configSemData(config);
  return useQuery({
    queryKey: chaves.consulta(dono, semDatas),
    queryFn: async () => {
      const r = await cliente.POST("/v1/clicknm/consulta-tarefas", {
        body: { dono, config: semDatas },
      });
      return exigir(r, "ver as tarefas sem data")
        .grupos.flatMap((g) => g.tarefas)
        .filter(semData);
    },
  });
}

// o mesmo PATCH da ficha, com o id no momento de soltar
export function useMudarDatas() {
  return useMutation({
    mutationFn: async ({ id, corpo }: { id: string; corpo: EdicaoDaTarefa }) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", {
          params: { path: { id } },
          body: corpo,
        }),
        "mudar as datas da tarefa",
      ),
    onSettled: useReler(),
  });
}
