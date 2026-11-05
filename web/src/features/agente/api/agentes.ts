import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Agente = components["schemas"]["Agente"];
export type VersaoAgente = components["schemas"]["VersaoAgente"];
export type Papel = Agente["papel"];
// o que vai no {papel} das rotas /v1/agentes/{papel}/*: o papel do sistema ou o id do agente criado (spec 029)
export type ChaveDoAgente = string;

export const chaveDoAgente = (agente: Agente): ChaveDoAgente =>
  agente.papel === "criado" && agente.id !== undefined ? agente.id : agente.papel;

export const chaveDosAgentes = ["agentes"] as const;
export const chaveDasVersoes = (papel: ChaveDoAgente) => ["agentes", papel, "versoes"] as const;

export function useAgentes() {
  return useQuery({
    queryKey: chaveDosAgentes,
    queryFn: async () => exigir(await cliente.GET("/v1/agentes"), "listar agentes").itens,
  });
}

// o histórico só é lido quando a pessoa abre
export function useVersoes(papel: ChaveDoAgente, aberto: boolean) {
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
export function trocarNaLista(queryClient: QueryClient, novo: Agente) {
  queryClient.setQueryData<Agente[]>(chaveDosAgentes, (lista) =>
    lista?.map((agente) => (chaveDoAgente(agente) === chaveDoAgente(novo) ? novo : agente)),
  );
}

// salvar, publicar e reverter mudam o histórico: ele é relido se estiver aberto
function trocarERelerHistorico(queryClient: QueryClient, novo: Agente) {
  trocarNaLista(queryClient, novo);
  void queryClient.invalidateQueries({
    queryKey: chaveDasVersoes(chaveDoAgente(novo)),
    exact: true,
  });
}

export function useLigarAgente(papel: ChaveDoAgente) {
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

// modo assistido: a resposta ao cliente vira rascunho para a equipe aprovar (spec 053)
export function useModoAssistido(papel: ChaveDoAgente) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (modoAssistido: boolean) =>
      exigir(
        await cliente.PUT("/v1/agentes/{papel}/modo-assistido", {
          params: { path: { papel } },
          body: { modoAssistido },
        }),
        "mudar modo assistido",
      ),
    onSuccess: (novo) => trocarNaLista(queryClient, novo),
  });
}

export interface Rascunho {
  instrucoes: string;
  palavras: string[];
}

export function useSalvarRascunho(papel: ChaveDoAgente) {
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

export function usePublicar(papel: ChaveDoAgente) {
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

export function useReverter(papel: ChaveDoAgente) {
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
