import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { RankingDaSemana as Ranking } from "../api/ranking";
import { RankingDaSemana } from "./ranking-da-semana";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <RankingDaSemana />
    </QueryClientProvider>,
  );
}

const pessoa = (n: number, nome: string, t: number, p: number) => ({
  usuarioId: `0199a1f0-0000-7000-8000-00000000003${n}`,
  nome,
  tarefasConcluidas: t,
  pecasFinalizadas: p,
  total: t + p,
});

function responder(corpo: Ranking | null) {
  servidor.use(
    http.get("*/v1/painel/ranking-semana", () =>
      corpo === null ? new HttpResponse(null, { status: 503 }) : HttpResponse.json(corpo),
    ),
  );
}

const semana = { inicio: "2026-12-21", fim: "2026-12-27" };

describe("Ranking da semana", () => {
  it("lista na ordem do servidor, com período, tarefas, peças e total; destaca os 3 primeiros", async () => {
    responder({
      ...semana,
      pessoas: [
        pessoa(1, "Bruno", 6, 3),
        pessoa(2, "Carla", 4, 2),
        pessoa(3, "Davi", 3, 0),
        pessoa(4, "Eva", 1, 0),
      ],
    });
    montar();
    expect(await screen.findByText("Bruno")).toBeTruthy();
    expect(screen.getByText("seg 21/12 – dom 27/12")).toBeTruthy();
    const linhas = screen.getAllByRole("row").slice(1);
    expect(
      linhas.map((l) =>
        within(l)
          .getAllByRole("cell")
          .map((c) => c.textContent),
      ),
    ).toEqual([
      ["1", "Bruno", "6", "3", "9"],
      ["2", "Carla", "4", "2", "6"],
      ["3", "Davi", "3", "0", "3"],
      ["4", "Eva", "1", "0", "1"],
    ]);
    expect(linhas.map((l) => l.classList.contains("ranking-topo"))).toEqual([
      true,
      true,
      true,
      false,
    ]);
  });

  it("semana vazia diz que ninguém concluiu nada", async () => {
    responder({ ...semana, pessoas: [] });
    montar();
    expect(await screen.findByText("Ninguém concluiu nada nesta semana ainda")).toBeTruthy();
  });

  it("erro mostra o aviso e tenta de novo", async () => {
    responder(null);
    montar();
    expect(await screen.findByText("Não deu para carregar o ranking da semana.")).toBeTruthy();
    responder({ ...semana, pessoas: [pessoa(1, "Bruno", 1, 0)] });
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Bruno")).toBeTruthy();
  });
});
