import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Alteracao = components["schemas"]["AlteracaoMinuta"];
export type Decisao = "aceitar" | "recusar";

const chaveDasAlteracoes = (id: string) =>
  ["minutas", id, "alteracoes"] as const;

// `respondidas` entra na chave: cada resposta nova do chat relê as alterações que ela propôs
export function useAlteracoes(id: string, respondidas: number) {
  return useQuery({
    queryKey: [...chaveDasAlteracoes(id), respondidas],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}/alteracoes", {
          params: { path: { id } },
        }),
        "listar alterações",
      ).itens,
  });
}

// aceitar grava versão nova: relê a minuta, as versões, as citações e as alterações
function useInvalidarMinuta(id: string) {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: ["minutas", id] });
}

// 409: a versão mudou depois da proposta (a alteração fica vencida) ou já foi decidida de outro jeito
export function useDecidirAlteracao(id: string) {
  const invalidar = useInvalidarMinuta(id);
  return useMutation({
    mutationFn: async ({ aid, decisao }: { aid: string; decisao: Decisao }) =>
      exigir(
        await cliente.PUT("/v1/minutas/{id}/alteracoes/{aid}", {
          params: { path: { id, aid } },
          body: { decisao },
        }),
        "decidir alteração",
      ),
    onSettled: invalidar,
  });
}

// aceitar todas grava uma versão só; 409 = minuta que não está pronta
export function useDecidirTodas(id: string) {
  const invalidar = useInvalidarMinuta(id);
  return useMutation({
    mutationFn: async (decisao: Decisao) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/alteracoes/decidir-todas", {
          params: { path: { id } },
          body: { decisao },
        }),
        "decidir todas as alterações",
      ),
    onSettled: invalidar,
  });
}
