import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ehStatus, exigir } from "@/api/erro";

import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

// sob a chave da conversa: o que relê a conversa relê o retorno junto
export const chaveDoRetorno = (id: string) =>
  [...chaves.conversa(id), "retorno"] as const;

// o agente agenda no meio do turno (spec 028, cenário 1); sem retorno vivo a API responde 204
export function useRetorno(id: string) {
  return useQuery({
    queryKey: chaveDoRetorno(id),
    queryFn: async () => {
      const resposta = await cliente.GET("/v1/conversas/{id}/retorno", {
        params: { path: { id } },
      });
      return resposta.response.status === 204
        ? null
        : exigir(resposta, "ler retorno");
    },
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

// a equipe cancela com o motivo; quem cancelou a API tira da sessão (spec 028, cenário 12)
export function useCancelarRetorno(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (motivo: string) =>
      exigir(
        await cliente.POST("/v1/conversas/{id}/retorno/cancelar", {
          params: { path: { id } },
          body: { motivo },
        }),
        "cancelar retorno",
      ),
    onSuccess: () => queryClient.setQueryData(chaveDoRetorno(id), null),
    // 404: o retorno já saiu ou foi cancelado por outro; relê para a faixa sumir
    onError: (erro) => {
      if (ehStatus(erro, 404))
        void queryClient.invalidateQueries({ queryKey: chaveDoRetorno(id) });
    },
  });
}
