import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type Material = components["schemas"]["FonteConhecimento"];
export type Area = Material["areas"][number];
export type NovoMaterial =
  paths["/v1/conhecimento/fontes"]["post"]["requestBody"]["content"]["application/json"];
export type Edicao =
  paths["/v1/conhecimento/fontes/{id}"]["patch"]["requestBody"]["content"]["application/json"];
export type ResultadoDaBusca =
  paths["/v1/conhecimento/busca"]["post"]["responses"]["200"]["content"]["application/json"];

const chaveDaLista = ["conhecimento", "fontes"] as const;
// enquanto algum material indexa, a lista relê sozinha neste intervalo
export const RELEITURA_MS = 3000;

export function useMateriais() {
  return useQuery({
    queryKey: chaveDaLista,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conhecimento/fontes"), "listar materiais")
        .itens,
    refetchInterval: (consulta) =>
      consulta.state.data?.some((m) => m.estado === "indexando")
        ? RELEITURA_MS
        : false,
  });
}

function useAoMudar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaveDaLista });
}

export function useCriarMaterial() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (body: NovoMaterial) =>
      exigir(
        await cliente.POST("/v1/conhecimento/fontes", { body }),
        "criar material",
      ),
    onSuccess: aoMudar,
  });
}

export function useEnviarArquivo() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async ({
      nome,
      arquivo,
      restritaDirecao,
      areas,
    }: {
      nome: string;
      arquivo: File;
      restritaDirecao: boolean;
      areas: Area[];
    }) =>
      exigir(
        await cliente.POST("/v1/conhecimento/fontes/arquivo", {
          body: { nome, arquivo, restritaDirecao, areas },
          bodySerializer: (corpo) => {
            const dados = new FormData();
            dados.append("nome", corpo.nome);
            dados.append("arquivo", corpo.arquivo);
            if (corpo.restritaDirecao) dados.append("restritaDirecao", "true");
            for (const area of corpo.areas ?? []) dados.append("areas", area);
            return dados;
          },
        }),
        "enviar arquivo",
      ),
    onSuccess: aoMudar,
  });
}

export function useEditarMaterial(id: string) {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (body: Edicao) =>
      exigir(
        await cliente.PATCH("/v1/conhecimento/fontes/{id}", {
          params: { path: { id } },
          body,
        }),
        "editar material",
      ),
    onSuccess: aoMudar,
  });
}

export function useArquivarMaterial(id: string) {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async () => {
      const { response } = await cliente.DELETE(
        "/v1/conhecimento/fontes/{id}",
        {
          params: { path: { id } },
        },
      );
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "arquivar material");
    },
    onSuccess: aoMudar,
  });
}

export function useIndexarDeNovo(id: string) {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/conhecimento/fontes/{id}/reindexar", {
          params: { path: { id } },
        }),
        "indexar de novo",
      ),
    onSuccess: aoMudar,
  });
}

// mesma busca do atendimento real: só nos materiais escolhidos para o agente (spec 022, cenário 18)
export function useBuscar() {
  return useMutation({
    mutationFn: async (pergunta: string) =>
      exigir(
        await cliente.POST("/v1/conhecimento/busca", {
          body: { pergunta, papel: "atendimento" },
        }),
        "buscar no conhecimento",
      ),
  });
}
