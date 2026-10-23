import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, expect, test } from "vitest";

import { VersaoDoSistema } from "./versao-do-sistema";

const servidor = setupServer();

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function responderVersao(resposta: () => Response) {
  servidor.use(http.get("*/version", resposta));
}

function renderizar() {
  // sem retry: o estado de erro aparece na primeira falha
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <VersaoDoSistema />
    </QueryClientProvider>,
  );
}

test("mostra carregando e depois o commit devolvido pela API", async () => {
  responderVersao(() => HttpResponse.text("a1b2c3d"));
  renderizar();

  expect(screen.getByText("Carregando a versão…")).toBeDefined();
  expect(await screen.findByText("a1b2c3d")).toBeDefined();
});

test("avisa quando a API responde sem versão", async () => {
  responderVersao(() => HttpResponse.text(""));
  renderizar();

  expect(await screen.findByText("A API respondeu, mas sem versão informada.")).toBeDefined();
});

test("mostra o erro quando a API falha", async () => {
  responderVersao(() => new HttpResponse(null, { status: 503 }));
  renderizar();

  expect((await screen.findByRole("alert")).textContent).toContain("Não foi possível consultar");
});
