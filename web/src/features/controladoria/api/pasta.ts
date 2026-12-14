import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type Pasta = components["schemas"]["PastaCliente"];
export type Urgencia = components["schemas"]["UrgenciaCliente"];
export type EdicaoDaPasta = NonNullable<
  paths["/v1/clientes/{id}"]["patch"]["requestBody"]
>["content"]["application/json"];

const chaveDaPasta = (id: string) => ["controladoria", "pasta", id] as const;

export function usePasta(id: string) {
  return useQuery({
    queryKey: chaveDaPasta(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}", { params: { path: { id } } }),
        "ver pasta",
      ),
    retry: (falhas, erro) =>
      !(erro instanceof ErroDaApi && erro.status === 404) && falhas < 2,
  });
}

// grava ao sair do campo; a lista e os números do topo se redesenham (cenários 16 e 17)
export function useEditarPasta() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, campos }: { id: string; campos: EdicaoDaPasta }) =>
      exigir(
        await cliente.PATCH("/v1/clientes/{id}", {
          params: { path: { id } },
          body: campos,
        }),
        "editar pasta",
      ),
    onSuccess: (pasta) => {
      queryClient.setQueryData(chaveDaPasta(pasta.id), pasta);
      void queryClient.invalidateQueries({
        queryKey: ["controladoria", "atividade", pasta.id],
      });
      void queryClient.invalidateQueries({
        queryKey: ["controladoria", "carteira"],
      });
      void queryClient.invalidateQueries({
        queryKey: ["controladoria", "resumo"],
      });
    },
  });
}

// 422 traz no title o campo errado, em português (falha 44)
export function mensagemDeGravacao(erro: unknown) {
  if (
    erro instanceof ErroDaApi &&
    erro.status === 422 &&
    erro.titulo !== undefined
  ) {
    return `Não salvou: ${erro.titulo}`;
  }
  return "Não salvou. Confira a conexão e saia do campo de novo.";
}

export function useBuscarContatos(termo: string) {
  return useQuery({
    queryKey: ["controladoria", "contatos", termo],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos", {
          params: { query: { busca: termo } },
        }),
        "buscar contatos",
      ).itens,
    enabled: termo.length >= 2,
  });
}

function useLigacao(metodo: "PUT" | "DELETE", pastaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (contatoId: string) => {
      const params = { path: { id: pastaId, contatoId } };
      const { response, error } =
        metodo === "PUT"
          ? await cliente.PUT("/v1/clientes/{id}/contatos/{contatoId}", {
              params,
            })
          : await cliente.DELETE("/v1/clientes/{id}/contatos/{contatoId}", {
              params,
            });
      if (!response.ok)
        throw new ErroDaApi(response.status, error?.title, "ligar contato");
    },
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaveDaPasta(pastaId) }),
  });
}

export const useLigarContato = (pastaId: string) => useLigacao("PUT", pastaId);
export const useDesligarContato = (pastaId: string) =>
  useLigacao("DELETE", pastaId);
