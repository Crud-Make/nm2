import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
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
    estado: "rodando",
    temToken: true,
    progresso: { fase: "tarefas", tipos: { tarefa: { feitos: 40, total: 120 } } },
    criadaEm: "2026-11-06T13:05:00Z",
    ...extra,
  };
}

type RELATORIO_T = NonNullable<Importacao["relatorio"]>;
const RELATORIO: RELATORIO_T = {
  contagens: { tarefa: { importados: 118, atualizados: 2 } },
  falhas: [{ tipo: "anexo", idExterno: "x1", nome: "contrato.pdf", motivo: "acima de 25 MB" }],
  falhasTotal: 4,
  pessoasSemPar: [{ nome: "Pessoa de exemplo", email: "exemplo@exemplo.test" }],
  camposSemPar: [{ nome: "Botão de exemplo", tipo: "button" }],
  automacoes: ["Automação de exemplo"],
};

const VINCULOS: NonNullable<RELATORIO_T["vinculos"]> = {
  porRegra: { documento: 31, nomeTarefa: 12, nomeLista: 7, tarefaPai: 44, pastaCriada: 3 },
  anexosNaPasta: 210,
  docsNaPasta: 9,
  docsSemCliente: 5,
  semCliente: [
    {
      idExterno: "t9",
      nome: "Tarefa de exemplo",
      motivo: "2 clientes com o mesmo nome",
      candidatos: 2,
    },
  ],
  semClienteTotal: 1200,
};
const FALHA_GRANDE = {
  tipo: "anexo",
  idExterno: "a9",
  nome: "video.mp4",
  motivo: "anexo acima de 100 MB",
  tarefaIdExterno: "86abc1",
  tamanho: 157_286_400,
};

const arvore = http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] }));
const lista = (itens: Importacao[]) => http.get(BASE, () => HttpResponse.json({ itens }));

// a tela mora na rota /clicknm/importar; aqui a rota já está aberta, salvo quando o teste diz o contrário
function montar(
  handlers: RequestHandler[],
  opcoes?: { aberta?: boolean; podeConfigurar?: boolean },
) {
  servidor.use(...handlers, ...semTempo, arvore);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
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

  it("confere o token, escolhe o workspace, importa com chave e limpa o campo", async () => {
    const pedidos: { corpo: unknown; chave: string | null }[] = [];
    montar([
      lista([]),
      workspaces,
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
    fireEvent.click(screen.getByRole("button", { name: "Importar" }));
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([
      {
        corpo: { token: TOKEN, workspaceId: "w1", indexarNoCaco: false },
        chave: expect.any(String),
      },
    ]);
    expect(campo.isConnected).toBe(false);
  });

  it("com 409 avisa que já há uma rodando e leva até ela", async () => {
    let itens: Importacao[] = [];
    montar([
      http.get(BASE, () => HttpResponse.json({ itens })),
      workspaces,
      http.post(BASE, () => HttpResponse.json({ status: 409, title: "ativa" }, { status: 409 })),
      http.get(`${BASE}/:id`, () => HttpResponse.json(importacao())),
    ]);
    await abrir();
    await conferirToken();
    fireEvent.click(await screen.findByRole("button", { name: "Importar" }));
    await screen.findByText("Já há uma importação rodando.");
    itens = [importacao()];
    fireEvent.click(screen.getByRole("button", { name: "Acompanhar a importação" }));
    await screen.findByText("Fase 3 de 9: Tarefas");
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
    await screen.findByText("Fase 3 de 9: Tarefas");
    await act(() => vi.advanceTimersByTimeAsync(3_000));
    await waitFor(() => expect(leituras).toBe(2));
    await act(() => vi.advanceTimersByTimeAsync(3_000));
    const relatorio = await screen.findByRole("region", { name: "Relatório" });
    await act(() => vi.advanceTimersByTimeAsync(9_000));
    expect(leituras).toBe(3);
    expect(within(relatorio).getByText("118").className).toContain("tabular-nums");
    within(relatorio).getByText("e mais 3");
    within(relatorio).getByText(/convide para a equipe e rode de novo/);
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
    expect(corpos).toEqual([{ token: TOKEN, indexarNoCaco: false }]);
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

describe("importação ligada às pastas dos clientes (spec 096)", () => {
  it("marcar a memória do Caco manda indexarNoCaco true", async () => {
    const corpos: unknown[] = [];
    montar([
      lista([]),
      workspaces,
      http.post(BASE, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
      http.get(`${BASE}/:id`, () => HttpResponse.json(importacao({ estado: "na_fila" }))),
    ]);
    await abrir();
    await conferirToken();
    const caixa = await screen.findByRole<HTMLInputElement>("checkbox", {
      name: "Levar também para a memória do Caco",
    });
    expect(caixa.checked).toBe(false);
    screen.getByText(/Só marque com autorização do fundador/);
    fireEvent.click(caixa);
    fireEvent.click(screen.getByRole("button", { name: "Importar" }));
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ token: TOKEN, workspaceId: "w1", indexarNoCaco: true }]);
  });

  it("o relatório mostra os vínculos, as tarefas sem cliente e o link do ClickUp", async () => {
    const corpos: unknown[] = [];
    const concluida = importacao({
      estado: "concluida",
      relatorio: { ...RELATORIO, falhas: [FALHA_GRANDE], falhasTotal: 1, vinculos: VINCULOS },
    });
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
    const relatorio = await screen.findByRole("region", { name: "Relatório" });
    const regra = within(relatorio).getByRole("rowheader", { name: "Ligadas pela tarefa pai" });
    expect(regra.parentElement?.textContent).toContain("44");
    within(relatorio).getByRole("rowheader", { name: "Docs sem cliente" });
    within(relatorio).getByText("Tarefa de exemplo");
    within(relatorio).getByText("2 clientes com o mesmo nome");
    within(relatorio).getByText("(1200)");
    within(relatorio).getByText("e mais 1199");
    const link = within(relatorio).getByRole("link", { name: "Abrir no ClickUp" });
    expect(link.getAttribute("href")).toBe("https://app.clickup.com/t/86abc1");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toContain("noopener");
    within(relatorio).getByText("150,0 MB");
    fireEvent.click(screen.getByRole("button", { name: "Importar de novo" }));
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ indexarNoCaco: false }]);
  });
});
