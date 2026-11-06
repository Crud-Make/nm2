import { ErroDaApi } from "@/api/erro";

const FUSO = "America/Sao_Paulo";
const DATA_HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
const DATA = new Intl.DateTimeFormat("pt-BR", { timeZone: FUSO });

// dd/mm/aaaa hh:mm no fuso do escritório (rules/telas.md)
export const dataHora = (iso: string) => DATA_HORA.format(new Date(iso)).replace(",", "");
// data sem hora ("2026-11-06") é dia de calendário, não instante: lê como meio-dia para não virar o dia anterior
export const soData = (dia: string) => DATA.format(new Date(`${dia}T12:00:00-03:00`));

// o title do Problem Details quando o servidor diz o porquê; senão a frase de quem chamou
export function falha(erro: unknown, reserva: string): string {
  if (erro instanceof ErroDaApi) {
    if (erro.status === 403) return "Só quem escreveu pode mudar ou apagar este comentário.";
    if (erro.titulo !== undefined && erro.titulo !== "") return erro.titulo;
  }
  return reserva;
}
