import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";
import { chaveNova, semCorpo, useReler } from "./comum";

export interface DadosDaTag {
  nome: string;
  cor: string;
}

export interface DadosDoTipo {
  nome: string;
  icone?: string;
}

// sem espaço (a árvore ainda carregando), espera
export function useTagsDoEspaco(espacoId: string | undefined) {
  return useQuery({
    queryKey: chaves.tags(espacoId ?? ""),
    enabled: espacoId !== undefined,
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/espacos/{id}/tags", {
        params: { path: { id: espacoId ?? "" } },
      });
      return exigir(r, "ver as tags").itens;
    },
  });
}

export function useTiposDeTarefa() {
  return useQuery({
    queryKey: chaves.tiposTarefa,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clicknm/tipos-tarefa"), "ver os tipos de tarefa").itens,
  });
}

const tags = {
  criar: async ({ espacoId, ...corpo }: DadosDaTag & { espacoId: string }) =>
    exigir(
      await cliente.POST("/v1/clicknm/espacos/{id}/tags", {
        params: { path: { id: espacoId }, header: chaveNova() },
        body: corpo,
      }),
      "criar tag",
    ),
  editar: async ({ id, ...corpo }: Partial<DadosDaTag> & { id: string }) =>
    exigir(
      await cliente.PATCH("/v1/clicknm/tags/{id}", { params: { path: { id } }, body: corpo }),
      "editar tag",
    ),
  apagar: async (id: string) =>
    semCorpo(
      await cliente.DELETE("/v1/clicknm/tags/{id}", { params: { path: { id } } }),
      "apagar tag",
    ),
};

const tipos = {
  criar: async (corpo: DadosDoTipo) =>
    exigir(
      await cliente.POST("/v1/clicknm/tipos-tarefa", {
        params: { header: chaveNova() },
        body: corpo,
      }),
      "criar tipo",
    ),
  editar: async ({ id, nome, icone }: DadosDoTipo & { id: string }) =>
    exigir(
      await cliente.PATCH("/v1/clicknm/tipos-tarefa/{id}", {
        params: { path: { id } },
        body: { nome, icone: icone === undefined || icone === "" ? null : icone },
      }),
      "editar tipo",
    ),
  apagar: async (id: string) =>
    semCorpo(
      await cliente.DELETE("/v1/clicknm/tipos-tarefa/{id}", { params: { path: { id } } }),
      "apagar tipo",
    ),
};

// apagar tag ou tipo mexe nas tarefas que usavam: relê tudo do ClickNM
export function useCadastroDeTags() {
  const reler = useReler();
  return {
    criar: useMutation({ mutationFn: tags.criar, onSuccess: reler }),
    editar: useMutation({ mutationFn: tags.editar, onSuccess: reler }),
    apagar: useMutation({ mutationFn: tags.apagar, onSuccess: reler }),
  };
}

export function useCadastroDeTipos() {
  const reler = useReler();
  const queryClient = useQueryClient();
  const relerTipos = () => queryClient.invalidateQueries({ queryKey: chaves.tiposTarefa });
  return {
    criar: useMutation({ mutationFn: tipos.criar, onSuccess: relerTipos }),
    editar: useMutation({ mutationFn: tipos.editar, onSuccess: relerTipos }),
    apagar: useMutation({ mutationFn: tipos.apagar, onSuccess: reler }),
  };
}
