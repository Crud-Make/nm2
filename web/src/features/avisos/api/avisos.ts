import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Aviso = components["schemas"]["Aviso"];
export type StatusDoAviso = Aviso["status"];

// polling de 30 s (spec 013, critério 3); no erro o TanStack mantém o último dado
const INTERVALO = 30_000;

export function useContagemDeAvisos() {
  return useQuery({
    queryKey: chaves.contagem,
    refetchInterval: INTERVALO,
    queryFn: async () => exigir(await cliente.GET("/v1/avisos/contagem"), "contar avisos").abertos,
  });
}

export function useAvisos(status: StatusDoAviso) {
  return useQuery({
    queryKey: chaves.lista(status),
    refetchInterval: INTERVALO,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/avisos", { params: { query: { status } } }), "listar avisos")
        .itens,
  });
}

function useInvalidarAvisos() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.todas });
}

export function useMudarStatusDoAviso() {
  const invalidar = useInvalidarAvisos();
  return useMutation({
    mutationFn: async ({ id, status }: { id: string; status: StatusDoAviso }) =>
      exigir(
        await cliente.PATCH("/v1/avisos/{id}", { params: { path: { id } }, body: { status } }),
        "mudar status do aviso",
      ),
    onSettled: invalidar,
  });
}

export function useResolverTodosOsAvisos() {
  const invalidar = useInvalidarAvisos();
  return useMutation({
    mutationFn: async () =>
      exigir(await cliente.POST("/v1/avisos/resolver-todos"), "resolver todos os avisos"),
    onSettled: invalidar,
  });
}

export function useMeuId() {
  return useQuery({
    queryKey: ["avisos", "eu"],
    staleTime: Infinity,
    queryFn: async () => exigir(await cliente.GET("/v1/eu"), "ler sessão").id,
  });
}
