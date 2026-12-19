import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaAgenda } from "@/features/agenda/mocks";

import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { PainelDaConversa } from "./painel-da-conversa";

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(conversa: string) {
  servidor.use(...criarHandlersDaCaixa({ eu }), ...criarHandlersDaAgenda());
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDaConversa
        conversaId={conversa}
        euId={eu.id}
        euNome={eu.nome}
        admin={false}
        aoVoltar={() => {}}
      />
    </QueryClientProvider>,
  );
}

describe("nota interna", () => {
  it("salva e aparece no histórico com autor e o aviso de que o cliente não vê", async () => {
    montar("c-beatriz");
    fireEvent.click(
      await screen.findByRole("button", { name: "Nota interna" }),
    );
    fireEvent.change(screen.getByLabelText("Nota interna: o cliente não vê"), {
      target: { value: "Retornar amanhã cedo" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar nota" }));
    const lista = within(
      await screen.findByRole("list", { name: "Mensagens" }),
    );
    expect(await lista.findByText("Retornar amanhã cedo")).toBeTruthy();
    expect(lista.getByText("Nota interna: o cliente não vê")).toBeTruthy();
    expect(lista.getByText(/Ana Lima,/)).toBeTruthy();
  });

  it("Salvar fica desativado acima de 4096 caracteres", async () => {
    montar("c-beatriz");
    fireEvent.click(
      await screen.findByRole("button", { name: "Nota interna" }),
    );
    fireEvent.change(screen.getByLabelText("Nota interna: o cliente não vê"), {
      target: { value: "a".repeat(4097) },
    });
    expect(
      (screen.getByRole("button", { name: "Salvar nota" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(
      screen.queryByLabelText("Nota interna: o cliente não vê"),
    ).toBeNull();
  });
});

describe("cartão da passagem", () => {
  it("conversa que precisa de você mostra o motivo e Assumir e responder", async () => {
    montar("c-maria");
    const cartao = within(
      await screen.findByRole("region", { name: /Por que a conversa passou/ }),
    );
    expect(cartao.getByText("Cliente quer negociar honorários")).toBeTruthy();
    expect(
      cartao.getByRole("button", { name: "Assumir e responder" }),
    ).toBeTruthy();
  });

  it("conversa que a equipe já tem não mostra o cartão", async () => {
    montar("c-beatriz");
    await screen.findByRole("list", { name: "Mensagens" });
    expect(
      screen.queryByRole("region", { name: /Por que a conversa passou/ }),
    ).toBeNull();
  });
});
