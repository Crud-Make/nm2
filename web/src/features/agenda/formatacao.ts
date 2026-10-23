// a agenda do escritório é sempre no fuso de Brasília (spec 006, cenário 6), não no do navegador
const FUSO = "America/Sao_Paulo";

const formato = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  weekday: "short",
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

// "qui, 30/10 às 14h" (ou "às 14h30" quando não é hora cheia)
export function dataDaReuniao(iso: string): string {
  const partes = Object.fromEntries(
    formato.formatToParts(new Date(iso)).map((parte) => [parte.type, parte.value]),
  );
  const semana = (partes.weekday ?? "").replace(".", "");
  const minutos = partes.minute === "00" ? "" : partes.minute;
  return `${semana}, ${partes.day}/${partes.month} às ${Number(partes.hour)}h${minutos}`;
}
