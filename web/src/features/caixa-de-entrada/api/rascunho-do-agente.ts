import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

export type RascunhoDoAgente = components["schemas"]["RascunhoDoAgente"];

// sob a chave da conversa: o que relê a conversa relê o rascunho junto
const chaveDoRascunho = (id: string) =>
  [...chaves.conversa(id), "rascunho-do-agente"] as const;

// sem rascunho pendente a API responde 204 (spec 053, cenário 1)
export function useRascunhoDoAgente(id: string) {
  return useQuery({
    queryKey: chaveDoRascunho(id),
    queryFn: async () => {
      const resposta = await cliente.GET(
        "/v1/conversas/{id}/rascunho-do-agente",
        {
          params: { path: { id } },
        },
      );
      return resposta.response.status === 204
        ? null
        : exigir(resposta, "ler rascunho do agente");
    },
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

// enviar e descartar decidem o rascunho: a faixa some e o histórico é relido com a mensagem enviada
function useDecidir(id: string, decidir: () => Promise<RascunhoDoAgente>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: decidir,
    onSuccess: () => {
      queryClient.setQueryData(chaveDoRascunho(id), null);
      void queryClient.invalidateQueries({ queryKey: chaves.conversa(id) });
    },
    // 404 ou 409: outro alguém já decidiu; relê para mostrar o que vale agora
    onError: () =>
      void queryClient.invalidateQueries({ queryKey: chaveDoRascunho(id) }),
  });
}

export function useEnviarRascunho(id: string) {
  return useDecidir(id, async () =>
    exigir(
      await cliente.POST("/v1/conversas/{id}/rascunho-do-agente/enviar", {
        params: { path: { id } },
      }),
      "enviar rascunho do agente",
    ),
  );
}

export function useDescartarRascunho(id: string) {
  return useDecidir(id, async () =>
    exigir(
      await cliente.DELETE("/v1/conversas/{id}/rascunho-do-agente", {
        params: { path: { id } },
      }),
      "descartar rascunho do agente",
    ),
  );
}

export function useEditarRascunho(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (texto: string) =>
      exigir(
        await cliente.PATCH("/v1/conversas/{id}/rascunho-do-agente", {
          params: { path: { id } },
          body: { texto },
        }),
        "editar rascunho do agente",
      ),
    onSuccess: (novo) => queryClient.setQueryData(chaveDoRascunho(id), novo),
  });
}
