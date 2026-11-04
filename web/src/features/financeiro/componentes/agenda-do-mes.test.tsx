import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { DiaDaAgenda } from "../api/painel";
import type { Recebivel } from "../api/recebiveis";
import { AgendaDoMes } from "./agenda-do-mes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const agenda: DiaDaAgenda[] = [
  {
    data: "2026-11-02",
    abertoCentavos: 33334,
    abertas: 1,
    pagas: 0,
    atrasado: true,
    quitado: false,
  },
];

const parcela: Recebivel = {
  id: "00000000-0000-0000-0000-000000000001",
  honorarioId: "00000000-0000-0000-0000-000000000002",
  descricao: "Ação trabalhista",
  contato: {
    id: "00000000-0000-0000-0000-000000000003",
    nome: "Maria Souza",
    telefone: "5511999990000",
  },
  numero: 2,
  valorCentavos: 33334,
  vencimento: "2026-11-02",
  situacao: "aberta",
  vencida: true,
};

function montar(dias: DiaDaAgenda[] = agenda) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <AgendaDoMes agenda={dias} />
    </QueryClientProvider>,
  );
}

function clicarNoDia() {
  fireEvent.click(screen.getByRole("button", { name: /02\/11\/2026/ }));
}

describe("AgendaDoMes", () => {
  it("clicar no dia lista os clientes com a cobrança em aberto daquele dia", async () => {
    const pedidos: string[] = [];
    servidor.use(
      http.get("*/v1/parcelas", ({ request }) => {
        pedidos.push(new URL(request.url).search);
        return HttpResponse.json({ itens: [parcela], total: 1 });
      }),
    );
    montar();
    clicarNoDia();
    expect(await screen.findByText("Maria Souza")).toBeTruthy();
    expect(pedidos[0]).toContain("venceDe=2026-11-02");
    expect(pedidos[0]).toContain("venceAte=2026-11-02");
    expect(pedidos[0]).toContain("situacao=aberta");
  });

  it("enquanto carrega mostra o esqueleto das linhas", async () => {
    servidor.use(
      http.get("*/v1/parcelas", async () => {
        await delay("infinite");
        return HttpResponse.json({ itens: [], total: 0 });
      }),
    );
    montar();
    clicarNoDia();
    const carregando = await screen.findByRole("status");
    expect(carregando.querySelectorAll("li")).toHaveLength(3);
    expect(carregando.querySelectorAll(".animate-pulse").length).toBeGreaterThan(0);
  });

  it("dia sem cobrança em aberto diz que está vazio", async () => {
    servidor.use(http.get("*/v1/parcelas", () => HttpResponse.json({ itens: [], total: 0 })));
    montar();
    clicarNoDia();
    expect(await screen.findByText("Nenhuma cobrança em aberto neste dia.")).toBeTruthy();
  });

  it("erro da API mostra o aviso com tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/parcelas", () =>
        HttpResponse.json({ title: "falhou", status: 500 }, { status: 500 }),
      ),
    );
    montar();
    clicarNoDia();
    expect((await screen.findByRole("alert")).textContent).toContain("Não deu para carregar");
  });

  it("tentar de novo refaz a consulta e mostra os clientes", async () => {
    let chamadas = 0;
    servidor.use(
      http.get("*/v1/parcelas", () => {
        chamadas += 1;
        if (chamadas === 1) {
          return HttpResponse.json({ title: "falhou", status: 500 }, { status: 500 });
        }
        return HttpResponse.json({ itens: [parcela], total: 1 });
      }),
    );
    montar();
    clicarNoDia();
    await screen.findByRole("alert");
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Maria Souza")).toBeTruthy();
    expect(chamadas).toBe(2);
  });
});

describe("AgendaDoMes: cores (critério 14)", () => {
  const base = { abertas: 1, pagas: 0, atrasado: false, quitado: false };
  const dias: DiaDaAgenda[] = [
    { ...base, data: "2026-11-02", abertoCentavos: 100000, atrasado: true },
    { ...base, data: "2026-11-03", abertoCentavos: 50000 },
    { ...base, data: "2026-11-04", abertoCentavos: 0, abertas: 0, pagas: 2, quitado: true },
  ];

  function botao(data: RegExp): HTMLElement {
    return screen.getByRole("button", { name: data });
  }

  function opacidade(el: HTMLElement): number {
    const fundo = el.querySelector<HTMLElement>(".bg-canal-acento");
    if (fundo === null) throw new Error("sem fundo azul");
    return Number(fundo.style.opacity);
  }

  it("dia atrasado tem borda vermelha e situação em vermelho", () => {
    montar(dias);
    const dia = botao(/02\/11\/2026/);
    expect(dia.className).toContain("border-destructive");
    expect(dia.querySelector(".text-destructive")?.textContent).toBe("atrasado");
  });

  it("dia quitado tem borda verde e situação em verde", () => {
    montar(dias);
    const dia = botao(/04\/11\/2026/);
    expect(dia.className).toContain("border-emerald-600");
    expect(dia.className).not.toContain("border-destructive");
    expect(dia.querySelector(".text-emerald-700")?.textContent).toBe("quitado");
  });

  it("dia em aberto sem atraso fica com a borda neutra", () => {
    montar(dias);
    const dia = botao(/03\/11\/2026/);
    expect(dia.className).toContain("border-border");
    expect(dia.querySelector(".text-muted-foreground")?.textContent).toBe("1 em aberto");
  });

  it("quanto mais dinheiro em aberto, mais azul", () => {
    montar(dias);
    const maior = opacidade(botao(/02\/11\/2026/));
    const metade = opacidade(botao(/03\/11\/2026/));
    const zerado = opacidade(botao(/04\/11\/2026/));
    expect(maior).toBeCloseTo(0.3);
    expect(metade).toBeCloseTo(0.18);
    expect(zerado).toBe(0);
    expect(maior).toBeGreaterThan(metade);
  });
});
