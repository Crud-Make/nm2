import type { AlvoDaMeta, Meta } from "../api/metas";
import { PESSOA } from "./dados";

// exemplos com cara de exemplo, só para os testes
export const META = "a0000000-0000-4000-8000-000000000001";
export const PASTA_DE_METAS = "a1000000-0000-4000-8000-000000000001";
export const ALVO_NUMERO = "a2000000-0000-4000-8000-000000000001";
export const ALVO_SIM_NAO = "a2000000-0000-4000-8000-000000000002";
export const ALVO_TAREFAS = "a2000000-0000-4000-8000-000000000003";

const EU = { id: PESSOA, nome: "Pessoa exemplo" };

export function alvo(extra: Partial<AlvoDaMeta> & Pick<AlvoDaMeta, "id" | "tipo">): AlvoDaMeta {
  return { metaId: META, nome: "Alvo exemplo", ordem: 0, progresso: 0, ...extra };
}

export const ALVOS: AlvoDaMeta[] = [
  alvo({
    id: ALVO_NUMERO,
    tipo: "numero",
    nome: "Petições protocoladas",
    progresso: 0.5,
    inicio: 0,
    alvo: 10,
    atual: 5,
    unidade: "petições",
    historico: [
      {
        id: "a3000000-0000-4000-8000-000000000001",
        alvoId: ALVO_NUMERO,
        atual: 5,
        nota: "Semana fechada",
        usuario: EU,
        criadoEm: "2026-11-05T15:30:00Z",
      },
    ],
  }),
  alvo({ id: ALVO_SIM_NAO, tipo: "sim_nao", nome: "Contrato assinado", feito: false }),
  alvo({
    id: ALVO_TAREFAS,
    tipo: "tarefas",
    nome: "Tarefas do mutirão",
    progresso: 0.75,
    tarefasConcluidas: 3,
    tarefasTotal: 4,
  }),
];

export function meta(extra?: Partial<Meta>): Meta {
  return {
    id: META,
    numero: 7,
    nome: "Meta exemplo",
    privada: false,
    progresso: 0.42,
    alvos: [],
    donos: [EU],
    criadoPor: EU,
    criadoEm: "2026-11-01T12:00:00Z",
    atualizadoEm: "2026-11-01T12:00:00Z",
    prazo: "2026-12-31",
    ...extra,
  };
}
