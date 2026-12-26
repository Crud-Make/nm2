import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { components } from "@/api/esquema";

import { TelaGeral } from "./tela-geral";

type Eu = components["schemas"]["Eu"];

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const BASE: Eu = {
  id: "0199a1f0-0000-7000-8000-000000000001",
  nome: "Ana Souza",
  email: "ana@exemplo.com",
  papel: "atendente",
  areas: [],
  escritorio: { id: "0199a1f0-0000-7000-8000-0000000000e1", nome: "Escritório Exemplo" },
};

function montar(inicial: Eu) {
  let eu = inicial;
  const corpos: unknown[] = [];
  servidor.use(
    http.get("*/v1/eu", () => HttpResponse.json(eu)),
    http.put("*/v1/eu/avatar", async ({ request }) => {
      const corpo = (await request.json()) as { avatar: Eu["avatar"] | null };
      corpos.push(corpo);
      eu = { ...eu, avatar: corpo.avatar ?? undefined };
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaGeral />
    </QueryClientProvider>,
  );
  return corpos;
}

describe("Escolha de avatar em Configurações gerais", () => {
  it("mostra os 12 avatares e grava a escolha pelo PUT, marcando o escolhido", async () => {
    const corpos = montar(BASE);
    expect(await screen.findByText("Ou escolha um avatar")).toBeTruthy();
    const opcoes = screen.getAllByRole("button", { name: /^Avatar \d+:/ });
    expect(opcoes).toHaveLength(12);
    fireEvent.click(screen.getByRole("button", { name: /^Avatar 3:/ }));
    await waitFor(() => expect(corpos).toEqual([{ avatar: "avatar-03" }]));
    await waitFor(() =>
      expect(screen.getByRole("button", { name: /^Avatar 3:/ }).getAttribute("aria-pressed")).toBe(
        "true",
      ),
    );
    expect(screen.getByRole("img", { name: "Ana Souza" }).getAttribute("data-forma")).toBe(
      "avatar",
    );
  });

  it("Sem avatar manda null", async () => {
    const corpos = montar({ ...BASE, avatar: "avatar-05" });
    fireEvent.click(await screen.findByRole("button", { name: "Sem avatar" }));
    await waitFor(() => expect(corpos).toEqual([{ avatar: null }]));
  });

  it("com foto salva avisa que a foto tem prioridade", async () => {
    montar({ ...BASE, fotoUrl: "/v1/eu/foto?v=2" });
    expect(
      await screen.findByText("Sua foto aparece no lugar do avatar enquanto estiver salva."),
    ).toBeTruthy();
  });

  it("erro ao gravar aparece perto da grade", async () => {
    montar(BASE);
    servidor.use(http.put("*/v1/eu/avatar", () => new HttpResponse(null, { status: 503 })));
    fireEvent.click(await screen.findByRole("button", { name: /^Avatar 1:/ }));
    expect(await screen.findByText("Não deu para trocar o avatar. Tente de novo.")).toBeTruthy();
  });
});
