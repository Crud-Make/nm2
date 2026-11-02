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

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <AgendaDoMes agenda={agenda} />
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
});
