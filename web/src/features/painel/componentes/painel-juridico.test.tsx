import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, delay } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PainelJuridico } from "../api/juridico";
import type { Lembrete } from "../api/lembretes";
import type { RankingDaSemana } from "../api/ranking";
import { MeuPainel } from "./meu-painel";

// o informe (spec 088) e o ranking (spec 095) respondem em todos os testes; cada teste cuida do painel
const servidor = setupServer(
  http.get("*/v1/informes", () => HttpResponse.json([])),
  http.get("*/v1/painel/ranking-semana", () => HttpResponse.json(ranking)),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <MeuPainel ambiente="juridico" admin={admin} />
    </QueryClientProvider>,
  );
}

const ID = (n: number) => `0199a1f0-0000-7000-8000-0000000000${String(n).padStart(2, "0")}`;
const HORA = 3_600_000;
const daqui = (horas: number) => new Date(Date.now() + horas * HORA).toISOString();

const dias = Array.from({ length: 14 }, (_, i) => ({
  data: `2026-11-${String(3 + i).padStart(2, "0")}`,
  fatais: 0,
  comuns: 0,
}));

type Tarefa = PainelJuridico["tarefas"][number];
const tarefa = (n: number, titulo: string, extra: Partial<Tarefa> = {}): Tarefa => ({
  tarefaId: ID(n),
  titulo,
  status: "pendente",
  prazoFatal: false,
  ...extra,
});
const bruno = { id: ID(20), nome: "Bruno" };
const carla = { id: ID(21), nome: "Carla" };

const tarefas: Tarefa[] = [
  tarefa(3, "Contestação", { prazoFatal: true, prazo: daqui(-2), responsavel: bruno }),
  tarefa(4, "Réplica", { prazoFatal: true, prazo: daqui(5), responsavel: bruno }),
  tarefa(5, "Petição inicial", { prazo: daqui(24 * 10), responsavel: carla }),
  tarefa(7, "Recurso", { status: "concluida", responsavel: carla }),
];

const atendente: PainelJuridico = {
  saudacao: "Bom dia, Ana",
  frases: ["1 prazo fatal para hoje"],
  proximaAudiencia: {
    id: ID(1),
    inicio: "2026-11-05T13:00:00Z",
    diasQueFaltam: 2,
    titulo: "Perícia",
  },
  audienciasHoje: [{ id: ID(2), inicio: "2026-11-03T17:30:00Z", titulo: "Conciliação" }],
  avisosAbertos: 0,
  contadores: { finalizadas: 1, pendentes: 3, prazoFatal: 2 },
  prazosDuasSemanas: dias,
  minhasPendentes: [],
  tarefas,
  avisos: [],
  produtividade: {
    porPessoa: [],
    audienciasRealizadas: 0,
    concluidasPorDia: [],
    peticoesPorPessoa: [],
  },
};

const pessoa = (n: number, nome: string, t: number, p: number) => ({
  usuarioId: ID(30 + n),
  nome,
  tarefasConcluidas: t,
  pecasFinalizadas: p,
  total: t + p,
});
const ranking: RankingDaSemana = {
  inicio: "2026-12-21",
  fim: "2026-12-27",
  pessoas: [
    pessoa(1, "Bruno", 6, 3),
    pessoa(2, "Carla", 4, 2),
    pessoa(3, "Davi", 3, 0),
    pessoa(4, "Eva", 1, 0),
  ],
};

const lembrete: Lembrete = {
  id: ID(6),
  paraUsuarioId: ID(5),
  mensagem: "Ligar para a Dona Maria",
  status: "pendente",
  criadoPor: "Carla",
  criadoEm: "2026-11-03T10:00:00Z",
};

function responder(corpo: PainelJuridico, lembretes: Lembrete[] = []) {
  servidor.use(
    http.get("*/v1/painel/juridico", () => HttpResponse.json(corpo)),
    http.get("*/v1/lembretes", () => HttpResponse.json(lembretes)),
  );
}

const pendencias = () => within(screen.getByRole("region", { name: "Pendências e prazos" }));

