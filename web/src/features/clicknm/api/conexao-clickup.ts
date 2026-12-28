import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { semCorpo } from "./comum";

export type ConexaoClickUp = components["schemas"]["ConexaoClickUp"];

const chave = [...chaves.raiz, "conexao-clickup"] as const;

// o token nunca volta da API: só os 4 últimos caracteres (spec 102, cenário 12)
export function useConexaoClickUp() {
  return useQuery({
    queryKey: chave,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clicknm/importacoes/conexao"), "ver o token do ClickUp"),
  });
}

// o token entra pelo fecho, não pelas variáveis: o cache de mutações do TanStack é global
export function useGuardarToken(token: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.PUT("/v1/clicknm/importacoes/conexao", { body: { token } }),
        "guardar o token do ClickUp",
      ),
    onSuccess: (conexao) => queryClient.setQueryData(chave, conexao),
  });
}

export function useRemoverToken() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/importacoes/conexao"),
        "remover o token do ClickUp",
      ),
    onSuccess: () => queryClient.setQueryData<ConexaoClickUp>(chave, { cadastrada: false }),
  });
}
