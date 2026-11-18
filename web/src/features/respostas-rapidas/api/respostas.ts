import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type RespostaRapida = components["schemas"]["RespostaRapida"];
export type NovaResposta =
  paths["/v1/respostas-rapidas"]["post"]["requestBody"]["content"]["application/json"];
export type EdicaoDaResposta = NonNullable<
  paths["/v1/respostas-rapidas/{id}"]["patch"]["requestBody"]
>["content"]["application/json"];

const LISTA = ["respostas-rapidas", "gestao"] as const;

export function useRespostas() {
  return useQuery({
    queryKey: LISTA,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/respostas-rapidas"), "listar respostas rápidas").itens,
  });
}

// a mesma chave numa nova tentativa devolve a mesma resposta (spec 059, regra 13)
export function useCriarResposta() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ nova, chave }: { nova: NovaResposta; chave: string }) =>
      exigir(
        await cliente.POST("/v1/respostas-rapidas", {
          body: nova,
          params: { header: { "Idempotency-Key": chave } },
        }),
        "criar resposta rápida",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: LISTA }),
  });
}

export function useEditarResposta(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (edicao: EdicaoDaResposta) =>
      exigir(
        await cliente.PATCH("/v1/respostas-rapidas/{id}", {
          params: { path: { id } },
          body: edicao,
        }),
        "editar resposta rápida",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: LISTA }),
  });
}

export function useApagarResposta(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const { response } = await cliente.DELETE("/v1/respostas-rapidas/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar resposta rápida");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: LISTA }),
  });
}
