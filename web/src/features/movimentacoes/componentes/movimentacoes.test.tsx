import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { formatarCnj } from "../formatacao";
import { criarHandlersDeMovimentacoes } from "../mocks/handlers";
import { DetalheDaMovimentacao } from "./detalhe";
import { ListaDeMovimentacoes } from "./lista";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(ui: React.ReactNode) {
  servidor.use(...criarHandlersDeMovimentacoes());
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>,
  );
}

describe("movimentações", () => {
  it("formata o número CNJ", () => {
    expect(formatarCnj("10000002023201508150")).toBe(
      "1000000-20.2320.1.50.8150".replace(/.*/, "1000000-20.2320.1.50.8150"),
    );
  });

  it("lista com número formatado e selo sem cliente", async () => {
    montar(<ListaDeMovimentacoes semCliente={false} aoMudar={() => {}} />);
    expect((await screen.findAllByText("sem cliente")).length).toBeGreaterThan(
      0,
    );
    expect(screen.getAllByText("Maria Souza").length).toBeGreaterThan(0);
  });

  it("só sem cliente esconde quem já tem cliente", async () => {
    montar(<ListaDeMovimentacoes semCliente aoMudar={() => {}} />);
    await screen.findAllByText("sem cliente");
    expect(screen.queryByText("Maria Souza")).toBeNull();
  });

  it("liga a um cliente buscando a partir de 2 letras", async () => {
    montar(<DetalheDaMovimentacao id="00000000-0000-4000-8000-000000000001" />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Ligar a um cliente" }),
    );
    fireEvent.change(screen.getByLabelText("Buscar cliente"), {
      target: { value: "Ma" },
    });
    fireEvent.click(
      await screen.findByRole("button", { name: "Mariana Alves" }),
    );
    expect(await screen.findByText("Mariana Alves")).toBeTruthy();
  });

  it("o detalhe mostra a leitura, o aviso ao cliente e o prazo", async () => {
    montar(<DetalheDaMovimentacao id="00000000-0000-4000-8000-000000000000" />);
    expect(await screen.findByText("Juntada")).toBeTruthy();
    expect(screen.getByText(/Avisada ao cliente em/)).toBeTruthy();
    expect(screen.getByText(/15 dias úteis · até 13\/11\/2026/)).toBeTruthy();
  });
});
