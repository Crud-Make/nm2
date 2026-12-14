import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { chaves } from "./chat";
import { chaveMensagens } from "./mensagens";

export type PropostaAgente = components["schemas"]["PropostaAgenteInterno"];
export type CorpoAceite =
  paths["/v1/agente-interno/propostas/{id}/aceitar"]["post"]["requestBody"]["content"]["application/json"];

// fora do prefixo ["chat"]: o aviso chat.* do SSE relê tudo do chat, e reabrir a conversa do
// agente (POST idempotente, 30/min) ou reler a proposta de cada cartão a cada mensagem gastaria
// o limite à toa; a proposta só muda no aceite/recusa, que invalidam a chave dela
export const chaveDaConversa = ["agente-da-equipe", "conversa"] as const;
export const chaveProposta = (id: string) => ["agente-da-equipe", "proposta", id] as const;

export function useConversaDoAgente() {
  return useQuery({
    queryKey: chaveDaConversa,
    queryFn: async () =>
      exigir(await cliente.POST("/v1/chat/agente"), "abrir a conversa do agente da equipe"),
    staleTime: Infinity,
  });
}

export function useProposta(id: string) {
  return useQuery({
    queryKey: chaveProposta(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/agente-interno/propostas/{id}", { params: { path: { id } } }),
        "ler a proposta",
      ),
  });
}

// o "confirma" ou "cancela" falado decide a proposta no servidor (spec 063, item 3): quando chega resposta
// nova do agente, relê só os cartões ainda abertos
export function useRelerPropostasAbertas() {
  const qc = useQueryClient();
  return useCallback(
    () =>
      void qc.invalidateQueries({
        queryKey: ["agente-da-equipe", "proposta"],
        predicate: (q) => qc.getQueryData<PropostaAgente>(q.queryKey)?.status === "aberta",
      }),
    [qc],
  );
}

function useAoDecidir(id: string, conversaId: string) {
  const qc = useQueryClient();
  return (proposta: PropostaAgente) => {
    qc.setQueryData(chaveProposta(id), proposta);
    void qc.invalidateQueries({ queryKey: chaveProposta(id) });
    void qc.invalidateQueries({ queryKey: chaveMensagens(conversaId) });
    void qc.invalidateQueries({ queryKey: chaves.listas });
  };
}

export function useAceitarProposta(id: string, conversaId: string) {
  const qc = useQueryClient();
  const aoDecidir = useAoDecidir(id, conversaId);
  return useMutation({
    mutationFn: async (body: CorpoAceite) =>
      exigir(
        await cliente.POST("/v1/agente-interno/propostas/{id}/aceitar", {
          params: { path: { id } },
          body,
        }),
        "criar a tarefa da proposta",
      ),
    onSuccess: ({ proposta }) => {
      aoDecidir(proposta);
      // a feature de tarefas e o ClickNM têm as listas sob estes prefixos; o chat não as importa
      void qc.invalidateQueries({ queryKey: ["tarefas"] });
      void qc.invalidateQueries({ queryKey: ["clicknm"] });
    },
    onError: () => void qc.invalidateQueries({ queryKey: chaveProposta(id) }),
  });
}

export function useRecusarProposta(id: string, conversaId: string) {
  const qc = useQueryClient();
  const aoDecidir = useAoDecidir(id, conversaId);
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/agente-interno/propostas/{id}/recusar", {
          params: { path: { id } },
        }),
        "descartar a proposta",
      ),
    onSuccess: aoDecidir,
    onError: () => void qc.invalidateQueries({ queryKey: chaveProposta(id) }),
  });
}

// "Nova conversa" do assistente do escritório: mais uma conversa com o agente, que entra no topo do menu
export function useNovaConversaDoAgente() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(await cliente.POST("/v1/chat/agente/nova"), "abrir uma conversa nova com o agente"),
    onSuccess: () => void qc.invalidateQueries({ queryKey: chaves.listas }),
  });
}
