import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";

export type NovoTemplate =
  paths["/v1/templates"]["post"]["requestBody"]["content"]["application/json"];

// a Meta pode demorar a aprovar; a lista relê ao abrir a tela (a API também sincroniza a cada 30 min)
export function useTemplates() {
  return useQuery({
    queryKey: chaves.lista,
    refetchOnMount: "always",
    queryFn: async () => exigir(await cliente.GET("/v1/templates"), "listar templates").itens,
  });
}

export function useCriarTemplate() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: NovoTemplate) =>
      exigir(await cliente.POST("/v1/templates", { body }), "criar template"),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.lista }),
  });
}

export function useApagarTemplate() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/templates/{id}", { params: { path: { id } } });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar template");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.lista }),
  });
}
