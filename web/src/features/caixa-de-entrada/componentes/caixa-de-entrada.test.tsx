import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaCaixa } from "../mocks/handlers";
import type { FiltrosDaCaixa } from "../busca";
import { CaixaDeEntrada } from "./caixa-de-entrada";

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(filtros: FiltrosDaCaixa) {
  servidor.use(...criarHandlersDaCaixa({ eu }));
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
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

const nomesNaLista = () =>
  within(screen.getByRole("tabpanel"))
    .getAllByRole("button")
    .map((b) => b.querySelector("span[title]")?.textContent)
    // o nome é o primeiro texto com title da linha; o botão do menu não tem
    .filter((nome) => nome !== undefined);

describe("abas (spec 012, itens 1 a 5)", () => {
  it("Fila, Minhas, Automático e Todas, nessa ordem, com o número de cada uma", async () => {
    montar({ aba: "fila" });
    const abas = await screen.findAllByRole("tab");
    expect(
      abas.map((a) => a.textContent?.replace(/\d+ conversas$/, "")),
    ).toEqual(["Fila", "Minhas", "Automático", "Todas"]);
    await waitFor(() =>
      expect(abas.map((a) => a.textContent)).toEqual([
        "Fila2 conversas",
        "Minhas2 conversas",
        "Automático36 conversas",
        "Todas41 conversas",
      ]),
    );
    const [fila, minhas] = abas;
    expect(fila?.getAttribute("aria-selected")).toBe("true");
    // o âmbar só na Fila com alguém esperando
    expect(fila?.querySelector("[data-atencao]")).not.toBeNull();
    expect(minhas?.querySelector("[data-atencao]")).toBeNull();
    expect(screen.queryByText(/\bIA\b/)).toBeNull();
  });

  it("Fila: quem espera há mais tempo primeiro", async () => {
    montar({ aba: "fila" });
    await screen.findByText("Rafael Costa");
    expect(nomesNaLista()).toEqual(["Rafael Costa", "Maria Souza"]);
  });

  it("Minhas: só as assumidas por quem está logado", async () => {
    montar({ aba: "minhas" });
    await screen.findByText("Ana Beatriz Rocha");
    expect(nomesNaLista()).toEqual(["Ana Beatriz Rocha", "Helena Duarte"]);
  });

  it("Automático: só as que o atendimento automático está cuidando", async () => {
    montar({ aba: "automatico" });
    expect(await screen.findByText("João Pereira")).toBeTruthy();
    expect(screen.queryByText("Maria Souza")).toBeNull();
    expect(screen.queryByText("Ana Beatriz Rocha")).toBeNull();
  });
});

describe("CaixaDeEntrada", () => {
  it("aba Fila mostra só quem o automático passou, com o motivo", async () => {
    montar({ aba: "fila" });
    expect(
      await screen.findByText("Cliente pediu para falar com uma pessoa"),
    ).toBeTruthy();
    expect(screen.getByText("Cliente quer negociar honorários")).toBeTruthy();
    expect(screen.queryByText("João Pereira")).toBeNull();
  });

  it("assumir troca o botão por Devolver ao automático e abre a caixa de mensagem", async () => {
    montar({ aba: "fila", conversa: "c-maria" });
    const conversa = within(
      await screen.findByRole("region", { name: "Conversa com Maria Souza" }),
    );
    // o Assumir aparece no cabeçalho e no rodapé (spec 005, cenário 1)
    const [assumir] = await conversa.findAllByRole("button", {
      name: "Assumir",
    });
    fireEvent.click(assumir ?? document.body);
    expect(
      await conversa.findByRole("button", { name: "Devolver ao automático" }),
    ).toBeTruthy();
    expect(
      await conversa.findByRole("textbox", { name: "Mensagem" }),
    ).toBeTruthy();
  });

  it("conversa de outro atendente mostra quem assumiu, sem botão", async () => {
    montar({ aba: "todas", conversa: "c-carlos" });
    const conversa = within(
      await screen.findByRole("region", { name: /Conversa com/ }),
    );
    expect(await conversa.findByText("Dr. Paulo assumiu")).toBeTruthy();
    expect(conversa.queryByRole("button", { name: "Assumir" })).toBeNull();
  });

  // spec 012, item 6: aba desconhecida na URL abre a Fila com aviso
  it("aba inválida mostra o aviso; aba válida não", async () => {
    const { unmount } = montar({ aba: "fila", abaInvalida: 1 });
    const aviso = await screen.findByText(
      "A aba do link não existe; abrimos a Fila.",
    );
    expect(aviso.getAttribute("role")).toBe("status");
    unmount();
    montar({ aba: "fila" });
    await screen.findAllByRole("tab");
    expect(screen.queryByText(/A aba do link não existe/)).toBeNull();
  });
});
