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
