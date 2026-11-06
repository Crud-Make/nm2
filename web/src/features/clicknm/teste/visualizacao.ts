import { http, HttpResponse } from "msw";

import type { TarefaNaLista } from "../api/tipos";
import type { GrupoConsulta, Visualizacao } from "../api/visualizacoes";
import { LISTA, PESSOA, STATUS } from "./dados";

// exemplos com cara de exemplo, só para os testes
export const VIS_LISTA = "d0000000-0000-4000-8000-000000000001";
export const VIS_QUADRO = "d0000000-0000-4000-8000-000000000002";

export function vis(extra?: Partial<Visualizacao>): Visualizacao {
  return {
    id: VIS_LISTA,
    tipo: "lista",
    nome: "Lista",
    dono: { tipo: "lista", id: LISTA },
    config: {},
    privada: false,
    protegida: false,
    fixada: false,
    padrao: true,
    salvarSozinho: false,
    minhas: false,
    podeEditar: true,
    criadaEm: "2026-11-01T12:00:00Z",
    atualizadaEm: "2026-11-01T12:00:00Z",
    ...extra,
  };
}

export function grupo(
  chave: string,
  rotulo: string,
  tarefas: TarefaNaLista[],
  total = tarefas.length,
): GrupoConsulta {
  return { chave, rotulo, total, tarefas };
}

// o que a tela da visualização lê além da consulta: status, campos, equipe, tags, tipos e o eu
export const apoio = [
  http.get("*/v1/clicknm/listas/:id/status", () =>
    HttpResponse.json({ herdado: true, donoTipo: "espaco", donoId: "x", itens: STATUS }),
  ),
  http.get("*/v1/clicknm/listas/:id/campos", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({ itens: [{ id: PESSOA, nome: "Pessoa exemplo", papel: "atendente" }] }),
  ),
  http.get("*/v1/clicknm/espacos/:id/tags", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/clicknm/tipos-tarefa", () => HttpResponse.json({ itens: [] })),
];

export function visualizacoes(itens: Visualizacao[] = [vis()]) {
  return http.get("*/v1/clicknm/visualizacoes", () => HttpResponse.json({ itens }));
}

// a consulta devolve os grupos; corpos guarda o que a tela mandou
export function consulta(grupos: GrupoConsulta[], corpos: unknown[] = []) {
  return http.post("*/v1/clicknm/consulta-tarefas", async ({ request }) => {
    corpos.push(await request.json());
    const total = grupos.reduce((n, g) => n + g.total, 0);
    return HttpResponse.json({ grupos, total });
  });
}
