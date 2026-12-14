import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { detalheDe, ErroComDetalhe } from "../../api/problema";

export type Minuta =
  paths["/v1/minutas/{id}"]["get"]["responses"]["200"]["content"]["application/json"];
export type Conteudo =
  paths["/v1/minutas/{id}/conteudo"]["put"]["requestBody"]["content"]["application/json"]["conteudo"];

export type Versao = components["schemas"]["VersaoMinuta"];
export type AlteracaoMolde = components["schemas"]["AlteracaoMolde"];

const chaves = {
  minuta: (id: string) => ["minutas", id] as const,
  versoes: (id: string) => ["minutas", id, "versoes"] as const,
  versao: (id: string, numero: number) =>
    ["minutas", id, "versoes", numero] as const,
  timbrado: ["timbrado"] as const,
};

// enquanto a minuta está sendo gerada, relê até ficar pronta
export function useMinuta(id: string) {
  return useQuery({
    queryKey: chaves.minuta(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}", { params: { path: { id } } }),
        "ler minuta",
      ),
    refetchInterval: (consulta) =>
      consulta.state.data?.estado === "gerando" ? 3000 : false,
  });
}

export function useSalvarConteudo(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: { conteudo: Conteudo; versaoBase: number }) =>
      exigir(
        await cliente.PUT("/v1/minutas/{id}/conteudo", {
          params: { path: { id } },
          body,
        }),
        "salvar minuta",
      ),
    // a versão nova vale já na tela (ex.: o Molde perde a formatação do modelo depois de salvar)
    onSuccess: (nova) => {
      queryClient.setQueryData<Minuta>(chaves.minuta(id), (antiga) =>
        antiga === undefined
          ? antiga
          : { ...antiga, versaoAtual: nova.versaoAtual },
      );
      return queryClient.invalidateQueries({ queryKey: chaves.versoes(id) });
    },
  });
}

export function useVersoes(id: string) {
  return useQuery({
    queryKey: chaves.versoes(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}/versoes", {
          params: { path: { id } },
        }),
        "listar versões",
      ).itens,
  });
}

export function useVersao(id: string, numero: number | null) {
  return useQuery({
    queryKey: chaves.versao(id, numero ?? 0),
    enabled: numero !== null,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}/versoes/{numero}", {
          params: { path: { id, numero: numero ?? 0 } },
        }),
        "ler versão",
      ),
  });
}

// sem timbrado cadastrado (404) a impressão sai sem cabeçalho
export function useTimbrado() {
  return useQuery({
    queryKey: chaves.timbrado,
    staleTime: Infinity,
    queryFn: async () => {
      const { data, response } = await cliente.GET("/v1/timbrado", {
        parseAs: "blob",
      });
      if (response.status === 404) return null;
      if (!response.ok || data === undefined) {
        throw new ErroDaApi(response.status, undefined, "ler timbrado");
      }
      return URL.createObjectURL(data);
    },
  });
}

export function useBaixarDocx(id: string) {
  return useMutation({
    mutationFn: async () => {
      const resultado = await cliente.GET("/v1/minutas/{id}/docx", {
        params: { path: { id } },
        parseAs: "blob",
      });
      return exigir(resultado, "baixar docx");
    },
  });
}

// o servidor diz o motivo no title (503: outra conversão em andamento ou passou do tempo)
function motivoDe(erro: unknown): string | undefined {
  if (typeof erro !== "object" || erro === null || !("title" in erro))
    return detalheDe(erro);
  return (
    detalheDe(erro) ?? (typeof erro.title === "string" ? erro.title : undefined)
  );
}

export function useBaixarPdf(id: string) {
  return useMutation({
    mutationFn: async () => {
      const { data, error, response } = await cliente.GET(
        "/v1/minutas/{id}/pdf",
        {
          params: { path: { id } },
          parseAs: "blob",
        },
      );
      if (!response.ok || data === undefined) {
        throw new ErroComDetalhe(
          response.status,
          motivoDe(error),
          "baixar pdf",
        );
      }
      return data;
    },
  });
}
