import type { CardPainel, FiltrosVisualizacao, TipoCard } from "../../api/paineis";
import type { ConfigVisualizacao } from "../../api/visualizacoes";
import { condicaoCompleta } from "../visualizacoes/filtro/operadores";

export const MAXIMO_DE_CARDS = 24;

// sem "IA" na tela (regra do produto): o card de resumo é o "Resumo do painel"
export const ROTULO_DO_CARD: Record<TipoCard, string> = {
  contador: "Contador",
  carga: "Carga de trabalho",
  lista: "Lista de tarefas",
  calculo: "Cálculo",
  grafico: "Gráfico",
  tempo: "Tempo lançado",
  texto: "Texto",
  link: "Link",
  resumo_ia: "Resumo do painel",
  sprint: "Sprints",
  metas: "Metas",
  discussao: "Discussão",
};

export const MAXIMO_DE_METAS = 10;

// por onde a carga e o gráfico contam
export const POR = [
  ["status", "Status"],
  ["responsavel", "Responsável"],
  ["prioridade", "Prioridade"],
  ["tag", "Tag"],
] as const;

export const TIPOS_DE_CARD = Object.keys(ROTULO_DO_CARD).filter(
  (t): t is TipoCard => t in ROTULO_DO_CARD,
);

// o card novo já vale para o contrato; a pessoa ajusta no editor
export function novoCard(tipo: TipoCard): CardPainel {
  const base = { id: crypto.randomUUID(), titulo: ROTULO_DO_CARD[tipo], largura: 2 };
  switch (tipo) {
    case "contador":
      return { ...base, tipo, largura: 1 };
    case "carga":
      return { ...base, tipo, por: "status" };
    case "lista":
      return { ...base, tipo, limite: 10 };
    case "calculo":
      return { ...base, tipo, largura: 1, operacao: "soma", campo: "estimativa" };
    case "grafico":
      return { ...base, tipo, forma: "barras", por: "status" };
    case "tempo":
      return { ...base, tipo, por: "pessoa", periodo: "semana" };
    case "texto":
      return { ...base, tipo, texto: "" };
    case "link":
      return { ...base, tipo, largura: 1, url: "https://", rotulo: "" };
    case "resumo_ia":
      return { ...base, tipo, largura: 4 };
    // a pasta e as metas se escolhem no editor; sem elas, o card não se guarda
    case "sprint":
      return { ...base, tipo, pastaId: "", modo: "burndown" };
    case "metas":
      return { ...base, tipo, metaIds: [] };
    case "discussao":
      return { ...base, tipo, altura: 2 };
  }
}

// card salvo antes da 055-I2 vem sem altura: vale 1 linha
export const alturaDe = (c: CardPainel) => c.altura ?? 1;

// só uma discussão por painel: com uma já na grade, o tipo sai das opções do card novo
export function tiposParaNovo(cards: readonly CardPainel[]): TipoCard[] {
  const temDiscussao = cards.some((c) => c.tipo === "discussao");
  return TIPOS_DE_CARD.filter((t) => t !== "discussao" || !temDiscussao);
}

export function mover(cards: readonly CardPainel[], id: string, delta: -1 | 1): CardPainel[] {
  const i = cards.findIndex((c) => c.id === id);
  const j = i + delta;
  if (i < 0 || j < 0 || j >= cards.length) return [...cards];
  const novos = [...cards];
  [novos[i], novos[j]] = [novos[j]!, novos[i]!];
  return novos;
}

// troca o card de mesmo id; sem ele, entra no fim
export function guardar(cards: readonly CardPainel[], card: CardPainel): CardPainel[] {
  if (!cards.some((c) => c.id === card.id)) return [...cards, card];
  return cards.map((c) => (c.id === card.id ? card : c));
}

export const tirar = (cards: readonly CardPainel[], id: string) => cards.filter((c) => c.id !== id);

// condição pela metade fica só na tela, como no filtro da Lista
export function filtroCompleto(f: FiltrosVisualizacao | undefined) {
  if (f === undefined) return undefined;
  const condicoes = f.condicoes.filter(condicaoCompleta);
  return condicoes.length === 0 ? undefined : { ...f, condicoes };
}

export function cardCompleto(c: CardPainel): CardPainel {
  if (!("filtro" in c)) return c;
  const { filtro, ...resto } = c;
  const limpo = filtroCompleto(filtro);
  return limpo === undefined ? resto : { ...resto, filtro: limpo };
}

// o que vai ao servidor do painel: filtros só com condições inteiras
export function painelCompleto(config: ConfigVisualizacao): ConfigVisualizacao {
  const { filtroGlobal, ...resto } = config;
  const limpo = filtroCompleto(filtroGlobal);
  return {
    ...resto,
    ...(limpo && { filtroGlobal: limpo }),
    ...(config.cards && { cards: config.cards.map(cardCompleto) }),
  };
}

export function cardValido(c: CardPainel): string | undefined {
  if (c.titulo.trim() === "") return "Dê um título ao card.";
  if (c.tipo === "link" && !/^https:\/\/\S+\.\S+/.test(c.url))
    return "O link precisa começar com https://.";
  if (c.tipo === "link" && c.rotulo.trim() === "") return "Escreva o texto do link.";
  if (c.tipo === "calculo" && c.campo === "campo" && c.campoId === undefined)
    return "Escolha o campo.";
  if (c.tipo === "sprint" && c.pastaId === "") return "Escolha a pasta de sprints.";
  if (c.tipo === "metas" && c.metaIds.length === 0) return "Escolha ao menos uma meta.";
  if (c.tipo === "metas" && c.metaIds.length > MAXIMO_DE_METAS)
    return `Escolha no máximo ${MAXIMO_DE_METAS} metas.`;
  return undefined;
}
