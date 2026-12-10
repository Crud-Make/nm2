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
import { NUMEROS_WHATSAPP } from "../../mocks/numeros";
import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { CaixaDeEntrada } from "../caixa-de-entrada";

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const [NUMERO_1] = NUMEROS_WHATSAPP;
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// guarda os filtros como a URL guardaria: cada mudança se soma à anterior
let atuais: FiltrosDaCaixa = { aba: "fila" };
function espelhar(filtros: FiltrosDaCaixa) {
  atuais = filtros;
}

function CaixaComUrl({ inicial }: { inicial: FiltrosDaCaixa }) {
  const [filtros, setFiltros] = useState(inicial);
  useEffect(() => espelhar(filtros), [filtros]);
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

async function abrirEtiquetas() {
  fireEvent.click(await screen.findByRole("button", { name: /^Etiquetas/ }));
  return within(
    await screen.findByRole("group", { name: "Filtrar por etiquetas" }),
  );
}

describe("filtro por número (spec 012, itens 14 e 15)", () => {
  it("com 2 números aparece; escolher um tira o Instagram da lista", async () => {
    montar({ aba: "todas" });
    const seletor = await screen.findByRole("combobox", {
      name: "Número de WhatsApp",
    });
    expect(await lista().findByText("Rafael Costa")).toBeTruthy();
    fireEvent.change(seletor, { target: { value: NUMERO_1?.id } });
    expect(atuais.numero).toBe(NUMERO_1?.id);
    await waitFor(() => expect(lista().queryByText("Rafael Costa")).toBeNull());
    expect(lista().getByText("Maria Souza")).toBeTruthy();
  });

  it("com um número só, o filtro não aparece", async () => {
    const um = http.get("*/v1/whatsapp/numeros", () =>
      HttpResponse.json({ itens: NUMEROS_WHATSAPP.slice(0, 1) }),
    );
    montar({ aba: "todas" }, um);
    expect(await lista().findByText("Maria Souza")).toBeTruthy();
    expect(
      screen.queryByRole("combobox", { name: "Número de WhatsApp" }),
    ).toBeNull();
  });

  it("número desconectado com o filtro ligado aparece como Número removido", async () => {
    montar({ aba: "todas", numero: "0199a1f0-0000-7000-8000-0000000000ff" });
    const seletor = await screen.findByRole("combobox", {
      name: "Número de WhatsApp",
    });
    await waitFor(() =>
      expect(
        within(seletor).getByRole("option", { selected: true }).textContent,
      ).toBe("Número removido"),
    );
    fireEvent.change(seletor, { target: { value: "" } });
    expect(atuais.numero).toBeUndefined();
  });
});

describe("filtro por etiquetas (spec 012, itens 10, 11 e 18)", () => {
  it("oferece as em uso em ordem alfabética; o E/OU só aparece com 2 escolhidas", async () => {
    montar({ aba: "todas" });
    const painel = await abrirEtiquetas();
    const nomes = (await painel.findAllByRole("checkbox")).map(
      (c) => c.parentElement?.textContent,
    );
    expect(nomes).toEqual(["Consulta", "Despejo", "Trabalhista", "Urgente"]);
    fireEvent.click(painel.getByRole("checkbox", { name: "Urgente" }));
    expect(atuais.etiquetas).toEqual(["Urgente"]);
    expect(
      screen.queryByRole("group", { name: "Combinar etiquetas" }),
    ).toBeNull();
    fireEvent.click(painel.getByRole("checkbox", { name: "Trabalhista" }));
    const modo = within(
      screen.getByRole("group", { name: "Combinar etiquetas" }),
    );
    expect(
      modo
        .getByRole("button", { name: "Todas (E)" })
        .getAttribute("aria-pressed"),
    ).toBe("true");
  });

  it("E mostra quem tem todas; OU, quem tem pelo menos uma", async () => {
    montar({ aba: "todas", etiquetas: ["Trabalhista", "Urgente"] });
    expect(await lista().findByText("Maria Souza")).toBeTruthy();
    expect(lista().queryByText("João Pereira")).toBeNull();
    const painel = await abrirEtiquetas();
    expect(
      await painel.findByRole("checkbox", { name: "Trabalhista" }),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Qualquer uma (OU)" }));
    expect(atuais.modoEtiquetas).toBe("ou");
    expect(await lista().findByText("João Pereira")).toBeTruthy();
    expect(lista().getByText("Ana Beatriz Rocha")).toBeTruthy();
  });

  it("escritório sem etiqueta em uso: Nenhuma etiqueta ainda", async () => {
    const nenhuma = http.get("*/v1/etiquetas", () =>
      HttpResponse.json({ itens: [] }),
    );
    montar({ aba: "todas" }, nenhuma);
    const painel = await abrirEtiquetas();
    expect(await painel.findByText("Nenhuma etiqueta ainda")).toBeTruthy();
  });
});

describe("limpar filtros (spec 012, itens 16 e 19)", () => {
  it("desliga todos os auxiliares, mantém a aba e esvazia o campo de busca", async () => {
    montar({
      aba: "minhas",
      canal: "whatsapp",
      busca: "zzz",
      etiquetas: ["Urgente"],
    });
    expect(
      await lista().findByText("Nenhuma conversa com esses filtros"),
    ).toBeTruthy();
    const [daBarra] = screen.getAllByRole("button", { name: "Limpar filtros" });
    fireEvent.click(daBarra ?? document.body);
    expect(atuais).toMatchObject({
      aba: "minhas",
      canal: undefined,
      busca: undefined,
    });
    expect(atuais.etiquetas).toBeUndefined();
    const campo = screen.getByRole("searchbox", { name: "Buscar conversas" });
    expect((campo as HTMLInputElement).value).toBe("");
    expect(await lista().findByText("Ana Beatriz Rocha")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Limpar filtros" })).toBeNull();
  });

  it("sem filtro ligado, a barra não mostra Limpar filtros", async () => {
    montar({ aba: "fila" });
    expect(await lista().findByText("Maria Souza")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Limpar filtros" })).toBeNull();
  });
});

describe("filtro Com consulta aberta (spec 021, cenário 12)", () => {
  it("liga o comConsulta e a lista fica só com quem tem consulta aberta", async () => {
    montar({ aba: "todas" });
    expect(await lista().findByText("Maria Souza")).toBeTruthy();
    const filtro = screen.getByRole("button", { name: "Com consulta aberta" });
    fireEvent.click(filtro);
    expect(atuais.comConsulta).toBe(1);
    expect(filtro.getAttribute("aria-pressed")).toBe("true");
    await waitFor(() => expect(lista().queryByText("Maria Souza")).toBeNull());
    expect(lista().getByText("João Pereira")).toBeTruthy();
  });

  it("os números das abas seguem o filtro", async () => {
    montar({ aba: "todas", comConsulta: 1 });
    const numeros = () =>
      screen.getAllByRole("tab").map((aba) => aba.textContent);
    await waitFor(() =>
      expect(numeros()).toEqual([
        "Fila0 conversas",
        "Minhas0 conversas",
        "Automático1 conversas",
        "Todas1 conversas",
      ]),
    );
  });

  it("Limpar filtros desliga o filtro de consulta", async () => {
    montar({ aba: "todas", comConsulta: 1 });
    expect(await lista().findByText("João Pereira")).toBeTruthy();
    const [daBarra] = screen.getAllByRole("button", { name: "Limpar filtros" });
    fireEvent.click(daBarra ?? document.body);
    expect(atuais.comConsulta).toBeUndefined();
    expect(await lista().findByText("Maria Souza")).toBeTruthy();
  });
});
