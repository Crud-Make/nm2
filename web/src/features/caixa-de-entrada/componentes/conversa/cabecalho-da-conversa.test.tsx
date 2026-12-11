import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { CaixaDeEntrada } from "../caixa-de-entrada";

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

describe("cabeçalho da conversa", () => {
  it("leva aos atendimentos do agente nesta conversa (spec 024, cenário 3)", async () => {
    servidor.use(...criarHandlersDaCaixa({ eu }));
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    });
    render(
      <QueryClientProvider client={queryClient}>
        <CaixaDeEntrada
          filtros={{ aba: "todas", conversa: "c-maria" }}
          euId={eu.id}
          euNome={eu.nome}
          admin={false}
          aoMudar={() => {}}
        />
      </QueryClientProvider>,
    );
    const conversa = within(
      await screen.findByRole("region", { name: "Conversa com Maria Souza" }),
    );
    const link = conversa.getByRole("link", {
      name: "Ver atendimentos desta conversa",
    });
    expect(link.getAttribute("href")).toBe(
      "/agente?aba=atendimentos&conversa=c-maria",
    );
    expect(link.textContent).toBe("Atendimentos");
  });
});
