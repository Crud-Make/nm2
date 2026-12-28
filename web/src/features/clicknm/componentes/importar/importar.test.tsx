import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { delay, http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Importacao } from "../../api/importacoes";
import { espaco } from "../../teste/dados";
import { semTempo } from "../../teste/tempo";
import { TelaDoClickNM } from "../tela-do-clicknm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.useRealTimers();
});
afterAll(() => servidor.close());

const ID = "a0000000-0000-4000-8000-000000000001";
const BASE = "*/v1/clicknm/importacoes";
const TOKEN = "pk_exemplo_de_teste";

function importacao(extra?: Partial<Importacao>): Importacao {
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

const RELATORIO: NonNullable<Importacao["relatorio"]> = {
  contagens: { tarefa: { importados: 118, atualizados: 2 } },
  falhas: [{ tipo: "anexo", idExterno: "x1", nome: "contrato.pdf", motivo: "acima de 25 MB" }],
  falhasTotal: 4,
  pessoasSemPar: [{ nome: "Pessoa de exemplo", email: "exemplo@exemplo.test" }],
  camposSemPar: [{ nome: "Botão de exemplo", tipo: "button" }],
  automacoes: ["Automação de exemplo"],
};

const arvore = http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] }));
const lista = (itens: Importacao[]) => http.get(BASE, () => HttpResponse.json({ itens }));

let cache: QueryClient;

// a tela mora na rota /clicknm/importar; aqui a rota já está aberta, salvo quando o teste diz o contrário
function montar(
  handlers: RequestHandler[],
  opcoes?: { aberta?: boolean; podeConfigurar?: boolean },
) {
  servidor.use(...handlers, ...semTempo, arvore);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  cache = queryClient;
  const importacaoDaRota = {
    aberta: opcoes?.aberta ?? true,
    aoAbrir: vi.fn(),
    aoFechar: vi.fn(),
  };
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoClickNM
        aberto={undefined}
        visId={undefined}
        tarefaId={undefined}
        podeConfigurar={opcoes?.podeConfigurar ?? true}
        linkDe={() => ""}
        aoAbrir={vi.fn()}
        aoTrocarVis={vi.fn()}
        aoAbrirTarefa={vi.fn()}
        aoIrParaTarefa={vi.fn()}
        importacao={importacaoDaRota}
      />
    </QueryClientProvider>,
  );
  return importacaoDaRota;
}

function abrir() {
  return screen.findByRole("region", { name: "Importar do ClickUp" });
}

async function conferirToken() {
  const campo = await screen.findByLabelText("Token pessoal do ClickUp");
  fireEvent.change(campo, { target: { value: TOKEN } });
  fireEvent.click(screen.getByRole("button", { name: "Conferir token" }));
  return campo;
}

const workspaces = http.post(`${BASE}/workspaces`, () =>
  HttpResponse.json({ itens: [{ id: "w1", nome: "Workspace de exemplo", membros: 5 }] }),
);

const espacos = http.post(`${BASE}/espacos`, () =>
  HttpResponse.json({
    itens: [
      { id: "e1", nome: "Previdenciário de exemplo", privado: false },
      { id: "e2", nome: "Diretoria de exemplo", privado: true },
    ],
  }),
);

