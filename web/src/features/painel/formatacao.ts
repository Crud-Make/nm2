import type { Periodo } from "./api/painel";

const grupo = new Intl.NumberFormat("pt-BR");
const BASE = 96;

export function dinheiro(centavos: number): string {
  const negativo = centavos < 0;
  const texto = String(Math.abs(Math.trunc(centavos))).padStart(3, "0");
  const inteiro = grupo.format(Number(texto.slice(0, -2)));
  return `${negativo ? "-" : ""}R$ ${inteiro},${texto.slice(-2)}`;
}

// o cartão grande do NM ONE encolhe a partir de R$ 1.000; abaixo disso fica o centavo
export function dinheiroCompacto(centavos: number): string {
  const negativo = centavos < 0;
  const reais = Math.trunc(Math.abs(centavos) / 100);
  if (reais < 1000) return dinheiro(centavos);
  const mil = Math.trunc(reais / 1000);
  const decimal = Math.trunc((reais % 1000) / 100);
  const numero =
    reais >= 10_000 || decimal === 0 ? grupo.format(mil) : `${grupo.format(mil)},${decimal}`;
  return `${negativo ? "-" : ""}R$ ${numero} mil`;
}

export function palavraDoPeriodo(periodo: Periodo): "semana" | "mês" {
  return periodo === "semanal" ? "semana" : "mês";
}

function dataUtc(iso: string): Date | null {
  const [ano, mes, dia] = iso.slice(0, 10).split("-").map(Number);
  if (ano === undefined || mes === undefined || dia === undefined) return null;
  if (Number.isNaN(ano) || Number.isNaN(mes) || Number.isNaN(dia)) return null;
  return new Date(Date.UTC(ano, mes - 1, dia, 12));
}

export function dataDaSaudacao(iso: string): string {
  const data = dataUtc(iso);
  if (data === null) return iso;
  const texto = new Intl.DateTimeFormat("pt-BR", {
    weekday: "long",
    day: "2-digit",
    month: "long",
    timeZone: "UTC",
  }).format(data);
  return texto.charAt(0).toUpperCase() + texto.slice(1);
}

export function diaPorExtenso(iso: string): string {
  const data = dataUtc(iso);
  if (data === null) return iso;
  return new Intl.DateTimeFormat("pt-BR", {
    day: "numeric",
    month: "long",
    timeZone: "UTC",
  }).format(data);
}

export function rotuloEixo(iso: string, periodo: Periodo): string {
  if (periodo === "mensal") {
    const [, mes, dia] = iso.slice(0, 10).split("-");
    return `${dia}/${mes}`;
  }
  const data = dataUtc(iso);
  if (data === null) return iso;
  return new Intl.DateTimeFormat("pt-BR", { weekday: "narrow", timeZone: "UTC" }).format(data);
}

export function nomeDoPeriodo(periodo: Periodo, inicio: string, fim: string): string {
  const a = dataUtc(inicio);
  const b = dataUtc(fim);
  if (a === null || b === null) return `${inicio} a ${fim}`;
  if (periodo === "mensal") {
    const texto = new Intl.DateTimeFormat("pt-BR", {
      month: "long",
      year: "numeric",
      timeZone: "UTC",
    }).format(a);
    return texto.charAt(0).toUpperCase() + texto.slice(1);
  }
  const curto = new Intl.DateTimeFormat("pt-BR", {
    day: "numeric",
    month: "short",
    timeZone: "UTC",
  });
  const fimTexto = curto.format(b).replaceAll(".", "");
  if (a.getUTCMonth() === b.getUTCMonth()) {
    const dia = new Intl.DateTimeFormat("pt-BR", { day: "numeric", timeZone: "UTC" }).format(a);
    return `${dia} a ${fimTexto}`;
  }
  return `${curto.format(a).replaceAll(".", "")} a ${fimTexto}`;
}

export function textoDoVencimento(data: string, hoje: string): string {
  const faltam = Math.round(
    (Date.parse(`${data.slice(0, 10)}T00:00:00Z`) - Date.parse(`${hoje.slice(0, 10)}T00:00:00Z`)) /
      86_400_000,
  );
  if (faltam <= 0) return "vence hoje";
  if (faltam === 1) return "vence amanhã";
  return `vence em ${faltam} dias`;
}

