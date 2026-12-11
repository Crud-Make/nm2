import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { detalheDe, ErroComDetalhe, exigirComDetalhe } from "./problema";

export type PromptMinuta = components["schemas"]["PromptMinuta"];
export type PromptMinutaEntrada = components["schemas"]["PromptMinutaEntrada"];
export type EscopoDoPrompt = PromptMinuta["escopo"];

// os meus, os compartilhados pela equipe e os do escritório, por nome (spec 056, item 20);
// `ligada` deixa o "/" da caixa buscar só quando abre
export function usePrompts(ligada = true) {
  return useQuery({
    queryKey: chaves.prompts,
    enabled: ligada,
    queryFn: listarPrompts,
  });
}

export const listarPrompts = async () =>
  exigirComDetalhe(await cliente.GET("/v1/prompts-minuta"), "listar prompts")
    .itens;

function useInvalidarPrompts() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.prompts });
}

// sem id cria (a chave vale para um formulário: repetir após erro devolve o mesmo); com id troca tudo
export function useSalvarPrompt() {
  const invalidar = useInvalidarPrompts();
  return useMutation({
    mutationFn: async (p: {
      id?: string;
      entrada: PromptMinutaEntrada;
      chave: string;
    }) => {
      if (p.id === undefined) {
        const body = { ...p.entrada, chaveIdempotencia: p.chave };
        return exigirComDetalhe(
          await cliente.POST("/v1/prompts-minuta", { body }),
          "criar prompt",
        );
      }
      const params = { path: { id: p.id } };
      return exigirComDetalhe(
        await cliente.PUT("/v1/prompts-minuta/{id}", {
          params,
          body: p.entrada,
        }),
        "editar prompt",
      );
    },
    onSettled: invalidar,
  });
}

export function useApagarPrompt() {
  const invalidar = useInvalidarPrompts();
  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await cliente.DELETE(
        "/v1/prompts-minuta/{id}",
        {
          params: { path: { id } },
        },
      );
      if (!response.ok)
        throw new ErroComDetalhe(
          response.status,
          detalheDe(error),
          "apagar prompt",
        );
    },
    onSettled: invalidar,
  });
}
