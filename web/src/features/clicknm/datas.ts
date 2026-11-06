// fuso do escritório: America/Sao_Paulo, sem horário de verão desde 2019 (sempre -03:00)
const FUSO = "America/Sao_Paulo";
const DESLOCAMENTO = "-03:00";

const PARTES = new Intl.DateTimeFormat("en-CA", {
  timeZone: FUSO,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

const DIA = new Intl.DateTimeFormat("pt-BR", { timeZone: FUSO, dateStyle: "short" });
const DIA_E_HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  dateStyle: "short",
  timeStyle: "short",
});

// valor do <input type="date"> ou "datetime-local", no fuso do escritório
export function paraCampo(iso: string | undefined, comHora: boolean): string {
  if (iso === undefined) return "";
  const p = Object.fromEntries(PARTES.formatToParts(new Date(iso)).map((x) => [x.type, x.value]));
  const dia = `${p.year}-${p.month}-${p.day}`;
  return comHora ? `${dia}T${p.hour}:${p.minute}` : dia;
}

// sem hora, grava a meia-noite; o prazoComHora = false diz que vale o dia todo
export function doCampo(valor: string, comHora: boolean): string | null {
  if (valor === "") return null;
  return comHora ? `${valor}:00${DESLOCAMENTO}` : `${valor}T00:00:00${DESLOCAMENTO}`;
}

export function formatarData(iso: string | undefined, comHora: boolean): string {
  if (iso === undefined) return "—";
  return (comHora ? DIA_E_HORA : DIA).format(new Date(iso));
}
