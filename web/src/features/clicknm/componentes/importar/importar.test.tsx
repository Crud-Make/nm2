import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";

import type { Importacao } from "../../api/importacoes";
import {
  BASE,
  ID,
  RELATORIO,
  abrir,
  botao,
  caixa,
  clicar,
  importacao,
  ligarServidor,
  lista,
  uma,
} from "../../teste/importacao";

const montar = ligarServidor();
const VAZIO = "Contar antes de importar";

const VINCULOS: NonNullable<NonNullable<Importacao["relatorio"]>["vinculos"]> = {
  porRegra: {
    documento: 31,
    nomeTarefa: 12,
    nomeLista: 7,
    tarefaPai: 44,
    pastaCriada: 3,
  },
  anexosNaPasta: 210,
  anexosRetidos: 0,
  docsNaPasta: 9,
  docsSemCliente: 5,
  docsRetidos: 0,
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

describe("começar pela contagem", () => {
  it("marca um espaço e cria a importação só dele, com chave e sem token", async () => {
    const pedidos: { corpo: unknown; chave: string | null }[] = [];
    montar([
      lista([]),
      http.post(BASE, async ({ request }) => {
        pedidos.push({
          corpo: await request.json(),
          chave: request.headers.get("Idempotency-Key"),
        });
        return HttpResponse.json(importacao({ estado: "na_fila" }), {
          status: 202,
        });
      }),
      uma(importacao({ estado: "na_fila" })),
    ]);
    await abrir();
    expect((await caixa(/Previdenciário/)).checked).toBe(false);
    expect((await caixa(/Diretoria de exemplo.*privado/)).checked).toBe(false);
    expect(screen.getByRole<HTMLInputElement>("radio", { name: /Workspace/ }).checked).toBe(true);
    expect(botao(VAZIO).disabled).toBe(true);
    screen.getByText(/Convidados do ClickUp ficam de fora/);
    screen.getByText(/privada no ClickUp não entra: aparece na contagem como bloqueada/);
    screen.getByText("Nada muda no ClickUp.");
    fireEvent.click(await caixa(/Diretoria/));
    await clicar("Contar antes de importar (1 espaço)");
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([
      {
        corpo: { workspaceId: "w1", espacoIds: ["e2"], indexarNoCaco: false },
        chave: expect.any(String),
      },
    ]);
  });

  it("com 409 avisa que já há uma rodando e leva até ela", async () => {
    let itens: Importacao[] = [];
    montar([
      http.get(BASE, () => HttpResponse.json({ itens })),
      http.post(BASE, () => HttpResponse.json({ status: 409, title: "ativa" }, { status: 409 })),
      uma(importacao()),
    ]);
    await abrir();
    fireEvent.click(await caixa(/Previdenciário/));
    await clicar("Contar antes de importar (1 espaço)");
    await screen.findByText("Já há uma importação rodando.");
    itens = [importacao()];
    await clicar("Acompanhar a importação");
    await screen.findByText("Fase 3 de 9: Tarefas");
    expect(screen.getByText("40/120").className).toContain("tabular-nums");
  });

  it("token cadastrado recusado ao ler os workspaces manda trocar o token", async () => {
    montar([
      lista([]),
      http.post(`${BASE}/workspaces`, () =>
        HttpResponse.json({ status: 422, title: "recusado" }, { status: 422 }),
      ),
    ]);
    await abrir();
    await screen.findByText(/O administrador precisa trocar o token/);
  });
});

describe("escolher os espaços do ClickUp", () => {
  it("Todos e Nenhum marcam a lista, e trocar de workspace limpa a escolha", async () => {
    const pedidos: unknown[] = [];
    montar([
      lista([]),
      http.post(`${BASE}/workspaces`, () =>
        HttpResponse.json({
          itens: [
            { id: "w1", nome: "Workspace de exemplo", membros: 5 },
            { id: "w2", nome: "Outro de exemplo", membros: 2 },
          ],
        }),
      ),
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
        return HttpResponse.json(importacao({ estado: "na_fila" }), {
          status: 202,
        });
      }),
      uma(importacao({ estado: "na_fila" })),
    ]);
    await abrir();
    await caixa(/Espaço a de w1/);
    await clicar("Todos");
    botao("Contar antes de importar (2 espaços)");
    await clicar("Nenhum");
    expect(botao(VAZIO).disabled).toBe(true);
    await clicar("Todos");
    fireEvent.click(screen.getByRole("radio", { name: /Outro de exemplo/ }));
    expect((await caixa(/Espaço a de w2/)).checked).toBe(false);
    expect(screen.queryByText("Espaço a de w1")).toBeNull();
    await clicar("Todos");
    await clicar("Contar antes de importar (2 espaços)");
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([
      { workspaceId: "w1" },
      { workspaceId: "w2" },
      { workspaceId: "w2", espacoIds: ["w2-a", "w2-b"] },
    ]);
  });

  it("erro ao carregar os espaços deixa tentar de novo, e a lista vazia é dita", async () => {
    let falha = true;
    montar([
      lista([]),
      http.post(`${BASE}/espacos`, async () => {
        await delay(150);
        return falha
          ? HttpResponse.json({ status: 502, title: "fora" }, { status: 502 })
          : HttpResponse.json({ itens: [] });
      }),
    ]);
    await abrir();
    await screen.findByRole("status", { name: "Carregando os espaços" });
    await screen.findByText(/O ClickUp não respondeu/);
    falha = false;
    await clicar("Tentar de novo");
    await screen.findByText("O token cadastrado não vê nenhum espaço neste workspace.");
    expect(screen.queryByRole("button", { name: VAZIO })).toBeNull();
  });
});

