import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi } from "@/api/erro";

import { chaves } from "./chat";

// As quatro rotas do painel respondem 204 sem corpo; o title do erro não é lido aqui.
function conferir(response: Response, operacao: string) {
  if (!response.ok) throw new ErroDaApi(response.status, undefined, operacao);
}

function useReler() {
  const qc = useQueryClient();
  return () => {
    void qc.invalidateQueries({ queryKey: chaves.listas });
    void qc.invalidateQueries({ queryKey: chaves.naoLidas });
  };
}

export function useAdicionarParticipantes(id: string) {
  const reler = useReler();
  return useMutation({
    mutationFn: async (usuarioIds: string[]) => {
      const { response } = await cliente.POST("/v1/chat/conversas/{id}/participantes", {
        params: { path: { id } },
        body: { usuarioIds },
      });
      conferir(response, "adicionar participantes");
    },
    onSuccess: reler,
  });
}

export function useSilenciar(id: string) {
  const reler = useReler();
  return useMutation({
    mutationFn: async (silenciado: boolean) => {
      const { response } = await cliente.PUT("/v1/chat/conversas/{id}/silenciado", {
        params: { path: { id } },
        body: { silenciado },
      });
      conferir(response, "silenciar conversa");
    },
    onSuccess: reler,
  });
}

export function useArquivar(id: string) {
  const reler = useReler();
  return useMutation({
    mutationFn: async () => {
      const { response } = await cliente.POST("/v1/chat/conversas/{id}/arquivar", {
        params: { path: { id } },
      });
      conferir(response, "arquivar conversa");
    },
    onSuccess: reler,
  });
}

export function useSair(id: string) {
  const reler = useReler();
  return useMutation({
    mutationFn: async () => {
      const { response } = await cliente.DELETE("/v1/chat/conversas/{id}/participantes/eu", {
        params: { path: { id } },
      });
      conferir(response, "sair da conversa");
    },
    onSuccess: reler,
  });
}
