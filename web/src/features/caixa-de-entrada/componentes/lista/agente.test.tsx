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
import { useEffect, useState } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { FiltrosDaCaixa } from "../../busca";
import { AGENTE_LOCACAO, AGENTE_TRABALHISTA } from "../../mocks/agentes";
import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { CaixaDeEntrada } from "../caixa-de-entrada";

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

let atuais: FiltrosDaCaixa = { aba: "fila" };

function CaixaComUrl({ inicial }: { inicial: FiltrosDaCaixa }) {
  const [filtros, setFiltros] = useState(inicial);
  useEffect(() => {
    atuais = filtros;
  }, [filtros]);
  const aoMudar = (mudanca: Partial<FiltrosDaCaixa>) =>
    setFiltros((a) => ({ ...a, ...mudanca }));
  return (
    <CaixaDeEntrada
      filtros={filtros}
      euId={eu.id}
      euNome={eu.nome}
      admin={false}
      aoMudar={aoMudar}
    />
  );
}

function montar(
  inicial: FiltrosDaCaixa,
  ...extras: Parameters<typeof servidor.use>
) {
  servidor.use(...extras, ...criarHandlersDaCaixa({ eu }));
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <CaixaComUrl inicial={inicial} />
    </QueryClientProvider>,
  );
}

const lista = () => within(screen.getByRole("tabpanel"));
const linha = (nome: string) => lista().getByText(nome).closest("button");

describe("agente na conversa (spec 029, cenário 15)", () => {
  it("a linha mostra o agente criado; a do Atendimento automático não mostra nada", async () => {
    montar({ aba: "todas" });
    await lista().findByText("Maria Souza");
    expect(linha("Maria Souza")?.textContent).toContain("AgenteTrabalhista");
    expect(linha("Ana Beatriz Rocha")?.textContent).not.toContain("Agente");
  });

  it("o cabeçalho da conversa mostra o agente", async () => {
    montar({ aba: "todas", conversa: "c-joao" });
    const conversa = within(
      await screen.findByRole("region", { name: "Conversa com João Pereira" }),
    );
    expect(conversa.getByRole("banner").textContent).toContain("AgenteLocação");
  });
});

describe("filtro Agente (spec 029, cenário 15)", () => {
  it("lista só os criados não arquivados e filtra lista e contagem", async () => {
    montar({ aba: "todas" });
    const seletor = await screen.findByRole("combobox", { name: "Agente" });
    await waitFor(() =>
      expect(
        within(seletor)
          .getAllByRole("option")
          .map((o) => o.textContent),
      ).toEqual(["Todos os agentes", "Trabalhista", "Locação"]),
    );
    fireEvent.change(seletor, { target: { value: AGENTE_TRABALHISTA.id } });
    expect(atuais.agente).toBe(AGENTE_TRABALHISTA.id);
    await waitFor(() => expect(lista().queryByText("João Pereira")).toBeNull());
    expect(lista().getByText("Maria Souza")).toBeTruthy();
    await waitFor(() =>
      expect(screen.getAllByRole("tab").map((aba) => aba.textContent)).toEqual([
        "Fila1 conversas",
        "Minhas0 conversas",
        "Automático0 conversas",
        "Todas1 conversas",
      ]),
    );
  });

  it("Limpar filtros desliga o agente", async () => {
    montar({ aba: "todas", agente: AGENTE_LOCACAO.id });
    expect(await lista().findByText("João Pereira")).toBeTruthy();
    const [daBarra] = screen.getAllByRole("button", { name: "Limpar filtros" });
    fireEvent.click(daBarra ?? document.body);
    expect(atuais.agente).toBeUndefined();
    expect(await lista().findByText("Maria Souza")).toBeTruthy();
  });

  it("sem agente criado, o filtro não aparece", async () => {
    const nenhum = http.get("*/v1/agentes", () =>
      HttpResponse.json({ itens: [] }),
    );
    montar({ aba: "todas" }, nenhum);
    expect(await lista().findByText("Maria Souza")).toBeTruthy();
    expect(screen.queryByRole("combobox", { name: "Agente" })).toBeNull();
  });
});
