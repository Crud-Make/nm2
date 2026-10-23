import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

export const chaves = {
  raiz: ["movimentacoes"] as const,
  lista: (semCliente: boolean) => ["movimentacoes", "lista", { semCliente }] as const,
  item: (id: string) => ["movimentacoes", "item", id] as const,
  contatos: (busca: string) => ["movimentacoes", "contatos", busca] as const,
};

export function useMovimentacoes(semCliente: boolean) {
  return useInfiniteQuery({
    queryKey: chaves.lista(semCliente),
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/movimentacoes", {
          params: {
            query: {
              semCliente: semCliente ? true : undefined,
              cursor: pageParam === "" ? undefined : pageParam,
            },
          },
        }),
        "listar movimentacoes",
      ),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximoCursor,
    placeholderData: keepPreviousData,
  });
}

export function useMovimentacao(id: string) {
  return useQuery({
    queryKey: chaves.item(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/movimentacoes/{id}", { params: { path: { id } } }),
        "ver movimentacao",
      ),
  });
}

export function useContatos(busca: string) {
  return useQuery({
    queryKey: chaves.contatos(busca),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos", { params: { query: { busca } } }),
        "buscar contatos",
      ),
    enabled: busca.length >= 2,
  });
}

// o processo é do cliente: ligar relê a lista e todos os detalhes
export function useLigar(processoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (contatoId: string) =>
      exigir(
        await cliente.PUT("/v1/processos/{id}/contato", {
          params: { path: { id: processoId } },
          body: { contatoId },
        }),
        "ligar processo ao cliente",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}
