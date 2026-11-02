import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Relatorio } from "../api/semana";
import { segundaDaSemana, variacao } from "../semana";
import { TelaDeBI } from "./tela-de-bi";

const CONVERSA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01";
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function relatorio(parcial: Partial<Relatorio> = {}): Relatorio {
  return {
    inicio: "2026-10-26",
    fim: "2026-11-01",
    movimento: {
      contatosNovos: 12,
      contatosNovosAntes: 10,
      recebidas: 80,
      recebidasAntes: 80,
      enviadas: 70,
      enviadasAntes: 50,
      conversasAtivas: 30,
    },
    funil: { fecharam: 3, fecharamAntes: 2, emAndamento: 9, paradosNoTopo: 4 },
    fatos: null,
    fatosTotal: null,
    atencao: {
      semResposta: [
        {
          contatoId: "c1",
          conversaId: CONVERSA,
          nome: "Maria Souza",
          quando: "2026-10-28T15:00:00Z",
        },
      ],
      reclamaram: null,
      pagamentoAtrasado: null,
      duvidaAberta: null,
    },
    ...parcial,
  };
}

function montar(rel: Relatorio | "erro" | "espera") {
  servidor.use(
    http.get("*/v1/bi/semanas", () => HttpResponse.json([])),
    http.get("*/v1/bi/semana", () => {
      if (rel === "espera") return new Promise<never>(() => {});
      if (rel === "erro") return HttpResponse.json({ title: "x" }, { status: 500 });
      return HttpResponse.json(rel);
    }),
  );
  const aoAbrirConversa = vi.fn();
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <TelaDeBI aoAbrirConversa={aoAbrirConversa} aoAbrirCaixa={vi.fn()} />
    </QueryClientProvider>,
  );
  return aoAbrirConversa;
}

describe("aba A semana", () => {
  it("mostra o esqueleto enquanto carrega", () => {
    montar("espera");
    expect(screen.getByRole("status", { name: "Carregando a semana" })).toBeTruthy();
  });

  it("mostra o erro com como tentar de novo", async () => {
    montar("erro");
    expect(await screen.findByText("Não foi possível carregar os números da semana.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });

  it("bloco ainda não migrado mostra ainda não disponível e o nome abre a conversa", async () => {
    const abrir = montar(relatorio());
    fireEvent.click(await screen.findByRole("button", { name: /Maria Souza/ }));
    expect(abrir).toHaveBeenCalledWith(CONVERSA);
    expect(screen.getAllByText(/Ainda não disponível/).length).toBeGreaterThan(3);
    expect(screen.getByText("+20%")).toBeTruthy();
  });

  it("o funil aparece e semana sem pendência diz nada pendente", async () => {
    const atencao = { semResposta: [], reclamaram: [], pagamentoAtrasado: [], duvidaAberta: [] };
    montar(
      relatorio({
        funil: { fecharam: 3, fecharamAntes: 2, emAndamento: 9, paradosNoTopo: 4 },
        atencao,
      }),
    );
    expect(await screen.findByText("nada pendente nesta semana")).toBeTruthy();
    expect(screen.getByText("9")).toBeTruthy();
  });
});

describe("regras da semana", () => {
  it("domingo 22h em São Paulo ainda é a semana da segunda anterior", () => {
    expect(segundaDaSemana(new Date("2026-11-02T01:00:00Z"))).toBe("2026-10-26");
  });
  it("variação sem base some", () => {
    expect(variacao(5, 0)).toBeNull();
    expect(variacao(0, 0)).toBe(0);
  });
});
