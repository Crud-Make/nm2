import type { Periodo } from "./api/painel";
import { somarDias, segundaDaSemana } from "./semana";

const MESES = [
  "janeiro",
  "fevereiro",
  "março",
  "abril",
  "maio",
  "junho",
  "julho",
  "agosto",
  "setembro",
  "outubro",
  "novembro",
  "dezembro",
];

// primeiro dia do período que contém o dia: dia 1 ou a segunda-feira (igual ao servidor)
export function inicioDoPeriodo(periodo: Periodo, dia: string): string {
  return periodo === "mensal" ? `${dia.slice(0, 7)}-01` : segundaDaSemana(dia);
}

// início do período seguinte ao que contém o dia
export function proximoPeriodo(periodo: Periodo, dia: string): string {
  if (periodo === "semanal") return somarDias(segundaDaSemana(dia), 7);
  const ano = Number(dia.slice(0, 4));
  const mes = Number(dia.slice(5, 7));
  const [a, m] = mes === 12 ? [ano + 1, 1] : [ano, mes + 1];
  return `${a}-${String(m).padStart(2, "0")}-01`;
}

// "novembro de 2026" ou "semana de 02/11"
export function nomeDoPeriodo(periodo: Periodo, inicio: string): string {
  if (periodo === "semanal") return `semana de ${inicio.slice(8, 10)}/${inicio.slice(5, 7)}`;
  return `${MESES[Number(inicio.slice(5, 7)) - 1] ?? ""} de ${inicio.slice(0, 4)}`;
}
