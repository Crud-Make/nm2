import { type QueryClient, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";

import { chaves } from "./chaves";

const ROTA = "/v1/eventos";

interface Aviso {
  tipo: string;
  conversaId: string;
}

// o servidor manda {tipo, conversaId}; o que vier fora disso é descartado em silêncio
function lerAviso(dado: unknown): Aviso | undefined {
  if (typeof dado !== "string") return undefined;
  let valor: unknown;
  try {
    valor = JSON.parse(dado);
  } catch {
    return undefined;
  }
  if (typeof valor !== "object" || valor === null) return undefined;
  const { tipo, conversaId } = valor as Record<string, unknown>;
  if (typeof tipo !== "string" || typeof conversaId !== "string") return undefined;
  return { tipo, conversaId };
}

function aplicarAviso(queryClient: QueryClient, aviso: Aviso) {
  void queryClient.invalidateQueries({ queryKey: chaves.listas });
  void queryClient.invalidateQueries({ queryKey: ["conversas", "contagem"] });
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
