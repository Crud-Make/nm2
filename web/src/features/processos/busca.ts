import { SITUACOES } from "./formatacao";
import type { Situacao } from "./tipos";

// filtros e o processo aberto ficam na URL (decisão 005)
export interface BuscaDeProcessos {
  situacao?: Situacao;
  parado?: 1;
  semCliente?: 1;
  busca?: string;
  aberto?: string;
  novo?: 1;
}

function texto(valor: unknown): string | undefined {
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

function ligado(valor: unknown): 1 | undefined {
  return valor === 1 || valor === "1" ? 1 : undefined;
}

export function validarBuscaDeProcessos(busca: Record<string, unknown>): BuscaDeProcessos {
  return {
    situacao: SITUACOES.find(([s]) => s === busca.situacao)?.[0],
    parado: ligado(busca.parado),
    semCliente: ligado(busca.semCliente),
    busca: texto(busca.busca)?.slice(0, 100),
    aberto: texto(busca.aberto),
    novo: ligado(busca.novo),
  };
}
