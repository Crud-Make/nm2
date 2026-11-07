import type { ColunaVisualizacao, ConfigVisualizacao } from "../../api/visualizacoes";
import { painelCompleto } from "../paineis/cards";
import { condicaoCompleta } from "./filtro/operadores";

export type Agrupamento = NonNullable<ConfigVisualizacao["agruparPor"]>;
export type ModoSubtarefas = NonNullable<ConfigVisualizacao["subtarefas"]>;

// condição pela metade fica só na tela: a consulta e o salvar levam o resto (no painel, também o
// filtro global e o de cada card)
export function configDaConsulta(config: ConfigVisualizacao): ConfigVisualizacao {
  if (config.filtroGlobal !== undefined || config.cards !== undefined) {
    config = painelCompleto(config);
  }
  if (config.filtros === undefined) return config;
  const condicoes = config.filtros.condicoes.filter(condicaoCompleta);
  return { ...config, filtros: { ...config.filtros, condicoes } };
}

// comparação sem depender da ordem das chaves (o servidor devolve na dele)
export function igual(a: unknown, b: unknown): boolean {
  if (a === b) return true;
  if (Array.isArray(a) || Array.isArray(b)) {
    if (!Array.isArray(a) || !Array.isArray(b) || a.length !== b.length) return false;
    return a.every((x, i) => igual(x, b[i]));
  }
  if (typeof a !== "object" || typeof b !== "object" || a === null || b === null) return false;
  const chaves = new Set([...Object.keys(a), ...Object.keys(b)]);
  return [...chaves].every((k) => igual(Reflect.get(a, k), Reflect.get(b, k)));
}

const SEM_FILTRO = { ligacao: "e", condicoes: [] } as const;

// o padrão do contrato preenchido: sem filtro, sem fechadas, subtarefas recolhidas
export function normalizar(config: ConfigVisualizacao): ConfigVisualizacao {
  return {
    ...config,
    filtros: config.filtros ?? { ...SEM_FILTRO, condicoes: [] },
    incluirFechadas: config.incluirFechadas ?? false,
    incluirSubtarefas: config.incluirSubtarefas ?? false,
    subtarefas: config.subtarefas ?? "recolhidas",
    ordenarPor: config.ordenarPor ?? [],
  };
}

export function mudouDe(local: ConfigVisualizacao, salva: ConfigVisualizacao) {
  return !igual(normalizar(configDaConsulta(local)), normalizar(salva));
}

// sem ordenação vale a ordem manual; só nela arrastar a linha faz sentido
export function emOrdemManual(config: ConfigVisualizacao) {
  const primeira = config.ordenarPor?.[0];
  return primeira === undefined || primeira.campo === "ordem";
}

export function agrupamentoDe(config: ConfigVisualizacao): Agrupamento {
  return config.agruparPor ?? { tipo: "status" };
}

// sem colunas escolhidas, a Lista mostra as da 055-B: status, responsáveis e prazo
const COLUNAS_PADRAO: ColunaVisualizacao[] = [
  { campo: "responsaveis" },
  { campo: "prazo" },
  { campo: "status" },
];

export function colunasDe(config: ConfigVisualizacao): ColunaVisualizacao[] {
  return config.colunas ?? COLUNAS_PADRAO;
}
