import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaveDosAgentes, trocarNaLista } from "./agentes";

export type AgenteNovo = components["schemas"]["AgenteNovo"];
export type NumerosDoAgente = components["schemas"]["NumerosDoAgente"];

// criar, duplicar e arquivar mudam a ordem (arquivados por último): a lista é relida do servidor
function useReler() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaveDosAgentes, exact: true });
}

export function useCriarAgente() {
  const reler = useReler();
  return useMutation({
    mutationFn: async (cadastro: AgenteNovo) =>
      exigir(await cliente.POST("/v1/agentes", { body: cadastro }), "criar agente"),
    onSuccess: reler,
  });
}

export function useEditarCadastro(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (cadastro: AgenteNovo) =>
      exigir(
        await cliente.PUT("/v1/agentes/{papel}/cadastro", {
          params: { path: { papel: id } },
          body: cadastro,
        }),
        "editar cadastro do agente",
      ),
    onSuccess: (novo) => trocarNaLista(queryClient, novo),
  });
}

export function useDuplicarAgente() {
  const reler = useReler();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/agentes/{papel}/duplicar", { params: { path: { papel: id } } }),
        "duplicar agente",
      ),
    onSuccess: reler,
  });
}

export function useArquivarAgente() {
  const reler = useReler();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/agentes/{papel}/arquivar", { params: { path: { papel: id } } }),
        "arquivar agente",
      ),
    onSuccess: reler,
  });
}

export function useDefinirNumeros(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (numeros: NumerosDoAgente) =>
      exigir(
        await cliente.PUT("/v1/agentes/{papel}/numeros", {
          params: { path: { papel: id } },
          body: numeros,
        }),
        "definir números do agente",
      ),
    onSuccess: (novo) => trocarNaLista(queryClient, novo),
  });
}

export function useNumerosWhatsapp() {
  return useQuery({
    queryKey: ["agentes", "numeros-whatsapp"],
    queryFn: async () =>
      exigir(await cliente.GET("/v1/whatsapp/numeros"), "listar números do WhatsApp").itens,
  });
}
