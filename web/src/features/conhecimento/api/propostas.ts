import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type Proposta = components["schemas"]["PropostaConhecimento"];
export type Parecido = components["schemas"]["ConhecimentoParecido"];
export type Aprovacao =
  paths["/v1/conhecimento/propostas/{id}/aprovar"]["post"]["requestBody"]["content"]["application/json"];

export function usePropostas(historico: boolean) {
  return useQuery({
    queryKey: ["conhecimento", "propostas", historico],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conhecimento/propostas", { params: { query: { historico } } }),
        "listar propostas",
      ).itens,
  });
}

export function useParecidos(id: string) {
  return useQuery({
    queryKey: ["conhecimento", "parecidos", id],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conhecimento/propostas/{id}/parecidos", {
          params: { path: { id } },
        }),
        "ver o que já existe",
      ).itens,
  });
}

function useAoDecidir() {
  const queryClient = useQueryClient();
  // a aprovação muda também os materiais: a FAQ das correções volta a indexar
  return () => queryClient.invalidateQueries({ queryKey: ["conhecimento"] });
}

export function useAprovar(id: string) {
  const aoDecidir = useAoDecidir();
  return useMutation({
    mutationFn: async (body: Aprovacao) => {
      const { response, error } = await cliente.POST("/v1/conhecimento/propostas/{id}/aprovar", {
        params: { path: { id } },
        body,
      });
      if (!response.ok) throw new ErroDaApi(response.status, error?.title, "aprovar proposta");
    },
    onSuccess: aoDecidir,
  });
}

export function useRecusar(id: string) {
  const aoDecidir = useAoDecidir();
  return useMutation({
    mutationFn: async (motivo: string) => {
      const { response, error } = await cliente.POST("/v1/conhecimento/propostas/{id}/recusar", {
        params: { path: { id } },
        body: { motivo },
      });
      if (!response.ok) throw new ErroDaApi(response.status, error?.title, "recusar proposta");
    },
    onSuccess: aoDecidir,
  });
}