describe("Painel Jurídico", () => {
  it("atendente vê prazos fatais, audiências e as próprias tarefas, cada uma com link", async () => {
    responder(atendente);
    montar(false);
    expect(await screen.findByRole("heading", { name: "Bom dia, Ana" })).toBeTruthy();
    const p = pendencias();
    expect(p.getByText("2 prazos fatais · 1 audiência hoje · 3 tarefas pendentes")).toBeTruthy();
    expect(p.getByText("Vencido")).toBeTruthy();
    expect(p.getByRole("link", { name: /Contestação/ }).getAttribute("href")).toBe(
      `/tarefas?aberto=${ID(3)}`,
    );
    expect(p.getByRole("link", { name: /Réplica/ }).textContent).toMatch(/vence/i);
    expect(p.getByRole("link", { name: /Conciliação/ }).getAttribute("href")).toBe(
      `/audiencias/${ID(2)}`,
    );
    expect(p.getByRole("link", { name: /Perícia/ }).textContent).toContain("Próxima, em 2 dias");
    expect(p.getByText("Minhas tarefas pendentes")).toBeTruthy();
    expect(p.getByRole("link", { name: /Petição inicial/ })).toBeTruthy();
    expect(p.queryByText("Recurso")).toBeNull();
    expect(screen.queryByText("Visão do administrador")).toBeNull();
    expect(screen.queryByRole("button", { name: "Novo lembrete" })).toBeNull();
    expect(await screen.findByText("Nenhum lembrete para você.")).toBeTruthy();
  });

  it("sem gráfico nem segunda saudação: só o cabeçalho cumprimenta", async () => {
    responder(atendente);
    montar(true);
    await screen.findByRole("heading", { name: "Bom dia, Ana" });
    expect(screen.getAllByText(/Bom dia|Boa tarde|Boa noite/)).toHaveLength(1);
    expect(screen.queryByRole("button", { name: "Refazer" })).toBeNull();
    expect(screen.queryByRole("tab")).toBeNull();
    expect(screen.queryByLabelText("Resumo Inteligente do Dia")).toBeNull();
    expect(document.querySelector("svg polyline, svg rect")).toBeNull();
  });

  it("Ver todas as tarefas abre a lista com filtro", async () => {
    responder(atendente);
    montar(false);
    fireEvent.click(await screen.findByRole("button", { name: /Ver todas as tarefas \(4\)/ }));
    const lista = within(screen.getByRole("region", { name: "Todas as tarefas" }));
    expect(lista.getByRole("button", { name: "Pendentes" }).getAttribute("aria-pressed")).toBe(
      "true",
    );
    expect(lista.queryByText("Recurso")).toBeNull();
    fireEvent.click(lista.getByRole("button", { name: "Concluídas" }));
    expect(lista.getByText("Recurso")).toBeTruthy();
    expect(lista.queryByText("Contestação")).toBeNull();
    fireEvent.click(lista.getByRole("button", { name: "Fechar lista" }));
    expect(screen.queryByRole("region", { name: "Todas as tarefas" })).toBeNull();
  });

  it("admin vê o selo e as pendências agrupadas por pessoa, com contagem", async () => {
    responder(atendente);
    montar(true);
    expect(screen.getByText("Visão do administrador")).toBeTruthy();
    const grupos = await screen.findAllByRole("listitem", { name: /^Pendências de / });
    expect(grupos.map((g) => g.getAttribute("aria-label"))).toEqual([
      "Pendências de Bruno",
      "Pendências de Carla",
    ]);
    const deBruno = within(grupos[0] as HTMLElement);
    expect(deBruno.getByText("2")).toBeTruthy();
    expect(deBruno.getByText("2 fatais")).toBeTruthy();
    expect(within(grupos[1] as HTMLElement).getByText("1")).toBeTruthy();
    expect(pendencias().queryByText("Minhas tarefas pendentes")).toBeNull();
  });
});

