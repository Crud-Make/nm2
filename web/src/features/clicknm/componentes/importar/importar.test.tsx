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
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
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
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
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
      { workspaceId: "w2", espacoIds: ["w2-a", "w2-b"], indexarNoCaco: false },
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
    // sem espaço para marcar não há o que enviar, nem a caixa do Caco
    expect(screen.queryByRole("checkbox", { name: /memória do Caco/ })).toBeNull();
    falha = false;
    await clicar("Tentar de novo");
    await screen.findByText("O token cadastrado não vê nenhum espaço neste workspace.");
    expect(screen.queryByRole("button", { name: VAZIO })).toBeNull();
  });
});

describe("acompanhar a importação do ClickUp", () => {
  // a prévia não grava nada e fica fora da conta (spec 102); vinculos e docs são da spec 100
  it.each([
    ["previa", "Contando o que entra…"],
    ["estrutura", "Fase 1 de 9: Espaços, pastas e listas"],
    ["metas", "Fase 7 de 9: Metas"],
    ["vinculos", "Fase 8 de 9: Ligar às pastas dos clientes"],
    ["docs", "Fase 9 de 9: Docs do ClickUp"],
    ["fim", "Terminando"],
  ] as const)("na fase %s a tela diz %s", async (fase, texto) => {
    const rodando = importacao({ progresso: { fase, tipos: {} } });
    montar([lista([rodando]), uma(rodando)]);
    await abrir();
    await screen.findByText(texto);
  });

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
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
    ]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    await screen.findByText(/precisa trocá-lo no topo desta tela; depois, retome/);
    await clicar("Retomar");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ completa: false, indexarNoCaco: false }]);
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
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
    ]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    await screen.findByRole("button", { name: "Trazer o que mudou" });
    return corpos;
  }

  it("Trazer o que mudou vai sem completa, com a data da sincronização e os espaços", async () => {
    const corpos = await abrirConcluida({ sincronizadaAte: "2026-11-06T13:05:00Z" });
    expect(screen.getByText(/Sincronizada até/).textContent).toMatch(/06\/11\/2026.*10:05/);
    expect(screen.getAllByText(/1 espaço/)).toHaveLength(2);
    screen.getByText(/só gravam depois que você confirmar/);
    screen.getByText(/O que a equipe editou no NM fica/);
    await clicar("Trazer o que mudou");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ completa: false, indexarNoCaco: false }]);
  });

  it("Reler tudo manda completa; sem marco, avisa que as duas releem tudo", async () => {
    const corpos = await abrirConcluida({ espacoIds: [] });
    expect(screen.queryByText(/Sincronizada até/)).toBeNull();
    expect(screen.getAllByText(/todos os espaços/)).toHaveLength(2);
    screen.getByText(/as duas opções releem tudo/);
    await clicar("Reler tudo");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ completa: true, indexarNoCaco: false }]);
  });
});

describe("cobertura da importação concluída (spec 102, cenário 19)", () => {
  async function abrirConcluida(extra: Partial<Importacao>) {
    const concluida = importacao({ estado: "concluida", relatorio: RELATORIO, ...extra });
    montar([lista([concluida]), uma(concluida)]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    await screen.findByRole("region", { name: "Relatório" });
  }
  const cobertura = [
    { tipo: "tarefa", trazidos: 1240, fora: 15 },
    { tipo: "meta_pasta", trazidos: 2, fora: 0 },
    { tipo: "meta_alvo", trazidos: 6, fora: 1 },
  ];

  it.each([
    [undefined, /^A última rodada não levou nada à memória do Caco\. Ele lê direto do NM as tarefas/],
    [true, /^A última rodada levou à memória do Caco o histórico e os anexos/],
  ])("com indexarNoCaco %s, conta por tipo e diz se foi ao Caco", async (indexarNoCaco, frase) => {
    await abrirConcluida({ cobertura, ...(indexarNoCaco && { indexarNoCaco }) });
    const tela = within(screen.getByRole("region", { name: "Cobertura" }));
    const linhas = tela.getAllByRole("row").map((l) => [...l.children].map((c) => c.textContent));
    expect(linhas).toEqual([
      ["Tipo", "Já vieram", "De fora"],
      ["Tarefas", "1.240", "15"],
      ["Pastas de metas", "2", "0"],
      ["Alvos de metas", "6", "1"],
    ]);
    tela.getByText(frase);
  });

  it.each([
    [1201, "Mais 1.200 não importados passaram do limite do relatório e não estão nesta conta."],
    [2, "Mais 1 não importado passou do limite do relatório e não está nesta conta."],
    [1, undefined],
    [undefined, undefined],
  ])("com %s falhas e uma listada, avisa quantas não estão na conta", async (total, aviso) => {
    await abrirConcluida({ cobertura, relatorio: { ...RELATORIO, falhasTotal: total } });
    const tela = within(screen.getByRole("region", { name: "Cobertura" }));
    expect(tela.queryByText(/limite do relatório/)?.textContent).toBe(aviso);
  });

  it("importação sem o campo não mostra a cobertura", async () => {
    await abrirConcluida({});
    expect(screen.queryByRole("region", { name: "Cobertura" })).toBeNull();
  });
});
