import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Roteiro = components["schemas"]["Roteiro"];
export type ItemDoRoteiro = components["schemas"]["ItemRoteiro"];

const chaveDoRoteiro = (id: string) => ["minutonm", "roteiro", id] as const;

// geração Planejada: o roteiro que a IA montou e espera aprovação (spec 056, item 9)
export function useRoteiro(minutaId: string) {
  return useQuery({
    queryKey: chaveDoRoteiro(minutaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}/roteiro", {
          params: { path: { id: minutaId } },
        }),
        "ler roteiro",
      ),
  });
}

export function useSalvarRoteiro(minutaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: { versao: number; itens: ItemDoRoteiro[] }) =>
      exigir(
        await cliente.PUT("/v1/minutas/{id}/roteiro", {
          params: {
            path: { id: minutaId },
            header: { "Idempotency-Key": crypto.randomUUID() },
          },
          body,
        }),
        "salvar roteiro",
      ),
    onSuccess: (roteiro) =>
      queryClient.setQueryData(chaveDoRoteiro(minutaId), roteiro),
  });
}

// aprovar devolve a minuta em "gerando"; relê a minuta (aqui e no editor) e as listas
export function useAprovarRoteiro(minutaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (versao: number) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/roteiro/aprovar", {
          params: {
            path: { id: minutaId },
            header: { "Idempotency-Key": crypto.randomUUID() },
          },
          body: { versao },
        }),
        "aprovar roteiro",
      ),
    onSuccess: (minuta) => {
      queryClient.setQueryData(chaves.minuta(minutaId), minuta);
      return Promise.all([
        queryClient.invalidateQueries({ queryKey: chaves.tudo }),
        queryClient.invalidateQueries({ queryKey: ["minutas", minutaId] }),
      ]);
    },
  });
}

// 409: o roteiro mudou ou a minuta já saiu de aguardando_roteiro (aprovada em outra aba);
// relê o roteiro e a minuta (aqui e no editor) para a tela seguir o estado real
export function useRecarregarRoteiro(minutaId: string) {
  const queryClient = useQueryClient();
  return () =>
    Promise.all(
      [
        chaveDoRoteiro(minutaId),
        chaves.minuta(minutaId),
        ["minutas", minutaId],
      ].map((queryKey) => queryClient.invalidateQueries({ queryKey })),
    );
}
