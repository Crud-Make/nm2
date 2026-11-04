import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, delay } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PainelJuridico } from "../api/juridico";
import type { Lembrete } from "../api/lembretes";
import { MeuPainel } from "./meu-painel";

const servidor = setupServer();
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

const ID = (n: number) => `0199a1f0-0000-7000-8000-00000000000${n}`;

const dias = Array.from({ length: 14 }, (_, i) => ({
  data: `2026-11-${String(3 + i).padStart(2, "0")}`,
  fatais: i === 0 ? 1 : 0,
  comuns: i === 2 ? 2 : 0,
}));

const tarefa = (
  n: number,
  titulo: string,
  status: "pendente" | "concluida",
  prazoFatal = false,
) => ({
  tarefaId: ID(n),
  titulo,
  status,
  prazoFatal,
});

const atendente: PainelJuridico = {
  saudacao: "Bom dia, Ana",
  proximaAudiencia: {
    id: ID(1),
    inicio: "2026-11-05T13:00:00Z",
    diasQueFaltam: 2,
    titulo: "Perícia",
  },
  audienciasHoje: [{ id: ID(2), inicio: "2026-11-03T17:30:00Z", titulo: "Conciliação" }],
  prazosFatais: [],
  avisosAbertos: 1,
  contadores: { finalizadas: 5, pendentes: 2, prazoFatal: 1 },
  prazosDuasSemanas: dias,
  minhasPendentes: [tarefa(3, "Contestação", "pendente", true)],
  tarefas: [tarefa(3, "Contestação", "pendente", true), tarefa(7, "Recurso", "concluida")],
  avisos: [{ id: ID(8), titulo: "Recesso forense", gravidade: "critico" }],
  produtividade: {
    porPessoa: [],
    audienciasRealizadas: 3,
    concluidasPorDia: [{ data: "2026-11-02", total: 4 }],
    peticoesPorPessoa: [{ nome: "Ana", total: 2 }],
  },
};

const admin: PainelJuridico = {
  ...atendente,
  escritorio: {
    processosParados: 7,
    audienciasHoje: 1,
    topColaborador: { nome: "Bruno", concluidas: 9, total: 10 },
  },
  produtividade: {
    ...atendente.produtividade,
    ranking: [{ nome: "Bruno", concluidas: 9, total: 10 }],
  },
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

describe("Painel Jurídico", () => {
  it("atendente vê audiência, números, prazos, tarefas e avisos, sem o painel do escritório", async () => {
    responder(atendente);
    montar(false);
    expect(await screen.findByText("Bom dia, Ana")).toBeTruthy();
    expect(screen.getByText("em 2 dias")).toBeTruthy();
    expect(screen.getByText("Conciliação")).toBeTruthy();
    expect(screen.getByText("Tarefas finalizadas")).toBeTruthy();
    expect(screen.getByText("3 tarefas com prazo · 1 fatal")).toBeTruthy();
    expect(screen.getByText("Contestação")).toBeTruthy();
    expect(screen.getByText("Recesso forense")).toBeTruthy();
    expect(screen.queryByText("Visão do administrador")).toBeNull();
    expect(screen.queryByText("Painel do Escritório")).toBeNull();
    expect(screen.queryByRole("button", { name: "Novo lembrete" })).toBeNull();
    expect(await screen.findByText("Nenhum lembrete para você.")).toBeTruthy();
  });

  it("cartão de número abre a Lista já filtrada", async () => {
    responder(atendente);
    montar(false);
    fireEvent.click(await screen.findByRole("button", { name: /Tarefas finalizadas/ }));
    expect(screen.getByRole("tab", { name: "Lista" }).getAttribute("aria-selected")).toBe("true");
    expect(screen.getByText("Recurso")).toBeTruthy();
    expect(screen.queryByText("Contestação")).toBeNull();
  });

  it("admin vê o selo, o painel do escritório e o ranking", async () => {
    responder(admin);
    montar(true);
    expect(screen.getByText("Visão do administrador")).toBeTruthy();
    expect(await screen.findByText("Painel do Escritório")).toBeTruthy();
    expect(screen.getByText("Bruno (9/10)")).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Produtividade" }));
    expect(screen.getByText("Petições produzidas")).toBeTruthy();
    expect(screen.getByText("Ranking da equipe")).toBeTruthy();
    expect(screen.getByText("9 concluídas")).toBeTruthy();
  });

  it("vazio diz que não há audiência nem prazo", async () => {
    responder({
      ...atendente,
      proximaAudiencia: undefined,
      audienciasHoje: [],
      prazosDuasSemanas: dias.map((d) => ({ ...d, fatais: 0, comuns: 0 })),
      minhasPendentes: [],
      avisos: [],
    });
    montar(false);
    expect(await screen.findByText("Nenhuma audiência marcada.")).toBeTruthy();
    expect(screen.getByText("Duas semanas sem prazo marcado. Nada vence por aqui.")).toBeTruthy();
    expect(screen.getByText("Nenhuma tarefa pendente.")).toBeTruthy();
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
    expect(await screen.findByText("Bom dia, Ana")).toBeTruthy();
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
    fireEvent.click(screen.getByRole("button", { name: "Concluir" }));
    await waitFor(() => expect(pedidos).toEqual([{ status: "concluido" }]));
  });

  it("admin cria lembrete com Idempotency-Key", async () => {
    responder(admin);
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
    responder(admin);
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
