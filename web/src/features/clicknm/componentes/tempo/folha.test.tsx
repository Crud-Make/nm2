import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { FiltroDaFolha } from "../../api/tempo";
import { PESSOA, TAREFA } from "../../teste/dados";
import { FolhaDeHoras } from "./folha-de-horas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const OUTRA = "90000000-0000-4000-8000-000000000002";
const DIAS = [
  "2026-11-02",
  "2026-11-03",
  "2026-11-04",
  "2026-11-05",
  "2026-11-06",
  "2026-11-07",
  "2026-11-08",
];

function folha(linhas = true) {
  return {
    semana: "2026-11-02",
    usuario: { id: PESSOA, nome: "Pessoa exemplo" },
    dias: DIAS,
    linhas: linhas
      ? [
          {
            tarefa: { id: TAREFA, descricao: "Protocolar petição" },
            segundosPorDia: [3600, 0, 5400, 0, 0, 0, 0],
            totalSeg: 9000,
          },
        ]
      : [],
    totaisPorDia: linhas ? [3600, 0, 5400, 0, 0, 0, 0] : [0, 0, 0, 0, 0, 0, 0],
    totalSeg: linhas ? 9000 : 0,
    totalFaturavelSeg: linhas ? 3600 : 0,
  };
}

function base(papel = "atendente") {
  return [
    http.get("*/v1/eu", () => HttpResponse.json({ id: PESSOA, nome: "Pessoa exemplo", papel })),
    http.get("*/v1/usuarios", () =>
      HttpResponse.json({
        itens: [
          { id: PESSOA, nome: "Pessoa exemplo", papel },
          { id: OUTRA, nome: "Outra pessoa", papel: "atendente" },
        ],
      }),
    ),
  ];
}

function montar(handlers: RequestHandler[], filtro: FiltroDaFolha = {}) {
  servidor.use(...handlers);
  const aoMudar = vi.fn();
  const aoAbrirTarefa = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <FolhaDeHoras filtro={filtro} aoMudar={aoMudar} aoAbrirTarefa={aoAbrirTarefa} />
    </QueryClientProvider>,
  );
  return { aoMudar, aoAbrirTarefa };
}

describe("folha de horas", () => {
  it("mostra a semana de segunda a domingo com os totais por dia e da semana", async () => {
    const { aoAbrirTarefa } = montar([
      ...base(),
      http.get("*/v1/clicknm/folha", () => HttpResponse.json(folha())),
    ]);
    const tabela = await screen.findByRole("table");
    expect(within(tabela).getByText("seg 02/11")).toBeTruthy();
    expect(within(tabela).getByText("dom 08/11")).toBeTruthy();
    expect(within(tabela).getAllByText("1h 30m")).toHaveLength(2);
    expect(within(tabela).getAllByText("2h 30m")).toHaveLength(2);
    expect(screen.getByText("02/11 a 08/11/2026")).toBeTruthy();
    expect(screen.getByText(/2h 30m na semana, faturável 1h/)).toBeTruthy();
    expect(screen.queryByRole("combobox", { name: "Pessoa" })).toBeNull();
    fireEvent.click(within(tabela).getByRole("button", { name: "Protocolar petição" }));
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA);
  });

  it("navega para a semana anterior e a próxima pela segunda-feira", async () => {
    const { aoMudar } = montar([
      ...base(),
      http.get("*/v1/clicknm/folha", () => HttpResponse.json(folha())),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Semana anterior" }));
    expect(aoMudar).toHaveBeenLastCalledWith({ semana: "2026-10-26" });
    fireEvent.click(screen.getByRole("button", { name: "Próxima semana" }));
    expect(aoMudar).toHaveBeenLastCalledWith({ semana: "2026-11-09" });
  });

  it("semana sem lançamento diz isso", async () => {
    montar([...base(), http.get("*/v1/clicknm/folha", () => HttpResponse.json(folha(false)))]);
    expect(await screen.findByText("Nenhum tempo lançado nesta semana")).toBeTruthy();
  });

  it("gestor escolhe a pessoa; a busca leva usuarioId e semana", async () => {
    const pedidos: string[] = [];
    const { aoMudar } = montar(
      [
        ...base("gestor"),
        http.get("*/v1/clicknm/folha", ({ request }) => {
          pedidos.push(new URL(request.url).search);
          return HttpResponse.json(folha());
        }),
      ],
      { usuarioId: PESSOA, semana: "2026-11-05" },
    );
    await waitFor(() => expect(pedidos).toEqual([`?usuarioId=${PESSOA}&semana=2026-11-05`]));
    fireEvent.change(await screen.findByRole("combobox", { name: "Pessoa" }), {
      target: { value: OUTRA },
    });
    expect(aoMudar).toHaveBeenCalledWith({ usuarioId: OUTRA, semana: "2026-11-05" });
  });

  it("403 diz que só o gestor vê a folha de outra pessoa", async () => {
    montar(
      [...base(), http.get("*/v1/clicknm/folha", () => HttpResponse.json({}, { status: 403 }))],
      { usuarioId: OUTRA },
    );
    expect(await screen.findByText(/Só o gestor vê a folha/)).toBeTruthy();
  });

  it("Exportar CSV baixa o arquivo da semana", async () => {
    const pedidos: string[] = [];
    const criar = vi.fn(() => "blob:folha");
    URL.createObjectURL = criar;
    URL.revokeObjectURL = vi.fn();
    montar([
      ...base(),
      http.get("*/v1/clicknm/folha", () => HttpResponse.json(folha())),
      http.get("*/v1/clicknm/folha.csv", ({ request }) => {
        pedidos.push(new URL(request.url).search);
        return new HttpResponse("﻿Tarefa;seg\n", {
          headers: {
            "Content-Type": "text/csv",
            "Content-Disposition": 'attachment; filename="folha-de-horas-2026-11-02.csv"',
          },
        });
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Exportar CSV" }));
    await waitFor(() => expect(criar).toHaveBeenCalled());
    expect(pedidos).toEqual(["?semana=2026-11-02"]);
  });
});
