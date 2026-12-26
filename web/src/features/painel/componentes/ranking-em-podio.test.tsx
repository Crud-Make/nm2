import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PessoaDoRanking, RankingDaSemana } from "../api/ranking";
import { RankingEmPodio } from "./ranking-em-podio";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const pessoa = (
  n: number,
  nome: string,
  t: number,
  p: number,
  extra: Partial<PessoaDoRanking> = {},
) => ({
  usuarioId: `0199a1f0-0000-7000-8000-00000000003${n}`,
  nome,
  tarefasConcluidas: t,
  pecasFinalizadas: p,
  total: t + p,
  ...extra,
});

const SEMANA: RankingDaSemana = {
  inicio: "2026-12-21",
  fim: "2026-12-27",
  pessoas: [
    pessoa(1, "Bruno Lima", 6, 3, { avatar: "avatar-05" }),
    pessoa(2, "Carla Dias", 4, 2, { fotoUrl: "/v1/usuarios/x/foto?v=1" }),
    pessoa(3, "Davi Rocha", 3, 0),
    pessoa(4, "Eva Melo", 1, 0),
  ],
};
const MES: RankingDaSemana = {
  inicio: "2026-12-01",
  fim: "2026-12-31",
  pessoas: [pessoa(5, "Fabi Nunes", 20, 4)],
};

function montar(respostas: Record<string, RankingDaSemana | null>) {
  const pedidos: string[] = [];
  servidor.use(
    http.get("*/v1/painel/ranking-semana", ({ request }) => {
      const periodo = new URL(request.url).searchParams.get("periodo") ?? "";
      pedidos.push(periodo);
      const corpo = respostas[periodo];
      return corpo ? HttpResponse.json(corpo) : new HttpResponse(null, { status: 503 });
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <RankingEmPodio />
    </QueryClientProvider>,
  );
  return pedidos;
}

const lugares = () => screen.getAllByText(/º lugar:/).map((e) => e.textContent);

describe("RankingEmPodio", () => {
  it("mostra 2º, 1º e 3º nessa ordem, com o lugar escrito e o total", async () => {
    const pedidos = montar({ semana: SEMANA });
    await screen.findByText("1º lugar: Bruno Lima, 9 pontos");
    expect(lugares()).toEqual([
      "2º lugar: Carla Dias, 6 pontos",
      "1º lugar: Bruno Lima, 9 pontos",
      "3º lugar: Davi Rocha, 3 pontos",
    ]);
    expect(screen.queryByText(/Eva/)).toBeNull();
    expect(screen.getByText("9 pts")).toBeTruthy();
    expect(pedidos).toEqual(["semana"]);
    expect(screen.getByLabelText("Pódio da semana")).toBeTruthy();
  });

  it("trocar para Mês refaz a consulta com periodo=mes", async () => {
    const pedidos = montar({ semana: SEMANA, mes: MES });
    await screen.findByText("1º lugar: Bruno Lima, 9 pontos");
    fireEvent.click(screen.getByRole("button", { name: "Mês" }));
    expect(await screen.findByText("1º lugar: Fabi Nunes, 24 pontos")).toBeTruthy();
    expect(pedidos).toEqual(["semana", "mes"]);
    expect(screen.getByLabelText("Pódio do mês")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Mês" }).getAttribute("aria-pressed")).toBe("true");
  });

  it("clicar abre o balão com a lista completa e o período; Esc fecha", async () => {
    montar({ semana: SEMANA });
    fireEvent.click(
      await screen.findByRole("button", { name: "Ver o ranking completo da semana" }),
    );
    const balao = screen.getByRole("dialog", { name: "Destaques da semana" });
    expect(within(balao).getByText("21/12 a 27/12")).toBeTruthy();
    const linhas = within(balao)
      .getAllByRole("listitem")
      .map((l) => l.textContent);
    expect(linhas).toEqual([
      "1ºBruno Lima6 tarefas · 3 peças9 pts",
      "2ºCarla Dias4 tarefas · 2 peças6 pts",
      "3ºDRDavi Rocha3 tarefas · 0 peças3 pts",
      "4ºEMEva Melo1 tarefa · 0 peças1 pt",
    ]);
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("no mês o balão mostra o nome do mês", async () => {
    montar({ semana: SEMANA, mes: MES });
    fireEvent.click(await screen.findByRole("button", { name: "Mês" }));
    fireEvent.click(await screen.findByRole("button", { name: "Ver o ranking completo do mês" }));
    await waitFor(() => expect(screen.getByText("Dezembro de 2026")).toBeTruthy());
  });

  it("vazio mostra as carinhas cinzas e a frase", async () => {
    montar({ semana: { ...SEMANA, pessoas: [] } });
    expect(await screen.findByText("Ninguém pontuou ainda")).toBeTruthy();
    expect(screen.queryAllByText(/º lugar:/)).toHaveLength(0);
  });

  it("erro avisa e tenta de novo", async () => {
    const respostas: Record<string, RankingDaSemana | null> = { semana: null };
    montar(respostas);
    expect(await screen.findByText("Não deu para carregar os destaques.")).toBeTruthy();
    respostas.semana = SEMANA;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("1º lugar: Bruno Lima, 9 pontos")).toBeTruthy();
  });
});
