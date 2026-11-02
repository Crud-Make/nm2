import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Pagina = paths["/v1/honorarios"]["get"]["responses"]["200"]["content"]["application/json"];
export type Honorario = Pagina["itens"][number];
export type Parcela = Honorario["parcelas"][number];

const chaves = { raiz: ["honorarios"] as const };

function useInvalidar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export function useHonorarios(busca: string) {
  return useInfiniteQuery({
    queryKey: [...chaves.raiz, busca] as const,
    initialPageParam: 1,
    placeholderData: keepPreviousData,
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/honorarios", {
          params: { query: { busca: busca === "" ? undefined : busca, pagina: pageParam } },
        }),
        "listar honorários",
      ),
    getNextPageParam: (ultima, paginas) => {
      if (ultima.itens.length === 0) return undefined;
      const vistos = paginas.reduce((n, p) => n + p.itens.length, 0);
      return vistos < ultima.total ? paginas.length + 1 : undefined;
    },
  });
}

export function useBaixarParcela() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/parcelas/{id}/baixar", { params: { path: { id } } }),
        "baixar parcela",
      ),
    onSuccess: invalidar,
  });
}

export function useReabrirParcela() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/parcelas/{id}/reabrir", { params: { path: { id } } }),
        "desfazer baixa",
      ),
    onSuccess: invalidar,
  });
}

export function mensagemDoErro(erro: unknown, padrao: string): string {
  if (!(erro instanceof ErroDaApi) || erro.titulo === undefined || erro.status >= 500)
    return padrao;
  return erro.titulo;
}
