import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { ErroComDetalhe, exigirComDetalhe } from "./problema";

export type PerfilEscrita = components["schemas"]["PerfilEscrita"];
export type PerfilEscritaEntrada =
  components["schemas"]["PerfilEscritaEntrada"];
export type CamposPerfil = components["schemas"]["CamposPerfil"];

// os perfis de escrita do próprio advogado, por nome (spec 056, item 11)
export function usePerfis() {
  return useQuery({
    queryKey: chaves.perfis,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/perfis-escrita"), "listar perfis").itens,
  });
}

function useInvalidarPerfis() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.perfis });
}

// sem id cria (a chave vale para um formulário: repetir após erro devolve o mesmo); com id troca tudo
export function useSalvarPerfil() {
  const invalidar = useInvalidarPerfis();
  return useMutation({
    mutationFn: async (p: {
      id?: string;
      entrada: PerfilEscritaEntrada;
      chave: string;
    }) => {
      if (p.id === undefined) {
        const body = { ...p.entrada, chaveIdempotencia: p.chave };
        return exigirComDetalhe(
          await cliente.POST("/v1/perfis-escrita", { body }),
          "criar perfil",
        );
      }
      const params = { path: { id: p.id } };
      return exigirComDetalhe(
        await cliente.PUT("/v1/perfis-escrita/{id}", {
          params,
          body: p.entrada,
        }),
        "editar perfil",
      );
    },
    onSettled: invalidar,
  });
}

export function useApagarPerfil() {
  const invalidar = useInvalidarPerfis();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/perfis-escrita/{id}", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroComDetalhe(response.status, undefined, "apagar perfil");
    },
    onSettled: invalidar,
  });
}

// "Criar com IA": a proposta não é gravada; preenche o formulário para ajustar e salvar
export function useProporPerfil() {
  return useMutation({
    mutationFn: async (pecaIds: string[]) =>
      exigirComDetalhe(
        await cliente.POST("/v1/perfis-escrita/assistente", {
          body: { pecaIds },
        }),
        "propor perfil",
      ),
  });
}

// 404 do POST /v1/minutas com title "perfil nao encontrado": o perfil escolhido foi apagado
export const perfilSumiu = (erro: unknown): boolean =>
  erro instanceof ErroDaApi &&
  erro.status === 404 &&
  erro.titulo === "perfil nao encontrado";
