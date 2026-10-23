import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaCaixa } from "../mocks/handlers";
import type { FiltrosDaCaixa } from "../busca";
import { CaixaDeEntrada } from "./caixa-de-entrada";

const eu = { id: "eu", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(filtros: FiltrosDaCaixa) {
  servidor.use(...criarHandlersDaCaixa({ eu }));
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <CaixaDeEntrada
        filtros={filtros}
        euId={eu.id}
        euNome={eu.nome}
        admin={false}
        aoMudar={() => {}}
      />
    </QueryClientProvider>,
  );
}

describe("CaixaDeEntrada", () => {
  it("aba Precisa de você mostra só quem o automático passou, com o motivo", async () => {
    montar({ aba: "precisa" });
    expect(await screen.findByText("Cliente pediu para falar com uma pessoa")).toBeTruthy();
    expect(screen.getByText("Cliente quer negociar honorários")).toBeTruthy();
    expect(screen.queryByText("João Pereira")).toBeNull();
  });

  it("assumir troca o botão por Devolver ao automático e abre a caixa de mensagem", async () => {
    montar({ aba: "precisa", conversa: "c-maria" });
    const conversa = within(
      await screen.findByRole("region", { name: "Conversa com Maria Souza" }),
    );
    // o Assumir aparece no cabeçalho e no rodapé (spec 005, cenário 1)
    const [assumir] = await conversa.findAllByRole("button", { name: "Assumir" });
    fireEvent.click(assumir ?? document.body);
    expect(await conversa.findByRole("button", { name: "Devolver ao automático" })).toBeTruthy();
    expect(await conversa.findByRole("textbox", { name: "Mensagem" })).toBeTruthy();
  });

  it("conversa de outro atendente mostra quem assumiu, sem botão", async () => {
    montar({ aba: "todas", conversa: "c-carlos" });
    const conversa = within(await screen.findByRole("region", { name: /Conversa com/ }));
    expect(await conversa.findByText("Dr. Paulo assumiu")).toBeTruthy();
    expect(conversa.queryByRole("button", { name: "Assumir" })).toBeNull();
  });
});
