import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ehStatus, exigir } from "@/api/erro";

import { chaves } from "./chaves";
import { chaveDoRetorno } from "./retorno";

async function assumir(id: string) {
  const resultado = await cliente.POST("/v1/conversas/{id}/assumir", {
    params: { path: { id } },
  });
  return exigir(resultado, "assumir conversa");
}

async function devolver(id: string) {
  const resultado = await cliente.POST("/v1/conversas/{id}/devolver", {
    params: { path: { id } },
  });
  return exigir(resultado, "devolver conversa");
}

function useMudarAtendimento(id: string, acao: typeof assumir) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => acao(id),
    onSuccess: (conversa) => {
      queryClient.setQueryData(chaves.conversa(id), conversa);
      void queryClient.invalidateQueries({ queryKey: chaves.listas });
      // assumir cancela o retorno agendado no servidor (spec 028, cenário 10)
      void queryClient.invalidateQueries({ queryKey: chaveDoRetorno(id) });
    },
    onError: (erro) => {
      // 409: outro atendente já assumiu; reler mostra quem está cuidando
      if (ehStatus(erro, 409)) {
        void queryClient.invalidateQueries({ queryKey: chaves.conversa(id) });
      }
    },
  });
}

export function useAssumir(id: string) {
  return useMudarAtendimento(id, assumir);
}

export function useDevolver(id: string) {
  return useMudarAtendimento(id, devolver);
}
