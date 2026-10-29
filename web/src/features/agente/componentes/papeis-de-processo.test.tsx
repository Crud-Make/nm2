import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { estadoInicial } from "../mocks/estado";
import { criarHandlersDoAgente } from "../mocks/handlers";
import { TelaDoAgente } from "./tela-do-agente";

const servidor = setupServer(
  http.get("*/v1/conhecimento/fontes", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/agentes/:papel/fontes-conhecimento", () => HttpResponse.json({ fonteIds: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoAgente admin busca={{}} aoMudar={() => {}} />
    </QueryClientProvider>,
  );
}

const interruptor = (nome: string) => screen.findByRole("switch", { name: nome });
const AVISO_ESPERA = /Ligue antes o Leitor de movimentações/;

describe("papéis de processo (spec 026, cenário 37)", () => {
  it("mostram nome e função, desligados, e o Aviso ao cliente espera o Leitor", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    const leitor = await interruptor("Leitor de movimentações");
    const aviso = await interruptor("Aviso ao cliente");
    expect(leitor.getAttribute("aria-checked")).toBe("false");
    expect(screen.getByText(/Lê cada movimentação que chega/)).toBeTruthy();
    expect(screen.getByText(/Sentença e decisão de mérito ficam para o advogado/)).toBeTruthy();
    expect(aviso.hasAttribute("disabled")).toBe(true);
    expect(screen.getByText(AVISO_ESPERA)).toBeTruthy();
    expect(document.body.textContent).not.toMatch(/\bIA\b/);
  });

  it("ligar o Leitor libera o Aviso ao cliente", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    fireEvent.click(await interruptor("Leitor de movimentações"));
    const aviso = await interruptor("Aviso ao cliente");
    await waitFor(() => expect(aviso.hasAttribute("disabled")).toBe(false));
    expect(screen.queryByText(AVISO_ESPERA)).toBeNull();
    fireEvent.click(aviso);
    await screen.findByRole("switch", { name: "Aviso ao cliente", checked: true });
  });

  it("Aviso ligado com o Leitor desligado pode ser desligado", async () => {
    const papeis = estadoInicial().map((p) => ({ ...p, ligado: p.papel === "aviso_cliente" }));
    servidor.use(...criarHandlersDoAgente({ papeis }));
    montar();
    const aviso = await interruptor("Aviso ao cliente");
    expect(aviso.hasAttribute("disabled")).toBe(false);
    expect(screen.queryByText(AVISO_ESPERA)).toBeNull();
    fireEvent.click(aviso);
    await screen.findByRole("switch", { name: "Aviso ao cliente", checked: false });
  });
});
