import type { ObservacaoTarefa, Tarefa } from "../rotulos";

export const ID = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
export const ID_ANA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01";
export const ANA = { id: ID_ANA, nome: "Ana Lima" };

export function tarefa(sobre: Partial<Tarefa> = {}): Tarefa {
  return {
    id: ID,
    descricao: "Protocolar contestação",
    prioridade: "media",
    status: "pendente",
    precisaAjuda: false,
    fatal: false,
    origem: "pessoa",
    responsavel: ANA,
    criadaEm: "2026-11-01T15:00:00.000Z",
    atualizadaEm: "2026-11-01T15:00:00.000Z",
    ...sobre,
  };
}

export function observacao(
  texto: string,
  id = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c20",
): ObservacaoTarefa {
  return { id, texto, autor: ANA, criadaEm: "2026-11-01T16:00:00.000Z" };
}
