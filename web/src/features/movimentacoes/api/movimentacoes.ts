import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

export interface FiltroDaLista {
  semCliente: boolean;
  leitura?: "naoLidas";
  prazo?: "com";
  caixaId?: string;
}

export const chaves = {
  raiz: ["movimentacoes"] as const,
  lista: (filtro: FiltroDaLista) => ["movimentacoes", "lista", filtro] as const,
  item: (id: string) => ["movimentacoes", "item", id] as const,
  contatos: (busca: string) => ["movimentacoes", "contatos", busca] as const,
};

export function useMovimentacoes(filtro: FiltroDaLista) {
  return useInfiniteQuery({
    queryKey: chaves.lista(filtro),
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/movimentacoes", {
          params: {
            query: {
              semCliente: filtro.semCliente ? true : undefined,
              leitura: filtro.leitura,
              prazo: filtro.prazo,
              caixaId: filtro.caixaId,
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

// as caixas de e-mail dos advogados, só para o filtro por caixa (spec 069, cenário 6)
export function useCaixasDeEmail() {
  return useQuery({
    queryKey: ["movimentacoes", "caixas"],
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conexoes/outlook/caixas"), "listar caixas").caixas,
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
