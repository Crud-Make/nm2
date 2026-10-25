import type { FiltrosDaCaixa } from "../busca";

// tudo da caixa fica sob "conversas": invalidar a raiz relê lista, cabeçalho e histórico
export const chaves = {
  raiz: ["conversas"] as const,
  listas: ["conversas", "lista"] as const,
  lista: ({ aba, canal, naoLidas, busca, numero, etiquetas, modoEtiquetas }: FiltrosDaCaixa) =>
    [
      "conversas",
      "lista",
      { aba, canal, naoLidas, busca, numero, etiquetas, modoEtiquetas },
    ] as const,
  contagens: ["conversas", "contagem"] as const,
  // a contagem não usa a busca (spec 012, item 7)
  contagem: ({ canal, naoLidas, numero, etiquetas, modoEtiquetas }: FiltrosDaCaixa) =>
    ["conversas", "contagem", { canal, naoLidas, numero, etiquetas, modoEtiquetas }] as const,
  conversa: (id: string) => ["conversas", "item", id] as const,
  mensagens: (id: string) => ["conversas", "item", id, "mensagens"] as const,
  etiquetasEmUso: ["etiquetas"] as const,
  numeros: ["whatsapp", "numeros"] as const,
};

// sem SSE na parte A: lista e conversa aberta se releem a cada 15 s (spec 003)
export const INTERVALO_DE_ATUALIZACAO = 15_000;
