import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Proposta = components["schemas"]["Proposta"];

type Status = Proposta["status"];

async function listar(status: Status, conversaId?: string) {
  const query = conversaId === undefined ? { status } : { status, conversaId };
  return exigir(await cliente.GET("/v1/propostas", { params: { query } }), "listar propostas")
    .itens;
}

function juntar(executando: Proposta[], abertas: Proposta[]) {
  const ids = new Set(executando.map((p) => p.id));
  return [...executando, ...abertas.filter((p) => !ids.has(p.id))];
}

export function usePropostasDaConversa(conversaId: string) {
  return useQuery({
    queryKey: chaves.daConversa(conversaId),
    queryFn: async () =>
      juntar(await listar("executando", conversaId), await listar("aberta", conversaId)),
  });
}

export function usePropostasEmAberto() {
  return useQuery({
    queryKey: chaves.emAberto,
    queryFn: async () => juntar(await listar("executando"), await listar("aberta")),
  });
}

function useInvalidar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.todas });
}

// Uma chave por proposta: repetir "Aprovar" depois de erro de rede manda a mesma chave e não executa duas vezes.
const chavesDeAprovacao = new Map<string, string>();

function chaveDaAprovacao(id: string): string {
  const existente = chavesDeAprovacao.get(id);
  if (existente !== undefined) return existente;
  const nova = crypto.randomUUID();
  chavesDeAprovacao.set(id, nova);
  return nova;
}

export function useAprovarProposta() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/propostas/{id}/aprovar", {
          params: { path: { id }, header: { "Idempotency-Key": chaveDaAprovacao(id) } },
        }),
        "aprovar proposta",
      ),
    onSuccess: (_resposta, id) => chavesDeAprovacao.delete(id),
    onSettled: invalidar,
  });
}

export function useRecusarProposta() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, motivo }: { id: string; motivo: string }) =>
      exigir(
        await cliente.POST("/v1/propostas/{id}/recusar", {
          params: { path: { id } },
          body: motivo === "" ? {} : { motivo },
        }),
        "recusar proposta",
      ),
    onSettled: invalidar,
  });
}
