import { SITUACOES } from "./formatacao";
import type { Situacao } from "./tipos";

export const AREAS = ["painel", "processos", "movimentacoes", "prazos", "jurimetria"] as const;
export const PERIODOS = ["hoje", "7", "30", "tudo"] as const;

export type Area = (typeof AREAS)[number];
export type Periodo = (typeof PERIODOS)[number];

// filtros e o processo aberto ficam na URL (decisão 005). Sem area, a tela abre no Painel.
export interface BuscaDeProcessos {
  area?: Area;
  periodo?: Periodo;
  leitura?: "naoLidas";
  prazo?: "com";
  movimentacao?: string;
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
    area: AREAS.find((a) => a === busca.area),
    periodo: PERIODOS.find((p) => p === busca.periodo),
    leitura: busca.leitura === "naoLidas" ? "naoLidas" : undefined,
    prazo: busca.prazo === "com" ? "com" : undefined,
    movimentacao: texto(busca.movimentacao),
    situacao: SITUACOES.find(([s]) => s === busca.situacao)?.[0],
    parado: ligado(busca.parado),
    semCliente: ligado(busca.semCliente),
    busca: texto(busca.busca)?.slice(0, 100),
    aberto: texto(busca.aberto),
    novo: ligado(busca.novo),
  };
}

// cadastro e ficha continuam na aba Processos mesmo se a URL ainda disser outra aba
export function areaEfetiva(busca: BuscaDeProcessos): Area {
  if (busca.novo === 1 || busca.aberto !== undefined) return "processos";
  return busca.area ?? "painel";
}
