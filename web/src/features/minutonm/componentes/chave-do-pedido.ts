import { useState } from "react";

import { ErroDaApi } from "@/api/erro";

interface Pendente {
  conteudo: string;
  chave: string;
}

// a chave vale para um pedido: repetir o mesmo conteúdo após queda de conexão reusa;
// conteúdo diferente ou resposta do servidor (sucesso ou erro) troca
export function useChaveDoPedido() {
  const [pendente, setPendente] = useState<Pendente | null>(null);
  const chaveDe = (conteudo: string): string => {
    const chave =
      pendente?.conteudo === conteudo ? pendente.chave : crypto.randomUUID();
    setPendente({ conteudo, chave });
    return chave;
  };
  const aoResponder = (aoTerminar: () => void) => ({
    onSuccess: () => {
      setPendente(null);
      aoTerminar();
    },
    onError: (erro: unknown) => {
      if (erro instanceof ErroDaApi) setPendente(null);
    },
  });
  return { chaveDe, aoResponder };
}
