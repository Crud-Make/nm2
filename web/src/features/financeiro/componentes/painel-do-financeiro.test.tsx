import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PainelFinanceiro } from "../api/painel";
import { intensidade } from "../formatacao";
import { PainelDoFinanceiro } from "./painel-do-financeiro";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDoFinanceiro admin={false} euId="u-1" />
    </QueryClientProvider>,
  );
}

const painel: PainelFinanceiro = {
  periodo: "mensal",
  meta: null,
  inicio: "2026-11-01",
  fim: "2026-11-30",
  recebidoCentavos: 150000,
  previstoCentavos: 300000,
  variacaoPercentual: 50,
  proximosSeteDiasCentavos: 45000,
  atrasadoCentavos: 33334,
  atrasadoClientes: 2,
  agenda: [
    {
      data: "2026-11-02",
      abertoCentavos: 33334,
      abertas: 1,
      pagas: 0,
      atrasado: true,
      quitado: false,
    },
    { data: "2026-11-10", abertoCentavos: 0, abertas: 0, pagas: 2, atrasado: false, quitado: true },
  ],
  serie: [
    { inicio: "2026-10-01", fim: "2026-10-31", entrouCentavos: 100000, previstoCentavos: 120000 },
  ],
};

function responder(corpo: PainelFinanceiro, periodos: string[] = []) {
  servidor.use(
    http.get("*/v1/financeiro/painel", ({ request }) => {
      periodos.push(new URL(request.url).searchParams.get("periodo") ?? "");
      return HttpResponse.json(corpo);
    }),
    http.get("*/v1/parcelas", () => HttpResponse.json({ itens: [], total: 0 })),
  );
}

describe("PainelDoFinanceiro", () => {
  it("mostra os números, a variação, o atrasado por cliente, a agenda e a série", async () => {
    responder(painel);
    montar();
    expect(await screen.findByText(/1\.500,00/)).toBeTruthy();
    expect(screen.getByText("+50% sobre o período anterior")).toBeTruthy();
    expect(screen.getByText("2 clientes")).toBeTruthy();
    expect(screen.getByText("atrasado")).toBeTruthy();
    expect(screen.getByText("quitado")).toBeTruthy();
    expect(screen.getByText("01/10/2026 a 31/10/2026")).toBeTruthy();
  });

  it("variação nula some e agenda vazia diz que nada vence", async () => {
    responder({ ...painel, variacaoPercentual: null, agenda: [], serie: [] });
    montar();
    expect(await screen.findByText("Nenhuma parcela vence neste mês.")).toBeTruthy();
    expect(screen.queryByText(/sobre o período anterior/)).toBeNull();
  });

  it("troca para semanal pedindo o período à API", async () => {
    const periodos: string[] = [];
    responder(painel, periodos);
    montar();
    await screen.findByText(/1\.500,00/);
    fireEvent.click(screen.getByRole("button", { name: "Semana" }));
    await screen.findByRole("status").catch(() => undefined);
    await screen.findByText(/1\.500,00/);
    expect(periodos).toEqual(["mensal", "semanal"]);
  });

  it("erro mostra o aviso e tenta de novo", async () => {
    servidor.use(http.get("*/v1/financeiro/painel", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("Não deu para carregar");
    responder(painel);
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText(/1\.500,00/)).toBeTruthy();
  });

  it("intensidade: zero sem dinheiro, cresce com o valor", () => {
    expect(intensidade(0, 100)).toBe(0);
    expect(intensidade(100, 100)).toBe(0.75);
    expect(intensidade(50, 100)).toBeLessThan(0.75);
  });
});
