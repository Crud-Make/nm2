import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, vi } from "vitest";

import type { ConexaoClickUp } from "../api/conexao-clickup";
import type { Bloqueio, Conflito, Importacao } from "../api/importacoes";
import { TelaDoClickNM } from "../componentes/tela-do-clicknm";
import { espaco } from "./dados";
import { semTempo } from "./tempo";

export const ID = "a0000000-0000-4000-8000-000000000001";
export const BASE = "*/v1/clicknm/importacoes";
export const TOKEN = "pk_exemplo_de_teste";

export const CADASTRADA: ConexaoClickUp = {
  cadastrada: true,
  tokenFinal: "a1b2",
  cadastradaPor: "Pessoa de exemplo",
  cadastradaEm: "2026-11-05T12:00:00Z",
};

export function importacao(extra?: Partial<Importacao>): Importacao {
  return {
    id: ID,
    fonte: "clickup",
    workspaceId: "w1",
    workspaceNome: "Workspace de exemplo",
    espacoIds: ["e1"],
    estado: "rodando",
    temToken: true,
    progresso: { fase: "tarefas", tipos: { tarefa: { feitos: 40, total: 120 } } },
    criadaEm: "2026-11-06T13:05:00Z",
    ...extra,
  };
}

export const RELATORIO: NonNullable<Importacao["relatorio"]> = {
  contagens: { tarefa: { importados: 118, atualizados: 2 } },
  falhas: [
    { tipo: "anexo", idExterno: "x1", nome: "contrato.pdf", motivo: "anexo acima de 100 MB" },
  ],
  falhasTotal: 4,
  pessoasSemPar: [{ nome: "Pessoa de exemplo", email: "exemplo@exemplo.test" }],
  camposSemPar: [{ nome: "Botão de exemplo", tipo: "button" }],
  automacoes: ["Automação de exemplo"],
};

export const lista = (itens: Importacao[]) => http.get(BASE, () => HttpResponse.json({ itens }));
// o id por extenso: "/:id" pegaria também /conexao e /conflitos
export const uma = (i: Importacao) => http.get(`${BASE}/${ID}`, () => HttpResponse.json(i));
export const conexao = (c: ConexaoClickUp) =>
  http.get(`${BASE}/conexao`, () => HttpResponse.json(c));
export const papel = (p: "admin" | "gestor") =>
  http.get("*/v1/eu", () => HttpResponse.json({ id: "u1", nome: "Pessoa de exemplo", papel: p }));
export const bloqueios = (itens: Bloqueio[], total = itens.length) =>
  http.get(`${BASE}/:id/bloqueios`, () => HttpResponse.json({ itens, total }));
export const conflitos = (itens: Conflito[], total = itens.length) =>
  http.get(`${BASE}/conflitos`, () => HttpResponse.json({ itens, total }));

// o que a tela sempre pede; o teste sobrepõe o que interessa
const PADRAO = [
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] })),
  ...semTempo,
  papel("admin"),
  conexao(CADASTRADA),
  conflitos([]),
  bloqueios([]),
  http.post(`${BASE}/workspaces`, () =>
    HttpResponse.json({ itens: [{ id: "w1", nome: "Workspace de exemplo", membros: 5 }] }),
  ),
  http.post(`${BASE}/espacos`, () =>
    HttpResponse.json({
      itens: [
        { id: "e1", nome: "Previdenciário de exemplo", privado: false },
        { id: "e2", nome: "Diretoria de exemplo", privado: true },
      ],
    }),
  ),
];

export function ligarServidor() {
  const servidor = setupServer();
  beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
  afterEach(() => {
    servidor.resetHandlers();
    vi.useRealTimers();
  });
  afterAll(() => servidor.close());
  // a tela mora na rota /clicknm/importar; aqui a rota já está aberta, salvo quando o teste diz o contrário
  return (handlers: RequestHandler[], opcoes?: { aberta?: boolean; podeConfigurar?: boolean }) => {
    servidor.use(...handlers, ...PADRAO);
    return montar(opcoes);
  };
}

function montar(opcoes?: { aberta?: boolean; podeConfigurar?: boolean }) {
  const cache = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const rota = { aberta: opcoes?.aberta ?? true, aoAbrir: vi.fn(), aoFechar: vi.fn() };
  const aoIrParaTarefa = vi.fn();
  render(
    <QueryClientProvider client={cache}>
      <TelaDoClickNM
        aberto={undefined}
        visId={undefined}
        tarefaId={undefined}
        podeConfigurar={opcoes?.podeConfigurar ?? true}
        linkDe={() => ""}
        aoAbrir={vi.fn()}
        aoTrocarVis={vi.fn()}
        aoAbrirTarefa={vi.fn()}
        aoIrParaTarefa={aoIrParaTarefa}
        importacao={rota}
      />
    </QueryClientProvider>,
  );
  return { ...rota, aoIrParaTarefa, noCache: () => tudoDoCache(cache) };
}

// tudo o que o TanStack guarda: chaves, dados, variáveis e erros
function tudoDoCache(cache: QueryClient) {
  return JSON.stringify([
    cache
      .getQueryCache()
      .getAll()
      .map((q) => [q.queryKey, q.state]),
    cache
      .getMutationCache()
      .getAll()
      .map((m) => [m.options.mutationKey, m.state]),
  ]);
}

export const abrir = () => screen.findByRole("region", { name: "Importar do ClickUp" });
export const caixa = (name: RegExp) => screen.findByRole<HTMLInputElement>("checkbox", { name });
export const botao = (name: string) => screen.getByRole<HTMLButtonElement>("button", { name });
export const clicar = async (name: string | RegExp) =>
  fireEvent.click(await screen.findByRole("button", { name }));
