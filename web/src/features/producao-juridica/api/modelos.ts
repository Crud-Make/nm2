import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";

import { chaves } from "./chaves";
import type { CorpoModeloProducao, TipoProducao } from "./tipos";

export function useModelos(tipo: TipoProducao, busca: string) {
  const termo = busca.trim();
  return useQuery({
    queryKey: chaves.listaDeModelos(tipo, termo),
    queryFn: async () => {
      const query = termo === "" ? { tipo } : { tipo, busca: termo };
      const resposta = await cliente.GET("/v1/modelos-producao", { params: { query } });
      return exigir(resposta, "listar modelos").itens;
    },
  });
}

export function useMarcadores() {
  return useQuery({
    queryKey: chaves.marcadores,
    staleTime: Infinity,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/modelos-producao/marcadores"), "listar marcadores").itens,
  });
}

export function useSalvarModelo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, corpo }: { id?: string; corpo: CorpoModeloProducao }) =>
      id === undefined
        ? exigir(await cliente.POST("/v1/modelos-producao", { body: corpo }), "criar modelo")
        : exigir(
            await cliente.PATCH("/v1/modelos-producao/{id}", {
              params: { path: { id } },
              body: corpo,
            }),
            "editar modelo",
          ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}

export function useApagarModelo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/modelos-producao/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar modelo");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}

export function useFavoritar() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, favorito }: { id: string; favorito: boolean }) => {
      const opcoes = { params: { path: { id } } };
      const { response } = favorito
        ? await cliente.PUT("/v1/modelos-producao/{id}/favorito", opcoes)
        : await cliente.DELETE("/v1/modelos-producao/{id}/favorito", opcoes);
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "favoritar modelo");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}