// tudo o que o TanStack guarda: chaves, dados, variáveis e erros
function noCache() {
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

const caixa = (name: RegExp) => screen.findByRole<HTMLInputElement>("checkbox", { name });
const botao = (name: string) => screen.getByRole<HTMLButtonElement>("button", { name });

describe("rota /clicknm/importar", () => {
  it("o botão da árvore navega para a rota e o Fechar sai dela", async () => {
    const rota = montar([lista([])], { aberta: false });
    fireEvent.click(await screen.findByRole("button", { name: "Importar do ClickUp" }));
    expect(rota.aoAbrir).toHaveBeenCalledOnce();
    expect(screen.queryByRole("region", { name: "Importar do ClickUp" })).toBeNull();
  });

  it("com a rota aberta mostra a tela, e o Fechar volta para o ClickNM", async () => {
    const rota = montar([lista([])]);
    const tela = await abrir();
    fireEvent.click(within(tela).getByRole("button", { name: "Fechar" }));
    expect(rota.aoFechar).toHaveBeenCalledOnce();
  });

  it("quem não pode configurar não vê a tela nem o botão", async () => {
    montar([lista([])], { podeConfigurar: false });
    await screen.findByText("Escolha uma lista na barra ao lado");
    expect(screen.queryByRole("region", { name: "Importar do ClickUp" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Importar do ClickUp" })).toBeNull();
  });
});

describe("começar a importação do ClickUp", () => {
  it("mostra o token recusado e o ClickUp fora perto do campo", async () => {
    let status = 422;
    montar([
      lista([]),
      http.post(`${BASE}/workspaces`, () =>
        HttpResponse.json({ status, title: "token_invalido" }, { status }),
      ),
    ]);
    await abrir();
    const campo = await conferirToken();
    expect(campo.getAttribute("type")).toBe("password");
    expect(campo.getAttribute("autocomplete")).toBe("off");
    expect((await screen.findByRole("alert")).textContent).toContain("O ClickUp recusou o token");
    status = 502;
    fireEvent.click(screen.getByRole("button", { name: "Conferir token" }));
    await screen.findByText(/O ClickUp não respondeu/);
  });

  it("confere o token, marca um espaço, importa só ele com chave e limpa o campo", async () => {
    const pedidos: { corpo: unknown; chave: string | null }[] = [];
    montar([
      lista([]),
      workspaces,
      espacos,
      http.post(BASE, async ({ request }) => {
        pedidos.push({
          corpo: await request.json(),
          chave: request.headers.get("Idempotency-Key"),
        });
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
      http.get(`${BASE}/:id`, () => HttpResponse.json(importacao({ estado: "na_fila" }))),
    ]);
    await abrir();
    const campo = await conferirToken();
    expect(
      (await screen.findByRole<HTMLInputElement>("radio", { name: /Workspace de exemplo/ }))
        .checked,
    ).toBe(true);
    expect((await caixa(/Previdenciário/)).checked).toBe(false);
    expect((await caixa(/Diretoria de exemplo.*privado/)).checked).toBe(false);
    expect(botao("Importar").disabled).toBe(true);
    screen.getByText(/Convidados do ClickUp ficam de fora/);
    screen.getByText("Nada muda no ClickUp.");
    fireEvent.click(await caixa(/Diretoria/));
    fireEvent.click(botao("Importar 1 espaço"));
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([
      {
        corpo: { token: TOKEN, workspaceId: "w1", espacoIds: ["e2"] },
        chave: expect.any(String),
      },
    ]);
    expect(campo.isConnected).toBe(false);
    expect(noCache()).not.toContain(TOKEN);
  });

  it("com 409 avisa que já há uma rodando e leva até ela", async () => {
    let itens: Importacao[] = [];
    montar([
      http.get(BASE, () => HttpResponse.json({ itens })),
      workspaces,
      espacos,
      http.post(BASE, () => HttpResponse.json({ status: 409, title: "ativa" }, { status: 409 })),
      http.get(`${BASE}/:id`, () => HttpResponse.json(importacao())),
    ]);
    await abrir();
    await conferirToken();
    fireEvent.click(await caixa(/Previdenciário/));
    fireEvent.click(botao("Importar 1 espaço"));
    await screen.findByText("Já há uma importação rodando.");
    itens = [importacao()];
    fireEvent.click(screen.getByRole("button", { name: "Acompanhar a importação" }));
    await screen.findByText("Fase 3 de 7: Tarefas");
    expect(screen.getByText("40/120").className).toContain("tabular-nums");
  });
});

describe("acompanhar a importação do ClickUp", () => {
  it("relê a cada 3 s enquanto roda e para quando conclui, com o relatório", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let leituras = 0;
    montar([
      lista([importacao()]),
      http.get(`${BASE}/:id`, () => {
        leituras += 1;
        return HttpResponse.json(
          leituras < 3 ? importacao() : importacao({ estado: "concluida", relatorio: RELATORIO }),
        );
      }),
    ]);
    await abrir();
    await screen.findByText("Fase 3 de 7: Tarefas");
    await act(() => vi.advanceTimersByTimeAsync(3_000));
    await waitFor(() => expect(leituras).toBe(2));
    await act(() => vi.advanceTimersByTimeAsync(3_000));
    const relatorio = await screen.findByRole("region", { name: "Relatório" });
    await act(() => vi.advanceTimersByTimeAsync(9_000));
    expect(leituras).toBe(3);
    expect(within(relatorio).getByText("118").className).toContain("tabular-nums");
    within(relatorio).getByText("e mais 3");
    within(relatorio).getByText(/convide para a equipe e use Reler tudo/);
    within(relatorio).getByText("exemplo@exemplo.test");
    within(relatorio).getByText("Botão de exemplo");
    within(relatorio).getByText("Automação de exemplo");
  });

  it("falhou por token: pede o token novo e retoma com ele", async () => {
    const corpos: unknown[] = [];
    const falhou = importacao({ estado: "falhou", motivo: "token_invalido" });
    montar([
      lista([falhou]),
      http.get(`${BASE}/:id`, () => HttpResponse.json(falhou)),
      http.post(`${BASE}/:id/retomar`, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
    ]);
    await abrir();
    fireEvent.click(await screen.findByRole("button", { name: /Workspace de exemplo/ }));
    await screen.findByText(/Cole um token novo para retomar/);
    const campo = screen.getByLabelText("Token novo do ClickUp");
    expect(screen.getByRole<HTMLButtonElement>("button", { name: "Retomar" }).disabled).toBe(true);
    fireEvent.change(campo, { target: { value: TOKEN } });
    fireEvent.click(screen.getByRole("button", { name: "Retomar" }));
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ token: TOKEN }]);
  });

  it("apaga o token só depois de confirmar", async () => {
    let apagou = 0;
    const concluida = importacao({ estado: "concluida", relatorio: RELATORIO });
    montar([
      lista([concluida]),
      http.get(`${BASE}/:id`, () => HttpResponse.json(concluida)),
      http.delete(`${BASE}/:id/token`, () => {
        apagou += 1;
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    await abrir();
    fireEvent.click(await screen.findByRole("button", { name: /Workspace de exemplo/ }));
    fireEvent.click(await screen.findByRole("button", { name: "Apagar token" }));
    expect(apagou).toBe(0);
    fireEvent.click(screen.getByRole("button", { name: "Confirmar e apagar" }));
    await waitFor(() => expect(apagou).toBe(1));
  });
});

describe("escolher os espaços do ClickUp", () => {
  const dois = http.post(`${BASE}/workspaces`, () =>
    HttpResponse.json({
      itens: [
        { id: "w1", nome: "Workspace de exemplo", membros: 5 },
        { id: "w2", nome: "Outro de exemplo", membros: 2 },
      ],
    }),
  );

  it("Todos e Nenhum marcam a lista, e trocar de workspace limpa a escolha", async () => {
    const pedidos: unknown[] = [];
    montar([
      lista([]),
      dois,
      http.post<never, { workspaceId: string }>(`${BASE}/espacos`, async ({ request }) => {
        const corpo = await request.json();
        pedidos.push(corpo);
        const itens = ["a", "b"].map((x) => ({
          id: `${corpo.workspaceId}-${x}`,
          nome: `Espaço ${x} de ${corpo.workspaceId}`,
          privado: false,
        }));
        return HttpResponse.json({ itens });
      }),
      http.post(BASE, async ({ request }) => {
        pedidos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
      http.get(`${BASE}/:id`, () => HttpResponse.json(importacao({ estado: "na_fila" }))),
    ]);
    await abrir();
    await conferirToken();
    await caixa(/Espaço a de w1/);
    fireEvent.click(botao("Todos"));
    botao("Importar 2 espaços");
    fireEvent.click(botao("Nenhum"));
    expect(botao("Importar").disabled).toBe(true);
    fireEvent.click(botao("Todos"));
    fireEvent.click(screen.getByRole("radio", { name: /Outro de exemplo/ }));
    expect((await caixa(/Espaço a de w2/)).checked).toBe(false);
    expect(screen.queryByText("Espaço a de w1")).toBeNull();
    fireEvent.click(botao("Todos"));
    fireEvent.click(botao("Importar 2 espaços"));
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([
      { token: TOKEN, workspaceId: "w1" },
      { token: TOKEN, workspaceId: "w2" },
      { token: TOKEN, workspaceId: "w2", espacoIds: ["w2-a", "w2-b"] },
    ]);
  });

  it("erro ao carregar os espaços deixa tentar de novo, e a lista vazia é dita", async () => {
    let falha = true;
    montar([
      lista([]),
      workspaces,
      http.post(`${BASE}/espacos`, async () => {
        await delay(150);
        return falha
          ? HttpResponse.json({ status: 502, title: "fora" }, { status: 502 })
          : HttpResponse.json({ itens: [] });
      }),
    ]);
    await abrir();
    await conferirToken();
    await screen.findByRole("status", { name: "Carregando os espaços" });
    await screen.findByText(/O ClickUp não respondeu/);
    falha = false;
    fireEvent.click(botao("Tentar de novo"));
    await screen.findByText("Esse token não vê nenhum espaço neste workspace.");
    expect(screen.queryByRole("button", { name: "Importar" })).toBeNull();
  });
});

describe("trocar o token depois de conferir", () => {
  it("mudar o token esconde o que foi listado com o anterior", async () => {
    montar([lista([]), workspaces, espacos]);
    await abrir();
    const campo = await conferirToken();
    await caixa(/Previdenciário/);
    fireEvent.change(campo, { target: { value: "pk_outro_exemplo" } });
    await waitFor(() =>
      expect(screen.queryByRole("checkbox", { name: /Previdenciário/ })).toBeNull(),
    );
  });
});

describe("rodar de novo a importação concluída", () => {
  async function abrirConcluida(extra?: Partial<Importacao>) {
    const corpos: unknown[] = [];
    const concluida = importacao({ estado: "concluida", ...extra });
    montar([
      lista([concluida]),
      http.get(`${BASE}/:id`, () => HttpResponse.json(concluida)),
      http.post(`${BASE}/:id/retomar`, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
    ]);
    await abrir();
    fireEvent.click(await screen.findByRole("button", { name: /Workspace de exemplo/ }));
    await screen.findByRole("button", { name: "Trazer o que mudou" });
    return corpos;
  }

  it("Trazer o que mudou vai sem completa, com a data da sincronização e os espaços", async () => {
    const corpos = await abrirConcluida({ sincronizadaAte: "2026-11-06T13:05:00Z" });
    expect(screen.getByText(/Sincronizada até/).textContent).toMatch(/06\/11\/2026.*10:05/);
    expect(screen.getAllByText(/1 espaço/)).toHaveLength(2);
    screen.getByText(/Reler tudo busca todas de novo e grava por cima/);
    fireEvent.click(botao("Trazer o que mudou"));
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{}]);
  });

  it("Reler tudo manda completa; sem marco, avisa que as duas releem tudo", async () => {
    const corpos = await abrirConcluida({ espacoIds: [], temToken: false });
    expect(screen.queryByText(/Sincronizada até/)).toBeNull();
    expect(screen.getAllByText(/todos os espaços/)).toHaveLength(2);
    screen.getByText(/as duas opções releem tudo/);
    expect(botao("Reler tudo").disabled).toBe(true);
    fireEvent.change(screen.getByLabelText("Token novo do ClickUp"), { target: { value: TOKEN } });
    fireEvent.click(botao("Reler tudo"));
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ token: TOKEN, completa: true }]);
    expect(noCache()).not.toContain(TOKEN);
  });
});
