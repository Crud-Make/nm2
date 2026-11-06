import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import type { Comentario } from "./atividade";
import { useRecarregarTarefa } from "./atividade";

export type Emoji = NonNullable<Comentario["reacoes"]>[number]["emoji"];
type RotaDoComentario = paths["/v1/clicknm/comentarios/{id}"];
export type MudancaDoComentario =
  RotaDoComentario["patch"]["requestBody"]["content"]["application/json"];
export type NovoComentario =
  paths["/v1/tarefas/{id}/comentarios"]["post"]["requestBody"]["content"]["application/json"];

// os 7 emojis rápidos do chat (contrato: enum de /reacoes/{emoji})
export const EMOJIS: readonly Emoji[] = ["👍", "❤️", "😂", "👏", "⚠️", "✅", "👀"]; // unslop-ignore: é o dado da reação (contrato), não ícone

// quem está logado: editar e apagar só aparecem no comentário da própria pessoa
export function useEu() {
  return useQuery({
    queryKey: ["clicknm", "eu"],
    staleTime: Infinity,
    queryFn: async () => exigir(await cliente.GET("/v1/eu"), "ler sessão"),
  });
}

export function useRespostas(tarefaId: string, paiId: string, ativo: boolean) {
  return useQuery({
    queryKey: ["clicknm", "comentarios", tarefaId, paiId],
    enabled: ativo,
    queryFn: async () => {
      const params = { path: { id: tarefaId }, query: { paiId } };
      const r = await cliente.GET("/v1/tarefas/{id}/comentarios", { params });
      return exigir(r, "ver as respostas").itens;
    },
  });
}

export function useComentar(tarefaId: string) {
  const recarregar = useRecarregarTarefa(tarefaId);
  return useMutation({
    mutationFn: async (p: { corpo: NovoComentario; chave: string }) => {
      const params = { path: { id: tarefaId }, header: { "Idempotency-Key": p.chave } };
      const r = await cliente.POST("/v1/tarefas/{id}/comentarios", { params, body: p.corpo });
      return exigir(r, "comentar");
    },
    onSuccess: recarregar,
  });
}

export function useMudarComentario(tarefaId: string) {
  const recarregar = useRecarregarTarefa(tarefaId);
  return useMutation({
    mutationFn: async (p: { id: string; mudanca: MudancaDoComentario }) => {
      const params = { path: { id: p.id } };
      const r = await cliente.PATCH("/v1/clicknm/comentarios/{id}", { params, body: p.mudanca });
      return exigir(r, "alterar o comentário");
    },
    onSuccess: recarregar,
  });
}

export function useApagarComentario(tarefaId: string) {
  const recarregar = useRecarregarTarefa(tarefaId);
  return useMutation({
    mutationFn: async (id: string) => {
      const opcoes = { params: { path: { id } } };
      const { response } = await cliente.DELETE("/v1/clicknm/comentarios/{id}", opcoes);
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar o comentário");
    },
    onSuccess: recarregar,
  });
}

// a mesma reação de novo tira: quem chama diz se já tinha
export function useReagirComentario(tarefaId: string) {
  const recarregar = useRecarregarTarefa(tarefaId);
  return useMutation({
    mutationFn: async (p: { id: string; emoji: Emoji; tirar: boolean }) => {
      const opcoes = { params: { path: { id: p.id, emoji: p.emoji } } };
      const r = p.tirar
        ? await cliente.DELETE("/v1/clicknm/comentarios/{id}/reacoes/{emoji}", opcoes)
        : await cliente.PUT("/v1/clicknm/comentarios/{id}/reacoes/{emoji}", opcoes);
      return exigir(r, "reagir");
    },
    onSuccess: recarregar,
  });
}
