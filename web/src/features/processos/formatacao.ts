import { ErroDaApi } from "@/api/erro";

import type { Processo, Situacao, TipoDeMovimentacao } from "./tipos";

// NNNNNNN-DD.AAAA.J.TR.OOOO
const BLOCOS = [7, 2, 4, 1, 2, 4];
const SEPARADORES = ["-", ".", ".", ".", "."];
export const DIGITOS_DO_CNJ = 20;
// processo ativo sem movimentação há mais disto é "parado" (spec 026, cenário 10)
export const DIAS_PARA_PARADO = 31;

export function soDigitos(texto: string): string {
  return texto.replace(/\D/g, "");
}

// máscara enquanto a pessoa digita: põe a pontuação conforme os dígitos chegam
export function mascararCnj(texto: string): string {
  const digitos = soDigitos(texto).slice(0, DIGITOS_DO_CNJ);
  let saida = "";
  let inicio = 0;
  BLOCOS.forEach((tamanho, bloco) => {
    const parte = digitos.slice(inicio, inicio + tamanho);
    if (parte === "") return;
    saida += (bloco > 0 ? (SEPARADORES[bloco - 1] ?? "") : "") + parte;
    inicio += tamanho;
  });
  return saida;
}

// número que não tem 20 dígitos aparece como veio
export function formatarCnj(numero: string): string {
  return /^\d{20}$/.test(numero) ? mascararCnj(numero) : numero;
}

// data do contrato (aaaa-mm-dd) sem passar por fuso: o dia é o que o servidor mandou
export function dataBr(data: string): string {
  const [ano, mes, dia] = data.split("-");
  return `${dia}/${mes}/${ano}`;
}

const dataEHora = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

export function dataEHoraBr(iso: string): string {
  return dataEHora.format(new Date(iso));
}

const diaDoContrato = new Intl.DateTimeFormat("en-CA", { timeZone: "America/Sao_Paulo" });

// o dia de um instante no calendário de São Paulo, no formato do contrato (aaaa-mm-dd)
export function diaEmSaoPaulo(instante: Date | string): string {
  return diaDoContrato.format(new Date(instante));
}

export function hojeEmSaoPaulo(): string {
  return diaEmSaoPaulo(new Date());
}

export const SITUACOES: readonly (readonly [Situacao, string])[] = [
  ["ativo", "Ativo"],
  ["suspenso", "Suspenso"],
  ["arquivado", "Arquivado"],
];

export function rotuloDaSituacao(situacao: Situacao): string {
  return SITUACOES.find(([s]) => s === situacao)?.[1] ?? situacao;
}

export const TIPOS: readonly (readonly [TipoDeMovimentacao, string])[] = [
  ["decisao", "Decisão"],
  ["despacho", "Despacho"],
  ["sentenca", "Sentença"],
  ["acordao", "Acórdão"],
  ["audiencia_marcada", "Audiência marcada"],
  ["intimacao", "Intimação"],
  ["juntada", "Juntada"],
  ["outro", "Outro"],
];

export function rotuloDoTipo(tipo: TipoDeMovimentacao): string {
  return TIPOS.find(([t]) => t === tipo)?.[1] ?? tipo;
}

const LIGADO_POR: Record<Processo["ligadoPor"], string> = {
  equipe: "Ligado pela equipe",
  agente_cpf: "Ligado pelo agente pelo CPF",
  agente_nome: "Ligado pelo agente pelo nome: confira se é a pessoa certa",
  email: "Ligado pelo número do e-mail",
  ninguem: "Ninguém ligou um cliente",
};

export function comoFoiLigado(ligadoPor: Processo["ligadoPor"]): string {
  return LIGADO_POR[ligadoPor];
}

const PADRAO_POR_STATUS: Record<number, string> = {
  400: "Confira os dados e tente de novo.",
  404: "Não encontrei este registro. Atualize a tela e tente de novo.",
  409: "Outra pessoa mudou este processo agora. Abra de novo e confira.",
  413: "O texto passou do tamanho permitido. Encurte e tente de novo.",
};

// o title do Problem Details diz o que houve (dígito do CNJ, contato); sem ele, a frase do status
export function mensagemDoErro(erro: Error, padrao: string): string {
  if (!(erro instanceof ErroDaApi)) return padrao;
  const doStatus = PADRAO_POR_STATUS[erro.status];
  if (doStatus === undefined) return padrao;
  return erro.titulo ?? doStatus;
}
