import type { FiltrosDaCaixa } from "../busca";

// tudo da caixa fica sob "conversas": invalidar a raiz relê lista, cabeçalho e histórico
export const chaves = {
  raiz: ["conversas"] as const,
  listas: ["conversas", "lista"] as const,
  lista: ({
    aba,
    canal,
    naoLidas,
    tipo,
    parada,
    comConsulta,
    busca,
    numero,
    etiquetas,
    modoEtiquetas,
    agente,
    favoritas,
    esperando,
    arquivadas,
  }: FiltrosDaCaixa) =>
    [
      "conversas",
      "lista",
      {
        aba,
        canal,
        naoLidas,
        tipo,
        parada,
        comConsulta,
        busca,
        numero,
        etiquetas,
        modoEtiquetas,
        agente,
        favoritas,
        esperando,
        arquivadas,
      },
    ] as const,
  contagens: ["conversas", "contagem"] as const,
  // a contagem não usa a busca (spec 012, item 7)
  contagem: ({
    canal,
    naoLidas,
    tipo,
    parada,
    comConsulta,
    numero,
    etiquetas,
    modoEtiquetas,
    agente,
  }: FiltrosDaCaixa) =>
    [
      "conversas",
      "contagem",
      {
        canal,
        naoLidas,
        tipo,
        parada,
        comConsulta,
        numero,
        etiquetas,
        modoEtiquetas,
        agente,
      },
    ] as const,
  conversa: (id: string) => ["conversas", "item", id] as const,
  mensagens: (id: string) => ["conversas", "item", id, "mensagens"] as const,
  etiquetasEmUso: ["etiquetas"] as const,
  numeros: ["whatsapp", "numeros"] as const,
  // sob "agentes": criar ou arquivar na tela Agente invalida esta lista também
  agentesCriados: ["agentes", "criados"] as const,
};

// reserva do tempo real: o SSE antecipa, e se um aviso se perder a releitura a cada 15 s acerta (spec 003, cenário 20)
export const INTERVALO_DE_ATUALIZACAO = 15_000;
