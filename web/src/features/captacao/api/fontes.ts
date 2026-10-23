import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { chaves } from "./chaves";

export type FonteDeLead = components["schemas"]["FonteDeLead"];
export type NovaFonte =
  paths["/v1/fontes-de-lead"]["post"]["requestBody"]["content"]["application/json"];
export type MudancaDaFonte =
  paths["/v1/fontes-de-lead/{id}"]["patch"]["requestBody"]["content"]["application/json"];

export function useFontes() {
  return useQuery({
    queryKey: chaves.fontes,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/fontes-de-lead"), "listar fontes de lead").itens,
  });
}

export function useChegadas(id: string) {
  return useQuery({
    queryKey: chaves.chegadas(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/fontes-de-lead/{id}/chegadas", { params: { path: { id } } }),
        "listar chegadas",
      ).itens,
  });
}

// só os aprovados servem de primeira mensagem
export function useTemplatesAprovados() {
  return useQuery({
    queryKey: chaves.templates,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/templates"), "listar templates").itens.filter(
        (t) => t.situacao === "aprovado",
      ),
  });
}

function useAtualizaLista<A, R>(mutationFn: (argumento: A) => Promise<R>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.fontes }),
  });
}

export function useCriarFonte() {
  return useAtualizaLista(async (body: NovaFonte) =>
    exigir(await cliente.POST("/v1/fontes-de-lead", { body }), "criar fonte"),
  );
}

export function useAlterarFonte(id: string) {
  return useAtualizaLista(async (body: MudancaDaFonte) =>
    exigir(
      await cliente.PATCH("/v1/fontes-de-lead/{id}", { params: { path: { id } }, body }),
      "alterar fonte",
    ),
  );
}

export function useGerarSegredo(id: string) {
  return useAtualizaLista(
    async () =>
      exigir(
        await cliente.POST("/v1/fontes-de-lead/{id}/segredo", { params: { path: { id } } }),
        "gerar segredo",
      ).segredo,
  );
}

export function useRemoverSegredo(id: string) {
  return useAtualizaLista(async () => {
    const { response } = await cliente.DELETE("/v1/fontes-de-lead/{id}/segredo", {
      params: { path: { id } },
    });
    if (!response.ok) throw new ErroDaApi(response.status, undefined, "remover segredo");
  });
}