export function chegouEm(iso: string): string {
  const texto = new Intl.DateTimeFormat("pt-BR", {
    day: "numeric",
    month: "short",
    timeZone: "America/Sao_Paulo",
  }).format(new Date(iso));
  return `chegou ${texto.replaceAll(".", "")}`;
}

const TOM = [
  "var(--funil-1)",
  "var(--funil-2)",
  "var(--funil-3)",
  "var(--funil-4)",
  "var(--funil-5)",
] as const;

export function tomDaEtapa(indice: number): string {
  return TOM[Math.min(Math.max(indice, 0), TOM.length - 1)] ?? TOM[4];
}

export interface PontoDaCurva {
  data: string;
  x: number;
  acumulado: number | null;
  anterior: number;
}

export interface DesenhoDaCurva {
  pontos: PontoDaCurva[];
  anterior: string;
  linha: string | null;
  area: string | null;
  yMeta: number | null;
  max: number;
}

export function curvaVazia(dias: { acumulado: number | null; anterior: number }[]): boolean {
  return !dias.some((d) => (d.acumulado ?? 0) > 0 || d.anterior > 0);
}

function yDe(valor: number, max: number): number {
  return BASE - (valor / max) * (BASE - 4);
}

function maior(
  dias: { acumulado: number | null; anterior: number }[],
  alvo: number | null,
): number {
  let max = 1;
  for (const dia of dias) {
    if (dia.acumulado !== null && dia.acumulado > max) max = dia.acumulado;
    if (dia.anterior > max) max = dia.anterior;
  }
  if (alvo !== null && alvo > max) max = alvo;
  return max;
}

function traco(pontos: { x: number; y: number }[]): string {
  return pontos
    .map((p, i) => `${i === 0 ? "M" : "L"}${p.x.toFixed(2)},${p.y.toFixed(2)}`)
    .join(" ");
}

function linhaDoAcumulado(pontos: PontoDaCurva[], max: number): string | null {
  const validos: { x: number; y: number }[] = [];
  for (const ponto of pontos) {
    if (ponto.acumulado === null) break;
    validos.push({ x: ponto.x, y: yDe(ponto.acumulado, max) });
  }
  if (validos.length === 0) return null;
  return traco(validos);
}

export function desenharCurva(
  dias: { data: string; acumulado: number | null; anterior: number }[],
  alvo: number | null,
): DesenhoDaCurva {
  const max = maior(dias, alvo);
  const ultimo = Math.max(dias.length - 1, 1);
  const pontos = dias.map((dia, i) => ({
    data: dia.data,
    x: (i / ultimo) * 100,
    acumulado: dia.acumulado,
    anterior: dia.anterior,
  }));
  const linha = linhaDoAcumulado(pontos, max);
  const primeiro = pontos.find((p) => p.acumulado !== null);
  const ultimoValido = [...pontos].reverse().find((p) => p.acumulado !== null);
  const area =
    linha === null || primeiro === undefined || ultimoValido === undefined
      ? null
      : `${linha} L${ultimoValido.x.toFixed(2)},${BASE} L${primeiro.x.toFixed(2)},${BASE} Z`;
  return {
    pontos,
    anterior: traco(pontos.map((p) => ({ x: p.x, y: yDe(p.anterior, max) }))),
    linha,
    area,
    yMeta: alvo === null ? null : yDe(alvo, max),
    max,
  };
}

const HORA_SP = new Intl.DateTimeFormat("pt-BR", {
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});
const DIA_HORA_SP = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

export function hora(iso: string): string {
  return HORA_SP.format(new Date(iso));
}

export function diaEHora(iso: string): string {
  return DIA_HORA_SP.format(new Date(iso));
}

export function diasQueFaltam(dias: number): string {
  if (dias === 0) return "hoje";
  if (dias === 1) return "amanhã";
  return `em ${dias} dias`;
}

// "AAAA-MM-DD" de um instante, no dia de São Paulo
const DIA_SP = new Intl.DateTimeFormat("en-CA", { timeZone: "America/Sao_Paulo" });
export function diaEmSaoPaulo(instante: Date | string): string {
  return DIA_SP.format(typeof instante === "string" ? new Date(instante) : instante);
}

export function diaCurto(iso: string): string {
  const [, mes, dia] = iso.slice(0, 10).split("-");
  return `${dia}/${mes}`;
}
