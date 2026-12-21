import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { CanalDoClaude } from "./canal-do-claude";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.restoreAllMocks();
});
afterAll(() => servidor.close());

const CHAVE = {
  id: "8d3c9f1e-0000-4000-8000-000000000001",
  nome: "Claude",
  criadaEm: "2026-12-21T12:00:00Z",
  usadaEm: null,
  revogadaEm: null,
};
const BASE = {
  chave: "honorarios",
  nome: "Honorários",
  fonteId: "8d3c9f1e-0000-4000-8000-000000000002",
  sha256: "a".repeat(64),
  estado: "falha",
  trechos: 12,
  atualizadaEm: "2026-12-21T12:30:00Z",
};

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <CanalDoClaude />
    </QueryClientProvider>,
  );
}

describe("CanalDoClaude", () => {
  it("mostra o segredo uma vez e some ao fechar", async () => {
    let chaves: (typeof CHAVE)[] = [];
    servidor.use(
      http.get("*/v1/conhecimento/canal/chaves", () => HttpResponse.json({ itens: chaves })),
      http.get("*/v1/conhecimento/canal/bases", () => HttpResponse.json({ itens: [] })),
      http.post("*/v1/conhecimento/canal/chaves", () => {
        chaves = [CHAVE];
        return HttpResponse.json({ ...CHAVE, segredo: "nmcc_teste" }, { status: 201 });
      }),
    );
    montar();
    expect(await screen.findByText(/Nenhuma chave gerada/)).toBeTruthy();
    expect(screen.getByText(/Nenhuma base chegou/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Gerar chave" }));
    fireEvent.change(screen.getByLabelText("Nome da chave"), { target: { value: "Claude" } });
    fireEvent.click(screen.getByRole("button", { name: "Gerar" }));
    const campo = await screen.findByLabelText<HTMLInputElement>("Chave do canal");
    expect(campo.value).toBe("nmcc_teste");
    expect(screen.getByText("Guarde agora; não aparece de novo.")).toBeTruthy();
    expect(await screen.findByRole("button", { name: "Revogar" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Fechar" }));
    expect(screen.queryByLabelText("Chave do canal")).toBeNull();
  });

  it("revoga com confirmação e lista as bases com o estado", async () => {
    let revogada = false;
    servidor.use(
      http.get("*/v1/conhecimento/canal/chaves", () => HttpResponse.json({ itens: [CHAVE] })),
      http.get("*/v1/conhecimento/canal/bases", () => HttpResponse.json({ itens: [BASE] })),
      http.delete("*/v1/conhecimento/canal/chaves/:id", () => {
        revogada = true;
        return new HttpResponse(null, { status: 204 });
      }),
    );
    vi.spyOn(window, "confirm").mockReturnValue(true);
    montar();
    expect(await screen.findByText("Honorários")).toBeTruthy();
    expect(screen.getByText("Falha")).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Revogar" }));
    await waitFor(() => expect(revogada).toBe(true));
  });

  it("mostra o erro quando a lista não abre", async () => {
    servidor.use(
      http.get("*/v1/conhecimento/canal/chaves", () => new HttpResponse(null, { status: 500 })),
      http.get("*/v1/conhecimento/canal/bases", () => new HttpResponse(null, { status: 500 })),
    );
    montar();
    expect(await screen.findByText(/Não foi possível ler as chaves/)).toBeTruthy();
    expect(screen.getByText(/Não foi possível ler as bases/)).toBeTruthy();
  });
});
