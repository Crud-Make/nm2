import { type QueryClient, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { z } from "zod";

import { chaves } from "./chaves";

const ROTA = "/v1/eventos";

// o servidor manda {tipo, conversaId} (decisão 005: zod na borda do SSE)
const esquemaDoAviso = z.object({ tipo: z.string(), conversaId: z.string() });

type Aviso = z.infer<typeof esquemaDoAviso>;

// o que vier fora do esquema é descartado em silêncio; o REST continua sendo a verdade
function lerAviso(dado: unknown): Aviso | undefined {
  if (typeof dado !== "string") return undefined;
  try {
    const leitura = esquemaDoAviso.safeParse(JSON.parse(dado));
    return leitura.success ? leitura.data : undefined;
  } catch {
    return undefined;
  }
}

function aplicarAviso(queryClient: QueryClient, aviso: Aviso) {
  void queryClient.invalidateQueries({ queryKey: chaves.listas });
  void queryClient.invalidateQueries({ queryKey: chaves.contagens });
  // a chave da conversa é prefixo das mensagens dela
  void queryClient.invalidateQueries({ queryKey: chaves.conversa(aviso.conversaId) });
}

// um stream por aba, compartilhado por lista e conversa (spec 003, cenário 18).
// O REST é a verdade: ao reconectar ou ao o servidor fechar (401, 429), tudo é relido (19 a 21)
export function useTempoReal(): void {
  const queryClient = useQueryClient();
  useEffect(() => {
    if (typeof EventSource === "undefined") return;
    const fonte = new EventSource(ROTA);
    let caiu = false;
    const releTudo = () => void queryClient.invalidateQueries({ queryKey: chaves.raiz });
    fonte.onmessage = (evento: MessageEvent) => {
      const aviso = lerAviso(evento.data);
      if (aviso) aplicarAviso(queryClient, aviso);
    };
    fonte.onopen = () => {
      if (caiu) releTudo();
      caiu = false;
    };
    fonte.onerror = () => {
      caiu = true;
      // fechado de vez: o REST cai no 401 e o handler global leva ao login
      if (fonte.readyState === EventSource.CLOSED) releTudo();
    };
    return () => fonte.close();
  }, [queryClient]);
}
