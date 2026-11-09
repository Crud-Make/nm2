import type { Espaco, Lista, Status, TarefaCompleta, TarefaNaLista } from "../api/tipos";

// exemplos com cara de exemplo, só para os testes
export const ESPACO = "e0000000-0000-4000-8000-000000000001";
export const PASTA = "e0000000-0000-4000-8000-000000000002";
export const LISTA = "e0000000-0000-4000-8000-000000000003";
export const LISTA_2 = "e0000000-0000-4000-8000-000000000004";
export const A_FAZER = "50000000-0000-4000-8000-000000000001";
export const ANDAMENTO = "50000000-0000-4000-8000-000000000002";
export const FEITO = "50000000-0000-4000-8000-000000000003";
export const TAREFA = "70000000-0000-4000-8000-000000000001";
export const TAREFA_2 = "70000000-0000-4000-8000-000000000002";
export const PESSOA = "90000000-0000-4000-8000-000000000001";
export const CHECKLIST = "c0000000-0000-4000-8000-000000000001";
export const ITEM = "c1000000-0000-4000-8000-000000000001";

export function status(id: string, nome: string, grupo: Status["grupo"], ordem = 0): Status {
  return { id, nome, cor: "#6b7280", grupo, ordem };
}

export const STATUS: Status[] = [
  status(FEITO, "Concluído", "fechado"),
  status(A_FAZER, "A fazer", "nao_iniciado"),
  status(ANDAMENTO, "Em andamento", "ativo"),
];

export function lista(id: string, nome: string, extra?: Partial<Lista>): Lista {
  return {
    id,
    espacoId: ESPACO,
    nome,
    cor: "#6b7280",
    entrada: false,
    statusProprios: false,
    abertas: 2,
    ...extra,
  };
}

export function espaco(extra?: Partial<Espaco>): Espaco {
  return {
    id: ESPACO,
    nome: "Equipe",
    cor: "#6b7280",
    privado: false,
    padrao: true,
    membros: [],
    pastas: [
      {
        id: PASTA,
        espacoId: ESPACO,
        nome: "Pasta exemplo",
        cor: "#6b7280",
        statusProprios: false,
        listas: [lista(LISTA_2, "Lista da pasta", { pastaId: PASTA })],
      },
    ],
    listas: [lista(LISTA, "Entrada", { entrada: true })],
    ...extra,
  };
}

export function tarefa(id: string, descricao: string, statusId: string): TarefaNaLista {
  return { id, descricao, statusId, prioridade: "media", fatal: false };
}

export function ficha(extra?: Partial<TarefaCompleta>): TarefaCompleta {
  return {
    id: TAREFA,
    descricao: "Tarefa de exemplo",
    prioridade: "media",
    status: "pendente",
    precisaAjuda: false,
    fatal: false,
    origem: "pessoa",
    criadaEm: "2026-11-01T12:00:00Z",
    atualizadaEm: "2026-11-01T12:00:00Z",
    listaId: LISTA,
    statusId: A_FAZER,
    responsaveis: [],
    observadores: [],
    tags: [],
    subtarefasDiretas: [],
    checklists: [],
    esperaPor: [],
    bloqueia: [],
    relacionadas: [],
    anexos: [],
    tempoEmStatus: [],
    campos: [],
    tempo: { lancadoSeg: 0, lancadoComSubtarefasSeg: 0, porPessoa: [] },
    ...extra,
  };
}
