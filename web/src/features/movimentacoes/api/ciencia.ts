import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";

import { chaves } from "./movimentacoes";

export interface FiltroDeCiencia {
  ciencia: "pendente" | "dada";
  advogadoId?: string;
  tribunal?: string;
}

export function useMovimentacoesPorCiencia(filtro: FiltroDeCiencia) {
  return useInfiniteQuery({
    queryKey: [...chaves.raiz, "ciencia", filtro],
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/movimentacoes", {
          params: {
            query: {
              ciencia: filtro.ciencia,
              advogadoId: filtro.advogadoId,
              tribunal: filtro.tribunal,
              cursor: pageParam === "" ? undefined : pageParam,
            },
          },
        }),
        "listar movimentacoes",
      ),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximoCursor,
  });
}

export function usePorAdvogado() {
  return useQuery({
    queryKey: [...chaves.raiz, "por-advogado"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/movimentacoes/por-advogado"),
        "agrupar por advogado",
      ),
  });
}

// ciência mexe na fila, na contagem e no histórico: relê tudo da feature
function useAoMudar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export function useCiencia() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async ({ id, dar }: { id: string; dar: boolean }) => {
      const opcoes = { params: { path: { id } } };
      const resposta = dar
        ? await cliente.POST("/v1/movimentacoes/{id}/ciencia", opcoes)
        : await cliente.DELETE("/v1/movimentacoes/{id}/ciencia", opcoes);
      // 204 sem corpo: exigir() pede corpo, então confere só o status
      if (!resposta.response.ok)
        throw new ErroDaApi(
          resposta.response.status,
          undefined,
          dar ? "dar ciencia" : "desfazer ciencia",
        );
    },
    onSuccess: aoMudar,
  });
}

export function useCienciaEmLote() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (ids: string[]) =>
      exigir(
        await cliente.POST("/v1/movimentacoes/ciencia-em-lote", {
          body: { ids },
        }),
        "dar ciencia em lote",
      ),
    onSuccess: aoMudar,
  });
}
