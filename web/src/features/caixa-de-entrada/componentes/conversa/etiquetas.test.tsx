import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { CaixaDeEntrada } from "../caixa-de-entrada";

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(...extras: Parameters<typeof servidor.use>) {
  servidor.use(...extras, ...criarHandlersDaCaixa({ eu }));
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
}

async function etiquetasDoCabecalho() {
  const conversa = within(
    await screen.findByRole("region", { name: "Conversa com Maria Souza" }),
  );
  return within(
    await conversa.findByRole("list", { name: "Etiquetas da conversa" }),
  );
}

function porPeloCampo(texto: string) {
  fireEvent.click(screen.getByRole("button", { name: "+ Etiqueta" }));
  const campo = screen.getByRole("textbox", { name: "Nova etiqueta" });
  fireEvent.change(campo, { target: { value: texto } });
  fireEvent.keyDown(campo, { key: "Enter" });
}

async function opcoesDoFiltro() {
  fireEvent.click(screen.getByRole("button", { name: /^Etiquetas/ }));
  const painel = within(
    await screen.findByRole("group", { name: "Filtrar por etiquetas" }),
  );
  await painel.findAllByRole("checkbox");
  return painel
    .getAllByRole("checkbox")
    .map((c) => c.parentElement?.textContent);
}

describe("etiquetas na conversa (spec 012, itens 8 a 10)", () => {
  it("tirar some do cabeçalho e do seletor do filtro", async () => {
    montar();
    const chips = await etiquetasDoCabecalho();
    expect(chips.getAllByRole("listitem").map((li) => li.textContent)).toEqual([
      "Trabalhista×",
      "Urgente×",
    ]);
    fireEvent.click(
      chips.getByRole("button", { name: "Tirar etiqueta Trabalhista" }),
    );
    await waitFor(() => expect(chips.queryByText("Trabalhista")).toBeNull());
    // a Beatriz ainda usa Trabalhista; o Urgente da Maria e do João continua
    expect(await opcoesDoFiltro()).toEqual([
      "Consulta",
      "Despejo",
      "Trabalhista",
      "Urgente",
    ]);
  });

  it("pôr pelo campo com Enter aparece no cabeçalho e no seletor", async () => {
    montar();
    const chips = await etiquetasDoCabecalho();
    porPeloCampo("  Família ");
    expect(await chips.findByText("Família")).toBeTruthy();
    await waitFor(async () =>
      expect(await opcoesDoFiltro()).toContain("Família"),
    );
  });

  it("repetida ignorando maiúsculas não entra de novo; vazia mostra o erro perto do campo", async () => {
    montar();
    const chips = await etiquetasDoCabecalho();
    porPeloCampo("urgente");
    expect(chips.getAllByRole("listitem")).toHaveLength(2);
    porPeloCampo("   ");
    expect(await screen.findByText("Escreva a etiqueta.")).toBeTruthy();
  });

  it("sugere as etiquetas em uso que a conversa ainda não tem", async () => {
    montar();
    const chips = await etiquetasDoCabecalho();
    fireEvent.click(screen.getByRole("button", { name: "+ Etiqueta" }));
    const sugestoes = within(
      await screen.findByRole("list", { name: "Etiquetas em uso" }),
    );
    expect(sugestoes.getAllByRole("button").map((b) => b.textContent)).toEqual([
      "Consulta",
      "Despejo",
    ]);
    fireEvent.click(sugestoes.getByRole("button", { name: "Consulta" }));
    expect(await chips.findByText("Consulta")).toBeTruthy();
  });

  it("falha ao salvar volta a lista anterior e avisa", async () => {
    const falha = http.put("*/v1/conversas/:id/etiquetas", () =>
      HttpResponse.json({ status: 500, title: "erro" }, { status: 500 }),
    );
    montar(falha);
    const chips = await etiquetasDoCabecalho();
    fireEvent.click(
      chips.getByRole("button", { name: "Tirar etiqueta Urgente" }),
    );
    expect(
      await screen.findByText(
        "Não foi possível salvar as etiquetas. Tente de novo.",
      ),
    ).toBeTruthy();
    expect(chips.getByText("Urgente")).toBeTruthy();
  });
});
