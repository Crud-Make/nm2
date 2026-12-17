import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { PainelDaSemana } from "../../api/semana";
import { QuadrosDaSemana } from "./quadros-da-semana";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.unstubAllGlobals();
});
afterAll(() => servidor.close());

function movimento(reduzido: boolean) {
  vi.stubGlobal("matchMedia", (consulta: string) => ({
    matches: reduzido && consulta.includes("reduce"),
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
}

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <QuadrosDaSemana />
    </QueryClientProvider>,
  );
}

const ID = (n: number) => `0199a1f0-0000-7000-8000-00000000000${n}`;
const dia = (n: number) => `2026-12-${String(14 + n).padStart(2, "0")}`;

const semana: PainelDaSemana = {
  inicio: dia(0),
  fim: dia(6),
  hoje: dia(3),
  audiencias: {
    total: 7,
    porDia: [0, 1, 2, 3, 4, 5, 6].map((n) => ({
      dia: dia(n),
      audiencias: n % 3,
      prazos: 1,
    })),
    proximas: [
      {
        id: ID(1),
        dataHora: "2026-12-17T17:30:00Z",
        titulo: "Conciliação Dona Maria",
        link: "https://sala.exemplo/1",
      },
    ],
  },
  fazer: {
    hoje: 3,
    atrasadas: 2,
    fatais: 1,
    concluidasHoje: 1,
    lembretes: 4,
    tarefas: [
      {
        id: ID(2),
        titulo: "Contestação",
        prazo: "2026-12-15T15:00:00Z",
        atrasada: true,
      },
    ],
  },
  pastas: {
    pendentesDocumento: 12,
    precisamAtencao: 5,
    finalizadasSemana: 8,
    porStatus: [
      { status: "falta_documento", total: 12 },
      { status: "em_andamento", total: 9 },
      { status: "pronto_para_protocolo", total: 0 },
      { status: "feito_protocolo", total: 3 },
      { status: "concluido", total: 2 },
      { status: "acompanhar", total: 1 },
    ],
  },
  financeiro: {
    comprovantes: 6,
    comprovantesCentavos: 123456,
    confirmados: 4,
    aConfirmar: 2,
    comprovantesPorDia: [1, 0, 2, 3, 0, 0, 0],
    clientesAPagar: 9,
    parcelasNaSemana: 11,
    parcelasPagas: 3,
    aReceberCentavos: 500000,
    atrasadas: 2,
  },
};

function responder(corpo: PainelDaSemana) {
  servidor.use(http.get("*/v1/painel/semana", () => HttpResponse.json(corpo)));
}

const quadro = (nome: string) => within(screen.getByRole("region", { name: nome }));

describe("Quadros da semana", () => {
  it("os quatro quadros mostram os números da rota", async () => {
    movimento(true);
    responder(semana);
    montar();
    await screen.findByRole("region", {
      name: "Audiências e agenda da semana",
    });
    const aud = quadro("Audiências e agenda da semana");
    expect(aud.getByLabelText("7")).toBeTruthy();
    expect(aud.getByText("Conciliação Dona Maria")).toBeTruthy();
    expect(aud.getByRole("link", { name: "Entrar na sala" }).getAttribute("href")).toBe(
      "https://sala.exemplo/1",
    );
    const fazer = quadro("O que fazer hoje");
    expect(fazer.getByLabelText("Concluídas hoje: 25%")).toBeTruthy();
    expect(fazer.getByText("atrasadas")).toBeTruthy();
    expect(fazer.getByText("Contestação")).toBeTruthy();
    expect(fazer.getByRole("link", { name: "Abrir tarefas" }).getAttribute("href")).toBe(
      "/tarefas",
    );
    const pastas = quadro("Pastas");
    expect(pastas.getByLabelText("12")).toBeTruthy();
    expect(pastas.getByText("Protocolado")).toBeTruthy();
    expect(pastas.getByText("Falta documento")).toBeTruthy();
    const fin = quadro("Financeiro da semana");
    expect(fin.getByLabelText("R$ 1.234,56")).toBeTruthy();
    expect(fin.getByLabelText("R$ 5.000,00")).toBeTruthy();
    expect(fin.getByText("2 a confirmar")).toBeTruthy();
    expect(screen.getByText(/^Ao vivo · atualizado \d{2}:\d{2}$/)).toBeTruthy();
  });

  it("sem os centavos (atendente) não mostra R$", async () => {
    movimento(true);
    const { comprovantesCentavos: _c, aReceberCentavos: _r, ...financeiro } = semana.financeiro;
    responder({ ...semana, financeiro });
    montar();
    const regiao = await screen.findByRole("region", {
      name: "Financeiro da semana",
    });
    expect(within(regiao).queryByText(/R\$/)).toBeNull();
    expect(within(regiao).queryByLabelText(/R\$/)).toBeNull();
    expect(within(regiao).getByLabelText("9")).toBeTruthy();
  });

  it("com reduced motion o número aparece já no valor final", async () => {
    movimento(true);
    responder(semana);
    montar();
    const regiao = await screen.findByRole("region", { name: "Pastas" });
    expect(within(regiao).getAllByText("12")).toHaveLength(2);
  });

  it("com movimento o número conta até o valor", async () => {
    movimento(false);
    responder(semana);
    montar();
    const regiao = await screen.findByRole("region", { name: "Pastas" });
    expect(await within(regiao).findByText("12", undefined, { timeout: 2000 })).toBeTruthy();
  });

  it("vazios dizem o que falta", async () => {
    movimento(true);
    responder({
      ...semana,
      audiencias: { ...semana.audiencias, proximas: [] },
      fazer: { ...semana.fazer, tarefas: [] },
      financeiro: { ...semana.financeiro, comprovantes: 0 },
    });
    montar();
    expect(await screen.findByText("Nenhuma audiência nesta semana")).toBeTruthy();
    expect(screen.getByText("Nada para hoje")).toBeTruthy();
    expect(screen.getByText("Nenhum comprovante nesta semana")).toBeTruthy();
  });

  it("erro mostra o texto e tenta de novo", async () => {
    movimento(true);
    servidor.use(http.get("*/v1/painel/semana", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect(await screen.findByText("Não foi possível carregar a semana")).toBeTruthy();
    responder(semana);
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByRole("region", { name: "Pastas" })).toBeTruthy();
  });
});
