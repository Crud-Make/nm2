import { http, HttpResponse } from "msw";

import type { EspacoDaArvore } from "../api/clicknm";

// só os testes: o que a regra de tarefa lê do ClickNM (árvore, status do nó, equipe e tags)

export const ESPACO = "e5000000-0000-4000-8000-000000000001";
export const LISTA = "15000000-0000-4000-8000-000000000001";
export const OUTRA_LISTA = "15000000-0000-4000-8000-000000000002";
export const STATUS_FEITO = "57000000-0000-4000-8000-000000000002";
export const PESSOA = "a0000000-0000-4000-8000-0000000000aa";
export const TAG = "7a900000-0000-4000-8000-000000000001";

const lista = (id: string, nome: string, pastaId?: string) => ({
  id,
  espacoId: ESPACO,
  ...(pastaId === undefined ? {} : { pastaId }),
  nome,
  cor: "#64748b",
  entrada: false,
  statusProprios: false,
  abertas: 0,
});

const arvore: EspacoDaArvore[] = [
  {
    id: ESPACO,
    nome: "Escritório (exemplo)",
    cor: "#64748b",
    privado: false,
    padrao: true,
    membros: [],
    pastas: [],
    listas: [lista(LISTA, "Prazos"), lista(OUTRA_LISTA, "Arquivo")],
  },
];

const status = (id: string, nome: string, grupo: "nao_iniciado" | "ativo" | "fechado") => ({
  id,
  nome,
  cor: "#64748b",
  grupo,
  ordem: 0,
});

export const handlersDoClickNM = [
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: arvore })),
  http.get("*/v1/clicknm/:donoTipo/:id/status", ({ params }) =>
    HttpResponse.json({
      herdado: params.donoTipo !== "espacos",
      donoTipo: "espaco",
      donoId: ESPACO,
      itens: [
        status("57000000-0000-4000-8000-000000000001", "A fazer", "nao_iniciado"),
        status(STATUS_FEITO, "Feito", "fechado"),
      ],
    }),
  ),
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({ itens: [{ id: PESSOA, nome: "Pessoa de exemplo", papel: "atendente" }] }),
  ),
  http.get("*/v1/clicknm/espacos/:id/tags", () =>
    HttpResponse.json({
      itens: [{ id: TAG, espacoId: ESPACO, nome: "urgente (exemplo)", cor: "#64748b" }],
    }),
  ),
];
