import { type QueryClient, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { z } from "zod";

import { chaves } from "./chaves";

const ROTA = "/v1/eventos";

// o servidor manda {tipo, conversaId}; chat.digitando e chat.presenca trazem usuarioId
// (decisões 005, zod na borda do SSE, e 016); clicknm.mudou.v1 traz listaId/espacoId (spec 055)
const esquemaDoAviso = z
  .object({
    tipo: z.string(),
    conversaId: z.string().nullish(),
    usuarioId: z.string().nullish(),
    mensagemId: z.string().nullish(),
    texto: z.string().nullish(),
  })
  .refine(
    (aviso) =>
      aviso.tipo === "movimentacao.recebida.v1" ||
      aviso.tipo === "chat.presenca" ||
      aviso.tipo === "clicknm.mudou.v1" ||
      (aviso.conversaId ?? "") !== "",
  );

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

// presença e digitando não gravam nada: não há o que reler, só a marca na memória da tela.
// As chaves são as do chat (["chat", ...]); a caixa não importa a feature do chat.
function aplicarPresenca(queryClient: QueryClient, aviso: Aviso): boolean {
  const usuario = aviso.usuarioId ?? "";
  if (aviso.tipo === "chat.presenca") {
    void queryClient.invalidateQueries({ queryKey: ["chat", "online"] });
    return true;
  }
  // texto acumulado da resposta do Caco enquanto ela é escrita: só memória, sem reler a API
  if (aviso.tipo === "chat.mensagem_parcial") {
    if (aviso.conversaId != null && aviso.texto != null)
      queryClient.setQueryData(["chat", "parcial", aviso.conversaId], {
        mensagemId: aviso.mensagemId ?? "",
        texto: aviso.texto,
      });
    return true;
  }
  if (aviso.tipo !== "chat.digitando") return false;
  if (usuario === "" || aviso.conversaId == null) return true;
  queryClient.setQueryData<Record<string, number>>(
    ["chat", "digitando", aviso.conversaId],
    (antes) => ({ ...antes, [usuario]: Date.now() }),
  );
  return true;
}

function aplicarAviso(queryClient: QueryClient, aviso: Aviso) {
  if (aplicarPresenca(queryClient, aviso)) return;
  // decisão 016: a caixa ignora chat.*; o chat relê pela API e o aviso não traz texto
  if (aviso.tipo.startsWith("chat.")) {
    void queryClient.invalidateQueries({ queryKey: ["chat"] });
    return;
  }
  // a caixa não importa a feature do ClickNM: a chave ["clicknm"] é o prefixo de todas as dela
  if (aviso.tipo === "clicknm.mudou.v1") {
    void queryClient.invalidateQueries({ queryKey: ["clicknm"] });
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
  void queryClient.invalidateQueries({
    queryKey: chaves.conversa(aviso.conversaId),
  });
}

// mesma faixa do retry que o servidor manda; a espera dobra a cada fechamento seguido
const ESPERA_MINIMA_MS = 2_000;
const ESPERA_MAXIMA_MS = 8_000;
const ESPERA_TETO_MS = 60_000;

function esperaParaReabrir(fechamentosSeguidos: number): number {
  const sorteada =
    ESPERA_MINIMA_MS + Math.random() * (ESPERA_MAXIMA_MS - ESPERA_MINIMA_MS);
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
    const releTudo = () =>
      void queryClient.invalidateQueries({ queryKey: chaves.raiz });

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
        if (atual.readyState !== EventSource.CLOSED || reabrir !== undefined)
          return;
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
