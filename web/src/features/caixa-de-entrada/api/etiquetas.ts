import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";

import { chaves } from "./chaves";

async function definir(id: string, etiquetas: string[]) {
  const resultado = await cliente.PUT("/v1/conversas/{id}/etiquetas", {
    params: { path: { id } },
    body: { etiquetas },
  });
  return exigir(resultado, "definir etiquetas").etiquetas;
}

// manda a lista inteira (PUT idempotente); a resposta já vem normalizada pelo servidor
export function useDefinirEtiquetas(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (etiquetas: string[]) => definir(id, etiquetas),
    onSuccess: (etiquetas) => {
      queryClient.setQueryData<ConversaResumo>(chaves.conversa(id), (atual) =>
        atual === undefined ? atual : { ...atual, etiquetas },
      );
      void queryClient.invalidateQueries({ queryKey: chaves.listas });
      void queryClient.invalidateQueries({ queryKey: chaves.contagens });
      void queryClient.invalidateQueries({ queryKey: chaves.etiquetasEmUso });
    },
  });
}
