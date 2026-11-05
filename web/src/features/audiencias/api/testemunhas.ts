import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { chaves as chavesDaAudiencia } from "./audiencias";

export type Testemunha = components["schemas"]["TestemunhaAudiencia"];
export type ContatoTestemunha = components["schemas"]["ContatoTestemunha"];
export type StatusTestemunha = components["schemas"]["StatusTestemunha"];
export type FichaDaTestemunha =
  paths["/v1/audiencias/{id}/testemunhas"]["post"]["requestBody"]["content"]["application/json"];
export type EdicaoDaTestemunha =
  paths["/v1/testemunhas/{id}"]["patch"]["requestBody"]["content"]["application/json"];
export type NovoContato =
  paths["/v1/testemunhas/{id}/contatos"]["post"]["requestBody"]["content"]["application/json"];

const chaves = {
  lista: (audienciaId: string) => ["audiencias", "testemunhas", audienciaId] as const,
  contatos: (testemunhaId: string) => ["audiencias", "contatos", testemunhaId] as const,
};

export function useTestemunhas(audienciaId: string) {
  return useQuery({
    queryKey: chaves.lista(audienciaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/audiencias/{id}/testemunhas", {
          params: { path: { id: audienciaId } },
        }),
        "listar testemunhas",
      ),
    select: (r) => r.itens,
  });
}

// testemunha mexe no semáforo e nos números do topo (spec 033, cenário 16)
function useRecarregar(audienciaId: string) {
  const queryClient = useQueryClient();
  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: chaves.lista(audienciaId) }),
      queryClient.invalidateQueries({ queryKey: chavesDaAudiencia.raiz }),
    ]);
}

export function useCriarTestemunha(audienciaId: string) {
  const recarregar = useRecarregar(audienciaId);
  return useMutation({
    mutationFn: async (ficha: FichaDaTestemunha) =>
      exigir(
        await cliente.POST("/v1/audiencias/{id}/testemunhas", {
          params: {
            path: { id: audienciaId },
            header: { "Idempotency-Key": crypto.randomUUID() },
          },
          body: ficha,
        }),
        "cadastrar testemunha",
      ),
    onSuccess: recarregar,
  });
}

export function useEditarTestemunha(audienciaId: string) {
  const recarregar = useRecarregar(audienciaId);
  return useMutation({
    mutationFn: async (p: { id: string; edicao: EdicaoDaTestemunha }) =>
      exigir(
        await cliente.PATCH("/v1/testemunhas/{id}", {
          params: { path: { id: p.id } },
          body: p.edicao,
        }),
        "editar testemunha",
      ),
    onSuccess: recarregar,
  });
}

export function useRemoverTestemunha(audienciaId: string) {
  const recarregar = useRecarregar(audienciaId);
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/testemunhas/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "remover testemunha");
    },
    onSuccess: recarregar,
  });
}

export function useContatos(testemunhaId: string) {
  return useQuery({
    queryKey: chaves.contatos(testemunhaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/testemunhas/{id}/contatos", {
          params: { path: { id: testemunhaId } },
        }),
        "listar contatos",
      ),
    select: (r) => r.itens,
  });
}

export function useRegistrarContato(testemunhaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (contato: NovoContato) =>
      exigir(
        await cliente.POST("/v1/testemunhas/{id}/contatos", {
          params: {
            path: { id: testemunhaId },
            header: { "Idempotency-Key": crypto.randomUUID() },
          },
          body: contato,
        }),
        "registrar contato",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.contatos(testemunhaId) }),
  });
}