describe("Painel Jurídico: estados", () => {
  it("vazio diz que não há prazo fatal, audiência nem tarefa", async () => {
    responder({
      ...atendente,
      proximaAudiencia: undefined,
      audienciasHoje: [],
      tarefas: [tarefas[3] as Tarefa],
      contadores: { finalizadas: 1, pendentes: 0, prazoFatal: 0 },
    });
    montar(false);
    await screen.findByRole("region", { name: "Pendências e prazos" });
    const p = pendencias();
    expect(p.getByText("Nenhum prazo fatal vencido ou nas próximas 48 h.")).toBeTruthy();
    expect(p.getByText("Nenhuma audiência marcada.")).toBeTruthy();
    expect(p.getByText("Nenhuma tarefa pendente.")).toBeTruthy();
  });

  it("carregando mostra o esqueleto", () => {
    servidor.use(
      http.get("*/v1/painel/juridico", async () => {
        await delay("infinite");
        return HttpResponse.json(atendente);
      }),
    );
    montar(false);
    expect(screen.getByRole("status", { name: "Carregando o painel" })).toBeTruthy();
  });

  it("erro mostra o aviso e tenta de novo", async () => {
    servidor.use(http.get("*/v1/painel/juridico", () => new HttpResponse(null, { status: 503 })));
    montar(false);
    expect(await screen.findByRole("alert")).toBeTruthy();
    responder(atendente);
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByRole("heading", { name: "Bom dia, Ana" })).toBeTruthy();
  });
});

describe("Lembretes", () => {
  it("marca concluído pelo PATCH", async () => {
    responder(atendente, [lembrete]);
    const pedidos: unknown[] = [];
    servidor.use(
      http.patch("*/v1/lembretes/:id/status", async ({ request }) => {
        pedidos.push(await request.json());
        return HttpResponse.json({ ...lembrete, status: "concluido" });
      }),
    );
    montar(false);
    expect(await screen.findByText("de Carla")).toBeTruthy();
    fireEvent.click(screen.getByRole("checkbox", { name: "Marcar como feito" }));
    await waitFor(() => expect(pedidos).toEqual([{ status: "concluido" }]));
  });

  it("admin cria lembrete com Idempotency-Key", async () => {
    responder(atendente);
    const chaves: (string | null)[] = [];
    const corpos: unknown[] = [];
    servidor.use(
      http.get("*/v1/usuarios", () =>
        HttpResponse.json({ itens: [{ id: ID(5), nome: "Bruno", papel: "atendente" }] }),
      ),
      http.post("*/v1/lembretes", async ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        corpos.push(await request.json());
        return HttpResponse.json(lembrete, { status: 201 });
      }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Novo lembrete" }));
    const dialogo = screen.getByRole("dialog");
    const criar = within(dialogo).getByRole("button", { name: "Criar lembrete" });
    expect(criar.hasAttribute("disabled")).toBe(true);
    await within(dialogo).findByRole("option", { name: "Bruno" });
    fireEvent.change(within(dialogo).getByLabelText("Para"), { target: { value: ID(5) } });
    fireEvent.change(within(dialogo).getByLabelText("Mensagem"), { target: { value: " Ligar " } });
    fireEvent.click(criar);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(corpos).toEqual([{ paraUsuarioId: ID(5), mensagem: "Ligar" }]);
    expect(chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("403 ao criar diz que só o admin cria", async () => {
    responder(atendente);
    servidor.use(
      http.get("*/v1/usuarios", () =>
        HttpResponse.json({ itens: [{ id: ID(5), nome: "Bruno", papel: "atendente" }] }),
      ),
      http.post("*/v1/lembretes", () => new HttpResponse(null, { status: 403 })),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Novo lembrete" }));
    await screen.findByRole("option", { name: "Bruno" });
    fireEvent.change(screen.getByLabelText("Para"), { target: { value: ID(5) } });
    fireEvent.change(screen.getByLabelText("Mensagem"), { target: { value: "Oi" } });
    fireEvent.click(screen.getByRole("button", { name: "Criar lembrete" }));
    expect(await screen.findByText("Só o admin cria lembretes.")).toBeTruthy();
  });
});
