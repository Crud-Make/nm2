import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { Minuta } from "../api/minutas";
import { MinutasNaFicha } from "./minutas-na-ficha";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: crypto.randomUUID(),
    contatoId: CONTATO,
    titulo: "Petição de exemplo",
    instrucao: "",
    documentoIds: [],
    estado: "pronta",
    versaoAtual: 1,
    criadaEm: "2026-10-25T13:05:00Z",
    atualizadaEm: "2026-10-25T13:06:00Z",
    ...parcial,
  };
}

function montar() {
  const aoAbrir = vi.fn();
  const aoPedirNova = vi.fn();
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <MinutasNaFicha
        contatoId={CONTATO}
        aoAbrir={aoAbrir}
        aoPedirNova={aoPedirNova}
      />
    </QueryClientProvider>,
  );
  return { aoAbrir, aoPedirNova };
}

describe("MinutasNaFicha", () => {
  it("lê só as minutas do contato e mostra título, estado e data; o título abre a minuta", async () => {
    const pedida = minuta({ titulo: "Contestação", estado: "descartada" });
    let contatoPedido: string | null = null;
    servidor.use(
      http.get("*/v1/minutas", ({ request }) => {
        contatoPedido = new URL(request.url).searchParams.get("contatoId");
        return HttpResponse.json({ itens: [pedida] });
      }),
    );
    const { aoAbrir } = montar();
    fireEvent.click(await screen.findByRole("button", { name: "Contestação" }));
    expect(aoAbrir).toHaveBeenCalledWith(pedida.id);
    expect(contatoPedido).toBe(CONTATO);
    expect(screen.getByText("Descartada")).toBeTruthy();
    expect(screen.getByText("25/10/2026 10:05")).toBeTruthy();
  });

  it("vazio diz que o cliente não tem minuta e Nova minuta abre o pedido", async () => {
    servidor.use(
      http.get("*/v1/minutas", () => HttpResponse.json({ itens: [] })),
    );
    const { aoPedirNova } = montar();
    expect(
      await screen.findByText("Nenhuma minuta para este cliente"),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Nova minuta" }));
    expect(aoPedirNova).toHaveBeenCalledOnce();
  });

  it("carregando mostra o esqueleto e erro diz o que fazer", async () => {
    servidor.use(
      http.get("*/v1/minutas", () => HttpResponse.json({}, { status: 500 })),
    );
    montar();
    expect(
      screen.getByRole("status", { name: "Lendo as minutas do cliente" }),
    ).toBeTruthy();
    expect(
      await screen.findByText(/Não foi possível ler as minutas deste cliente/),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
