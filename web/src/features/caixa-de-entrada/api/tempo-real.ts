import { type QueryClient, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { z } from "zod";

import { chaves } from "./chaves";

const ROTA = "/v1/eventos";

// o servidor manda {tipo, conversaId} (decisão 005: zod na borda do SSE)
const esquemaDoAviso = z
  .object({ tipo: z.string(), conversaId: z.string().nullish() })
  .refine((aviso) => aviso.tipo === "movimentacao.recebida.v1" || (aviso.conversaId ?? "") !== "");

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
  // decisão 016: a caixa ignora chat.*; o chat relê pela API e o aviso não traz texto
  if (aviso.tipo.startsWith("chat.")) {
    void queryClient.invalidateQueries({ queryKey: ["chat"] });
    return;
  }
  if (aviso.tipo === "movimentacao.recebida.v1") {
    void queryClient.invalidateQueries({ queryKey: ["processos"] });
    void queryClient.invalidateQueries({ queryKey: ["movimentacoes"] });
    return;
  }
  if (aviso.conversaId == null || aviso.conversaId === "") return;
  void queryClient.invalidateQueries({ queryKey: chaves.listas });
  void queryClient.invalidateQueries({ queryKey: chaves.contagens });
  // a chave da conversa é prefixo das mensagens dela
  void queryClient.invalidateQueries({ queryKey: chaves.conversa(aviso.conversaId) });
}

// mesma faixa do retry que o servidor manda; a espera dobra a cada fechamento seguido
const ESPERA_MINIMA_MS = 2_000;
const ESPERA_MAXIMA_MS = 8_000;
const ESPERA_TETO_MS = 60_000;

function esperaParaReabrir(fechamentosSeguidos: number): number {
  const sorteada = ESPERA_MINIMA_MS + Math.random() * (ESPERA_MAXIMA_MS - ESPERA_MINIMA_MS);
  return Math.min(sorteada * 2 ** fechamentosSeguidos, ESPERA_TETO_MS);
}

// um stream por aba, compartilhado por lista e conversa (spec 003, cenário 18).
// O REST é a verdade: ao reconectar ou ao o servidor fechar (401, 429), tudo é relido (19 a 21).
// Resposta que não é stream (502/503 num deploy, 429) deixa o EventSource CLOSED e o navegador
// não tenta de novo; aqui uma fonte nova é aberta depois da espera (cenário 19)
export function useTempoReal(): void {
  const queryClient = useQueryClient();
  useEffect(() => {
    if (typeof EventSource === "undefined") return;
    let fonte: EventSource | undefined;
    let reabrir: ReturnType<typeof setTimeout> | undefined;
    let fechamentosSeguidos = 0;
    let caiu = false;
    const releTudo = () => void queryClient.invalidateQueries({ queryKey: chaves.raiz });

    const conectar = () => {
      reabrir = undefined;
      const atual = new EventSource(ROTA);
      fonte = atual;
      atual.onmessage = (evento: MessageEvent) => {
        const aviso = lerAviso(evento.data);
        if (aviso) aplicarAviso(queryClient, aviso);
      };
      atual.onopen = () => {
        if (caiu) releTudo();
        caiu = false;
        fechamentosSeguidos = 0;
      };
      atual.onerror = () => {
        caiu = true;
        if (atual.readyState !== EventSource.CLOSED || reabrir !== undefined) return;
        // fechado de vez: o REST cai no 401 e o handler global leva ao login
        releTudo();
        reabrir = setTimeout(conectar, esperaParaReabrir(fechamentosSeguidos));
        fechamentosSeguidos += 1;
      };
    };

    conectar();
    return () => {
      clearTimeout(reabrir);
      fonte?.close();
    };
  }, [queryClient]);
}
