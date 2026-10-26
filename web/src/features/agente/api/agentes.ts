import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Agente = components["schemas"]["Agente"];
export type VersaoAgente = components["schemas"]["VersaoAgente"];
export type Papel = Agente["papel"];

export const chaveDosAgentes = ["agentes"] as const;
export const chaveDasVersoes = (papel: Papel) => ["agentes", papel, "versoes"] as const;

export function useAgentes() {
  return useQuery({
    queryKey: chaveDosAgentes,
    queryFn: async () => exigir(await cliente.GET("/v1/agentes"), "listar agentes").itens,
  });
}

// o histórico só é lido quando a pessoa abre
export function useVersoes(papel: Papel, aberto: boolean) {
  return useQuery({
    queryKey: chaveDasVersoes(papel),
    enabled: aberto,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/agentes/{papel}/versoes", { params: { path: { papel } } }),
        "listar versões do agente",
      ).itens,
  });
}

// o servidor devolve o papel com o estado novo; a lista troca só ele, sem reler
function trocarNaLista(queryClient: QueryClient, novo: Agente) {
  queryClient.setQueryData<Agente[]>(chaveDosAgentes, (lista) =>
    lista?.map((agente) => (agente.papel === novo.papel ? novo : agente)),
  );
}

// salvar, publicar e reverter mudam o histórico: ele é relido se estiver aberto
function trocarERelerHistorico(queryClient: QueryClient, novo: Agente) {
  trocarNaLista(queryClient, novo);
  void queryClient.invalidateQueries({ queryKey: chaveDasVersoes(novo.papel), exact: true });
}

export function useLigarAgente(papel: Papel) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (ligado: boolean) =>
      exigir(
        await cliente.PUT("/v1/agentes/{papel}/ligado", {
          params: { path: { papel } },
          body: { ligado },
        }),
        "ligar agente",
      ),
    onSuccess: (novo) => trocarNaLista(queryClient, novo),
  });
}

export interface Rascunho {
  instrucoes: string;
  palavras: string[];
}

export function useSalvarRascunho(papel: Papel) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (rascunho: Rascunho) =>
      exigir(
        await cliente.PUT("/v1/agentes/{papel}/rascunho", {
          params: { path: { papel } },
          body: rascunho,
        }),
        "salvar rascunho do agente",
      ),
    onSuccess: (novo) => trocarERelerHistorico(queryClient, novo),
  });
}

export function usePublicar(papel: Papel) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/agentes/{papel}/publicar", { params: { path: { papel } } }),
        "publicar agente",
      ),
    onSuccess: (novo) => trocarERelerHistorico(queryClient, novo),
  });
}

export function useReverter(papel: Papel) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (numero: number) =>
      exigir(
        await cliente.POST("/v1/agentes/{papel}/versoes/{numero}/reverter", {
          params: { path: { papel, numero } },
        }),
        "reverter agente",
      ),
    onSuccess: (novo) => trocarERelerHistorico(queryClient, novo),
  });
}
