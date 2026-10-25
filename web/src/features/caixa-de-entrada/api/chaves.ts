import type { FiltrosDaCaixa } from "../busca";

// tudo da caixa fica sob "conversas": invalidar a raiz relê lista, cabeçalho e histórico
export const chaves = {
  raiz: ["conversas"] as const,
  listas: ["conversas", "lista"] as const,
  lista: ({ aba, canal, naoLidas, busca }: FiltrosDaCaixa) =>
    ["conversas", "lista", { aba, canal, naoLidas, busca }] as const,
  contagens: ["conversas", "contagem"] as const,
  contagem: ({ canal, naoLidas, busca }: FiltrosDaCaixa) =>
    ["conversas", "contagem", { canal, naoLidas, busca }] as const,
  conversa: (id: string) => ["conversas", "item", id] as const,
  mensagens: (id: string) => ["conversas", "item", id, "mensagens"] as const,
};

// reserva do tempo real: o SSE antecipa, e se um aviso se perder a releitura a cada 15 s acerta (spec 003, cenário 20)
export const INTERVALO_DE_ATUALIZACAO = 15_000;
