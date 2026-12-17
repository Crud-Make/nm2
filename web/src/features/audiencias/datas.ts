// audiência é sempre no fuso de Brasília, não no do navegador (rules/telas.md)
const FUSO = "America/Sao_Paulo";
// São Paulo está em UTC-3 o ano todo desde 2019 (sem horário de verão)
const DESLOCAMENTO = "-03:00";

const chaveDoDia = new Intl.DateTimeFormat("en-CA", {
  timeZone: FUSO,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});
const horaCurta = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
export const DIA_E_HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
export const DIA_E_HORA_POR_EXTENSO = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  weekday: "long",
  day: "2-digit",
  month: "long",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
export const DATA_POR_EXTENSO = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  weekday: "long",
  day: "2-digit",
  month: "long",
  year: "numeric",
});
const GRUPO = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "UTC",
  weekday: "long",
  day: "2-digit",
  month: "long",
});

// "2026-11-10": o dia da audiência em Brasília
export function diaDe(iso: string | Date): string {
  return chaveDoDia.format(typeof iso === "string" ? new Date(iso) : iso);
}

export function horaDe(iso: string): string {
  return horaCurta.format(new Date(iso));
}

export function rotuloDoDia(dia: string, hoje = diaDe(new Date())): string {
  return dia === hoje ? "Hoje" : GRUPO.format(new Date(`${dia}T00:00:00Z`));
}

// data (aaaa-mm-dd) e hora (hh:mm) digitadas em Brasília viram o instante ISO da API
export function paraIso(data: string, hora: string): string {
  return new Date(`${data}T${hora}:00${DESLOCAMENTO}`).toISOString();
}

// começo do dia em Brasília, em ISO, para os filtros de/ate da API
export function inicioDoDia(dia: string): string {
  return paraIso(dia, "00:00");
}

export function somarDias(dia: string, dias: number): string {
  const d = new Date(`${dia}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + dias);
  return d.toISOString().slice(0, 10);
}

// o mês como "aaaa-mm"; os dias da grade começam no domingo e terminam no sábado
export function diasDaGrade(mes: string): string[] {
  const primeiro = `${mes}-01`;
  const inicio = somarDias(primeiro, -new Date(`${primeiro}T00:00:00Z`).getUTCDay());
  const ultimo = somarDias(proximoMes(mes, 1) + "-01", -1);
  const fim = somarDias(ultimo, 6 - new Date(`${ultimo}T00:00:00Z`).getUTCDay());
  const dias: string[] = [];
  for (let d = inicio; d <= fim; d = somarDias(d, 1)) dias.push(d);
  return dias;
}

export function proximoMes(mes: string, passo: number): string {
  const [ano, m] = mes.split("-").map(Number);
  const d = new Date(Date.UTC(ano ?? 0, (m ?? 1) - 1 + passo, 1));
  return d.toISOString().slice(0, 7);
}

export function porDia<T extends { dataHora: string }>(itens: T[]): Map<string, T[]> {
  const grupos = new Map<string, T[]>();
  for (const item of itens) {
    const dia = diaDe(item.dataHora);
    grupos.set(dia, [...(grupos.get(dia) ?? []), item]);
  }
  return grupos;
}

// segunda-feira da semana do dia (aaaa-mm-dd); a agenda vai de segunda a domingo
export function inicioDaSemana(dia: string): string {
  const semana = new Date(`${dia}T00:00:00Z`).getUTCDay();
  return somarDias(dia, semana === 0 ? -6 : 1 - semana);
}

export function diasDaSemana(segunda: string): string[] {
  return Array.from({ length: 7 }, (_, i) => somarDias(segunda, i));
}

const DIA_DA_SEMANA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "UTC",
  weekday: "short",
});
const DIA_E_MES = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "UTC",
  day: "2-digit",
  month: "short",
});

// "seg" e "16 de dez." para o cabeçalho de cada coluna
export function cabecalhoDoDia(dia: string): {
  semana: string;
  data: string;
  numero: string;
} {
  const d = new Date(`${dia}T00:00:00Z`);
  return {
    semana: DIA_DA_SEMANA.format(d).replace(".", ""),
    data: DIA_E_MES.format(d),
    numero: dia.slice(8, 10),
  };
}

// "14 a 20 de dezembro de 2026"
export function rotuloDaSemana(segunda: string): string {
  const fim = somarDias(segunda, 6);
  const mes = new Intl.DateTimeFormat("pt-BR", {
    timeZone: "UTC",
    month: "long",
  });
  const [a, b] = [new Date(`${segunda}T00:00:00Z`), new Date(`${fim}T00:00:00Z`)];
  const inicio =
    a.getUTCMonth() === b.getUTCMonth()
      ? segunda.slice(8, 10)
      : `${segunda.slice(8, 10)} de ${mes.format(a)}`;
  return `${inicio} a ${fim.slice(8, 10)} de ${mes.format(b)} de ${fim.slice(0, 4)}`;
}

// minutos desde a meia-noite em Brasília, para posicionar o cartão na grade de horas
export function minutosDe(iso: string): number {
  const [h = 0, m = 0] = horaDe(iso).split(":").map(Number);
  return h * 60 + m;
}

const MES_E_ANO = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "UTC",
  month: "long",
  year: "numeric",
});

// "dezembro de 2026"
export function rotuloDoMes(mes: string): string {
  return MES_E_ANO.format(new Date(`${mes}-01T00:00:00Z`));
}

// fim previsto da audiência: o término informado ou, sem ele, uma hora depois do início (spec 081)
export function fimDe(a: { dataHora: string; dataHoraFim?: string | null }): string {
  if (a.dataHoraFim) return a.dataHoraFim;
  return new Date(new Date(a.dataHora).getTime() + 60 * 60 * 1000).toISOString();
}

// "10:00–11:00"
export function faixaDe(a: { dataHora: string; dataHoraFim?: string | null }): string {
  return `${horaDe(a.dataHora)}–${horaDe(fimDe(a))}`;
}
