import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type Consulta = NonNullable<paths["/v1/conteudos-marketing"]["get"]["parameters"]["query"]>;
export type NovoConteudo =
  paths["/v1/conteudos-marketing"]["post"]["requestBody"]["content"]["application/json"];
export type Edicao =
  paths["/v1/conteudos-marketing/{id}"]["patch"]["requestBody"]["content"]["application/json"];

export const chaves = {
  raiz: ["conteudos-marketing"] as const,
  lista: (filtros: Consulta) => ["conteudos-marketing", filtros] as const,
};

function useInvalidar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

// o 409 é a corrida: outra pessoa mudou a situação; a lista precisa reler
function aoConflito(aoMudar: () => void) {
  return (erro: unknown) => {
    if (erro instanceof ErroDaApi && erro.status === 409) aoMudar();
  };
}

export function textoDoErro(erro: unknown, reserva: string): string {
  return erro instanceof ErroDaApi && erro.titulo !== undefined ? erro.titulo : reserva;
}

export function useConteudos(filtros: Consulta) {
  return useQuery({
    queryKey: chaves.lista(filtros),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conteudos-marketing", { params: { query: filtros } }),
        "listar conteúdos",
      ),
  });
}

// a mesma chave numa nova tentativa devolve o mesmo conteúdo (cenário 21)
export function useAnotarConteudo() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ novo, chave }: { novo: NovoConteudo; chave: string }) =>
      exigir(
        await cliente.POST("/v1/conteudos-marketing", {
          body: novo,
          params: { header: { "Idempotency-Key": chave } },
        }),
        "anotar conteúdo",
      ),
    onSuccess: aoMudar,
  });
}

export function useEditarConteudo() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, edicao }: { id: string; edicao: Edicao }) =>
      exigir(
        await cliente.PATCH("/v1/conteudos-marketing/{id}", {
          params: { path: { id } },
          body: edicao,
        }),
        "editar conteúdo",
      ),
    onSuccess: aoMudar,
    onError: aoConflito(aoMudar),
  });
}

export function useConferirConteudo() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, observacao }: { id: string; observacao: string }) =>
      exigir(
        await cliente.POST("/v1/conteudos-marketing/{id}/conferir", {
          params: { path: { id } },
          body: { observacao },
        }),
        "conferir conteúdo",
      ),
    onSuccess: aoMudar,
    onError: aoConflito(aoMudar),
  });
}
