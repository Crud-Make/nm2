import {
  keepPreviousData,
  queryOptions,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, semCorpo, useReler, type Corpo } from "./comum";
import type { Posicao } from "./tipos";

type Esquemas = components["schemas"];

export type Visualizacao = Esquemas["Visualizacao"];
export type TipoVisualizacao = Esquemas["TipoVisualizacao"];
export type DonoVisualizacao = Esquemas["DonoVisualizacao"];
export type ConfigVisualizacao = Esquemas["ConfigVisualizacao"];
export type CondicaoFiltro = Esquemas["CondicaoFiltro"];
export type ColunaVisualizacao = Esquemas["ColunaVisualizacao"];
export type OrdenacaoVisualizacao = Esquemas["OrdenacaoVisualizacao"];
export type GrupoConsulta = Esquemas["GrupoConsulta"];
export type ResultadoConsulta = Esquemas["ResultadoConsulta"];
export type NovaVisualizacao = Corpo<"/v1/clicknm/visualizacoes", "post">;
export type MudancaDaVisualizacao = Corpo<"/v1/clicknm/visualizacoes/{id}", "patch">;

// as mesmas props para a Lista e o Quadro: a aba troca um pelo outro
export interface PropsDaVisualizacao {
  dono: DonoVisualizacao;
  config: ConfigVisualizacao;
  aoAbrirTarefa: (tarefaId: string) => void;
}

// a mesma consulta serve a página do nó e a busca do painel pelo id (055-I2)
export const visualizacoesDo = (dono: DonoVisualizacao) =>
  queryOptions({
    queryKey: chaves.visualizacoes(dono),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/visualizacoes", {
          params: { query: { donoTipo: dono.tipo, donoId: dono.id } },
        }),
        "ver as visualizações",
      ).itens,
  });

export function useVisualizacoes(dono: DonoVisualizacao) {
  return useQuery(visualizacoesDo(dono));
}

// o destino do aviso painel_mencao: a visualização pelo id, com o dono, para montar o link direto
export const visualizacaoPorId = (id: string) =>
  queryOptions({
    queryKey: chaves.visualizacao(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/visualizacoes/{id}", { params: { path: { id } } }),
        "ver a visualização",
      ),
  });

export function useCriarVisualizacao() {
  return useMutation({
    mutationFn: async (corpo: NovaVisualizacao) =>
      exigir(
        await cliente.POST("/v1/clicknm/visualizacoes", {
          params: { header: chaveNova() },
          body: corpo,
        }),
        "criar a visualização",
      ),
    onSettled: useReler(),
  });
}

export function useEditarVisualizacao() {
  return useMutation({
    mutationFn: async ({ id, ...corpo }: MudancaDaVisualizacao & { id: string }) =>
      exigir(
        await cliente.PATCH("/v1/clicknm/visualizacoes/{id}", {
          params: { path: { id } },
          body: corpo,
        }),
        "salvar a visualização",
      ),
    onSettled: useReler(),
  });
}

export function useApagarVisualizacao() {
  return useMutation({
    mutationFn: async (id: string) =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/visualizacoes/{id}", { params: { path: { id } } }),
        "apagar a visualização",
      ),
    onSettled: useReler(),
  });
}

export async function consultarTarefas(
  dono: DonoVisualizacao,
  config: ConfigVisualizacao,
  grupo?: string,
  pagina?: number,
) {
  const r = await cliente.POST("/v1/clicknm/consulta-tarefas", {
    body: { dono, config, grupo, pagina },
  });
  return exigir(r, "ver as tarefas");
}

// a mesma rota serve a visualização salva e a mudada e ainda não salva
export function useConsultaTarefas(dono: DonoVisualizacao, config: ConfigVisualizacao) {
  return useQuery({
    queryKey: chaves.consulta(dono, config),
    queryFn: () => consultarTarefas(dono, config),
    placeholderData: keepPreviousData,
  });
}

const POR_PAGINA_DO_GRUPO = 200;

// "carregar mais" de um grupo: só busca depois de pedido (ativo), 200 por página
export function useMaisDoGrupo(
  dono: DonoVisualizacao,
  config: ConfigVisualizacao,
  grupo: string,
  ativo: boolean,
) {
  return useInfiniteQuery({
    queryKey: [...chaves.consulta(dono, config), "grupo", grupo],
    queryFn: ({ pageParam }) => consultarTarefas(dono, config, grupo, pageParam),
    initialPageParam: 1,
    getNextPageParam: (ultima, paginas) =>
      (ultima.grupos[0]?.tarefas.length ?? 0) < POR_PAGINA_DO_GRUPO
        ? undefined
        : paginas.length + 1,
    enabled: ativo,
  });
}

export interface MovimentoDaTarefa {
  tarefaId: string;
  statusId: string;
  posicao?: Posicao;
}

export function useMoverTarefa() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ tarefaId, statusId, posicao }: MovimentoDaTarefa) =>
      exigir(
        await cliente.PUT("/v1/clicknm/tarefas/{id}/lugar", {
          params: { path: { id: tarefaId }, header: chaveNova() },
          body: { statusId, posicao },
        }),
        "mudar a tarefa de lugar",
      ),
    onSettled: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}