describe("acompanhar a importação do ClickUp", () => {
  it("relê a cada 3 s enquanto roda e para quando conclui, com o relatório", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let leituras = 0;
    const atual = () =>
      leituras < 3 ? importacao() : importacao({ estado: "concluida", relatorio: RELATORIO });
    montar([
      http.get(BASE, () => HttpResponse.json({ itens: [atual()] })),
      http.get(`${BASE}/${ID}`, () => {
        leituras += 1;
        return HttpResponse.json(atual());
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
    // a lista releu e não há mais ativa: o relatório continua na tela
    expect(relatorio.isConnected).toBe(true);
    expect(within(relatorio).getByText("118").className).toContain("tabular-nums");
    within(relatorio).getByText("e mais 3");
    within(relatorio).getByText(/convide para a equipe e use Reler tudo/);
    within(relatorio).getByText("exemplo@exemplo.test");
    within(relatorio).getByText("Botão de exemplo");
    within(relatorio).getByText("Automação de exemplo");
  });

  it("falhou por token: manda trocar no topo e retoma com o cadastrado", async () => {
    const corpos: unknown[] = [];
    const falhou = importacao({ estado: "falhou", motivo: "token_invalido" });
    montar([
      lista([falhou]),
      uma(falhou),
      http.post(`${BASE}/:id/retomar`, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), {
          status: 202,
        });
      }),
    ]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    await screen.findByText(/precisa trocá-lo no topo desta tela; depois, retome/);
    await clicar("Retomar");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ indexarNoCaco: false }]);
  });
});

describe("rodar de novo a importação concluída", () => {
  async function abrirConcluida(extra?: Partial<Importacao>) {
    const corpos: unknown[] = [];
    const concluida = importacao({ estado: "concluida", ...extra });
    montar([
      lista([concluida]),
      uma(concluida),
      http.post(`${BASE}/:id/retomar`, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), {
          status: 202,
        });
      }),
    ]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    await screen.findByRole("button", { name: "Trazer o que mudou" });
    return corpos;
  }

  it("Trazer o que mudou vai sem completa, com a data da sincronização e os espaços", async () => {
    const corpos = await abrirConcluida({
      sincronizadaAte: "2026-11-06T13:05:00Z",
    });
    expect(screen.getByText(/Sincronizada até/).textContent).toMatch(/06\/11\/2026.*10:05/);
    expect(screen.getAllByText(/1 espaço/)).toHaveLength(2);
    screen.getByText(/só gravam depois que você confirmar/);
    screen.getByText(/O que a equipe editou no NM fica/);
    await clicar("Trazer o que mudou");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{}]);
  });

  it("Reler tudo manda completa; sem marco, avisa que as duas releem tudo", async () => {
    const corpos = await abrirConcluida({ espacoIds: [] });
    expect(screen.queryByText(/Sincronizada até/)).toBeNull();
    expect(screen.getAllByText(/todos os espaços/)).toHaveLength(2);
    screen.getByText(/as duas opções releem tudo/);
    await clicar("Reler tudo");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ completa: true }]);
  });
});

describe("importação ligada às pastas dos clientes (spec 100)", () => {
  it("marcar a memória do Caco manda indexarNoCaco true", async () => {
    const corpos: unknown[] = [];
    montar([
      lista([]),
      http.post(BASE, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), {
          status: 202,
        });
      }),
      http.get(`${BASE}/:id`, () => HttpResponse.json(importacao({ estado: "na_fila" }))),
    ]);
    await abrir();
    const caco = await caixa(/Levar também para a memória do Caco/);
    expect(caco.checked).toBe(false);
    screen.getByText(/Só marque com autorização do fundador/);
    fireEvent.click(caco);
    fireEvent.click(await caixa(/Diretoria/));
    await clicar("Contar antes de importar (1 espaço)");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ workspaceId: "w1", espacoIds: ["e2"], indexarNoCaco: true }]);
  });

  it("o relatório mostra os vínculos, as tarefas sem cliente e o link do ClickUp", async () => {
    const corpos: unknown[] = [];
    const concluida = importacao({
      estado: "concluida",
      relatorio: {
        ...RELATORIO,
        falhas: [FALHA_GRANDE],
        falhasTotal: 1,
        vinculos: VINCULOS,
      },
    });
    montar([
      lista([concluida]),
      http.get(`${BASE}/:id`, () => HttpResponse.json(concluida)),
      http.post(`${BASE}/:id/retomar`, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), {
          status: 202,
        });
      }),
    ]);
    await abrir();
    fireEvent.click(await screen.findByRole("button", { name: /Workspace de exemplo/ }));
    const relatorio = await screen.findByRole("region", { name: "Relatório" });
    const regra = within(relatorio).getByRole("rowheader", {
      name: "Ligadas pela tarefa pai",
    });
    expect(regra.parentElement?.textContent).toContain("44");
    within(relatorio).getByRole("rowheader", { name: "Docs sem cliente" });
    within(relatorio).getByText("Tarefa de exemplo");
    within(relatorio).getByText("2 clientes com o mesmo nome");
    within(relatorio).getByText("(1200)");
    within(relatorio).getByText("e mais 1199");
    const link = within(relatorio).getByRole("link", {
      name: "Abrir no ClickUp",
    });
    expect(link.getAttribute("href")).toBe("https://app.clickup.com/t/86abc1");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toContain("noopener");
    within(relatorio).getByText("150,0 MB");
    fireEvent.click(screen.getByRole("button", { name: "Importar de novo" }));
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ indexarNoCaco: false }]);
  });
});
