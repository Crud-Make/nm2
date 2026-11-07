import { numero, type Fatia, type Serie } from "@/ui/grafico";

import type { CardPainel, DadosCard, PontoSerie } from "../../api/paineis";
import { ROTULO_DA_PRIORIDADE, PRIORIDADES } from "../../rotulos";
import { formatarDuracao } from "../../tempo";

type DadosValor = Extract<DadosCard, { tipo: "valor" }>;

const DIA = /^\d{4}-(\d{2})-(\d{2})$/;

const SEM: Record<string, string> = {
  status: "Sem status",
  responsavel: "Sem responsável",
  pessoa: "Sem responsável",
  prioridade: "Sem prioridade",
  tag: "Sem tag",
};

const ROTULO_DA_SERIE: Record<string, string> = { criadas: "Criadas", concluidas: "Concluídas" };

export function formatarValor(d: DadosValor): string {
  switch (d.unidade) {
    case "moeda":
      return (d.valor / 100).toLocaleString("pt-BR", {
        style: "currency",
        currency: d.moeda ?? "BRL",
      });
    case "minutos":
      return formatarDuracao(d.valor * 60);
    case "segundos":
      return formatarDuracao(d.valor);
    case "pontos":
      return `${numero(d.valor)} pts`;
    default:
      return numero(d.valor);
  }
}

// a data do período (YYYY-MM-DD) vira dd/mm
export const rotuloDoDia = (chave: string) => chave.replace(DIA, "$2/$1");

const porDe = (card: CardPainel) => ("por" in card ? card.por : "");

const POR_PESSOA = new Set(["pessoa", "responsavel"]);

// o servidor manda o nome; prioridade, data e "vazio" a tela traduz; pessoa sem nome é usuário apagado
export function rotuloDoPonto(p: PontoSerie, card: CardPainel): string {
  if (p.rotulo !== "") return p.rotulo;
  if (p.chave === "vazio") return SEM[porDe(card)] ?? "Sem valor";
  if (POR_PESSOA.has(porDe(card))) return "Pessoa removida";
  const prioridade = PRIORIDADES.find((x) => x === p.chave);
  if (prioridade !== undefined) return ROTULO_DA_PRIORIDADE[prioridade];
  return rotuloDoDia(p.chave);
}

export const fatias = (serie: readonly PontoSerie[], card: CardPainel): Fatia[] =>
  serie.map((p) => ({ rotulo: rotuloDoPonto(p, card), valor: p.valor, cor: p.cor }));

export function seriesDe(dados: Extract<DadosCard, { tipo: "series" }>): Serie[] {
  return dados.series.map((s) => ({
    rotulo: s.rotulo || (ROTULO_DA_SERIE[s.chave] ?? s.chave),
    cor: s.cor,
    pontos: s.pontos.map((p) => ({ x: p.chave, y: p.valor })),
  }));
}

// barras, pizza e bateria mostram uma série só: no tempo, cada período vira uma categoria
export function fatiasDasSeries(series: readonly Serie[]): Fatia[] {
  const varias = series.length > 1;
  return series.flatMap((s) =>
    s.pontos.map((p) => ({
      rotulo: varias ? `${s.rotulo} ${rotuloDoDia(p.x)}` : rotuloDoDia(p.x),
      valor: p.y,
    })),
  );
}

// o card de tempo conta em segundos
export const formatoDoCard = (card: CardPainel) =>
  card.tipo === "tempo" ? formatarDuracao : numero;
