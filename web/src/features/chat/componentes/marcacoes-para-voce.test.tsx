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

import type { Marcacao } from "../api/mencoes";
import { validarBuscaDoChat } from "../busca";
import { MarcacoesParaVoce } from "./marcacoes-para-voce";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const NA_PASTA: Marcacao = {
  mensagemId: "0193a5c0-0000-7000-8000-000000000101",
  conversaId: "0193a5c0-0000-7000-8000-000000000011",
  conversa: "José da Silva",
  clienteId: "0193a5c0-0000-7000-8000-000000000201",
  autor: { id: "0193a5c0-0000-7000-8000-000000000002", nome: "Thiago Nunes" },
  trecho: "@ana precisa do laudo até sexta",
  criadaEm: new Date().toISOString(),
};

function montar(aoAbrir: (m: Marcacao) => void) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <MarcacoesParaVoce aoAbrir={aoAbrir} />
    </QueryClientProvider>,
  );
}

describe("Marcações para você", () => {
  it("lista quem marcou, onde e o trecho; o clique devolve a marcação", async () => {
    servidor.use(
      http.get("*/v1/chat/mencoes", () =>
        HttpResponse.json({ total: 1, itens: [NA_PASTA] }),
      ),
    );
    const aoAbrir = vi.fn();
    montar(aoAbrir);
    expect(
      await screen.findByText("@ana precisa do laudo até sexta"),
    ).toBeTruthy();
    expect(screen.getByText("Thiago Nunes")).toBeTruthy();
    expect(screen.getByText("José da Silva")).toBeTruthy();
    expect(screen.getByText("(1)")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /te marcou em/ }));
    expect(aoAbrir).toHaveBeenCalledWith(NA_PASTA);
  });

  it("sem marcação mostra o vazio", async () => {
    servidor.use(
      http.get("*/v1/chat/mencoes", () =>
        HttpResponse.json({ total: 0, itens: [] }),
      ),
    );
    montar(() => undefined);
    expect(
      await screen.findByText("Ninguém te marcou desde a última leitura."),
    ).toBeTruthy();
  });

  it("?conversa= só aceita uuid", () => {
    expect(validarBuscaDoChat({ conversa: NA_PASTA.conversaId })).toEqual({
      conversa: NA_PASTA.conversaId,
    });
    expect(validarBuscaDoChat({ conversa: "x" })).toEqual({});
  });
});
