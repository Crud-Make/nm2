import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { comprovantesVazios, painelVazio, semanaVazia } from "../mocks/painel";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Honorario } from "../api/honorarios";
import { TelaDoFinanceiro } from "./tela-do-financeiro";

const servidor = setupServer(painelVazio, semanaVazia, comprovantesVazios);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const PARCELA = "00000000-0000-7000-8000-000000000031";
const BASE: Honorario = {
  id: "00000000-0000-7000-8000-000000000030",
  contato: { id: "00000000-0000-7000-8000-000000000003", nome: "Ana Souza" },
  descricao: "Pensão por morte",
  valorTotalCentavos: 40000,
  forma: "parcelado",
  situacao: "ativo",
  criadoEm: "2026-10-02T15:00:00Z",
  parcelas: [
    {
      id: PARCELA,
      numero: 1,
      valorCentavos: 40000,
      vencimento: "2026-12-01",
      situacao: "aberta",
      vencida: false,
    },
  ],
};

function montar(admin: boolean, atual: { h: Honorario }) {
  servidor.use(
    http.get("*/v1/honorarios", () => HttpResponse.json({ itens: [atual.h], total: 1 })),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoFinanceiro admin={admin} euId="u-1" />
    </QueryClientProvider>,
  );
}

async function abrir() {
  fireEvent.click(await screen.findByRole("button", { name: /Ana Souza/ }));
}

describe("cancelar (spec 038, item 8)", () => {
  it("não admin não vê os botões de cancelar", async () => {
    montar(false, { h: BASE });
    await abrir();
    expect(screen.queryByRole("button", { name: "Cancelar honorário" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Cancelar parcela 1" })).toBeNull();
  });

  it("admin confirma e o honorário aparece cancelado", async () => {
    const atual = { h: BASE };
    servidor.use(
      http.post("*/v1/honorarios/:id/cancelar", () => {
        atual.h = {
          ...BASE,
          situacao: "cancelado",
          parcelas: BASE.parcelas.map((p) => ({
            ...p,
            situacao: "cancelada" as const,
          })),
        };
        return HttpResponse.json(atual.h);
      }),
    );
    montar(true, atual);
    await abrir();
    fireEvent.click(screen.getByRole("button", { name: "Cancelar honorário" }));
    expect(screen.getByText(/as pagas ficam/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Confirmar cancelamento" }));
    expect(await screen.findByText("cancelado")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Cancelar honorário" })).toBeNull();
  });

  it("admin cancela a parcela e o botão some", async () => {
    const atual = { h: BASE };
    servidor.use(
      http.post("*/v1/parcelas/:id/cancelar", () => {
        atual.h = {
          ...BASE,
          parcelas: [{ ...BASE.parcelas[0]!, situacao: "cancelada" }],
        };
        return HttpResponse.json(atual.h);
      }),
    );
    montar(true, atual);
    await abrir();
    fireEvent.click(screen.getByRole("button", { name: "Cancelar parcela 1" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar cancelamento" }));
    expect(await screen.findByText("cancelada")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Cancelar parcela 1" })).toBeNull();
  });

  it("mostra o título do 409 do servidor", async () => {
    servidor.use(
      http.post("*/v1/parcelas/:id/cancelar", () =>
        HttpResponse.json({ title: "Parcela já paga" }, { status: 409 }),
      ),
    );
    montar(true, { h: BASE });
    await abrir();
    fireEvent.click(screen.getByRole("button", { name: "Cancelar parcela 1" }));
    fireEvent.click(screen.getByRole("button", { name: "Confirmar cancelamento" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Parcela já paga");
  });
});
