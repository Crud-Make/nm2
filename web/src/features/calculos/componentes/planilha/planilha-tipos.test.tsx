import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { catalogoDosTipos } from "./dados-de-teste-tipos";
import { PlanilhaDeCalculo } from "./planilha-de-calculo";
import { calculoDeAlimentos } from "./resultado-de-teste-alimentos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const corpos: unknown[] = [];

function montar(resposta?: () => Response, tipoInicial: string | null = null) {
  corpos.length = 0;
  servidor.use(
    http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogoDosTipos)),
    http.get("*/v1/calculos", () => HttpResponse.json({ itens: [] })),
    http.post("*/v1/calculos", async ({ request }) => {
      corpos.push(await request.json());
      return resposta?.() ?? HttpResponse.json(calculoDeAlimentos, { status: 201 });
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PlanilhaDeCalculo tipoInicial={tipoInicial} />
    </QueryClientProvider>,
  );
}

const digitar = (rotulo: RegExp, valor: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value: valor } });
const calcular = () => fireEvent.click(screen.getByRole("button", { name: "Calcular" }));

function preencherAlimentos() {
  digitar(/^Ajuizamento do cumprimento/, "15122026");
  digitar(/^Primeira prestação/, "012025");
  digitar(/^Última prestação/, "122026");
}

describe("PlanilhaDeCalculo, seletor do tipo", () => {
  it("agrupa por área, abre no primeiro que calcula e desabilita o que não calcula", async () => {
    montar();
    const seletor = await screen.findByLabelText<HTMLSelectElement>("Tipo de cálculo");
    expect(seletor.value).toBe("alimentos_atrasados");
    const dosimetria = screen.getByRole<HTMLOptionElement>("option", {
      name: "Dosimetria da pena — ainda não calcula pela tela",
    });
    expect(dosimetria.disabled).toBe(true);
    expect(within(seletor).getByRole("group", { name: "Família" })).toBeTruthy();
    expect(screen.getByRole("option", { name: "Atualização de débito judicial" })).toBeTruthy();
    fireEvent.change(seletor, { target: { value: "civel_atualizacao" } });
    expect(screen.getByText("em conferência")).toBeTruthy();
    expect(screen.getByLabelText(/^Início dos juros \(linha 1\)/)).toBeTruthy();
    expect(screen.getByLabelText<HTMLInputElement>(/^Descrição \(linha 1\)/).value).toBe(
      "Dano material",
    );
  });

  it("abre no tipo pedido pela aba da área", async () => {
    montar(undefined, "civel_atualizacao");
    expect((await screen.findByLabelText<HTMLSelectElement>("Tipo de cálculo")).value).toBe(
      "civel_atualizacao",
    );
  });
});

describe("PlanilhaDeCalculo, alimentos", () => {
  it("a modalidade troca os campos e só o que aparece vai ao servidor", async () => {
    montar();
    await screen.findByRole("heading", { name: "Pensão fixada" });
    expect(screen.queryByLabelText(/^Percentual/)).toBeNull();
    expect(screen.queryByText("Rendimentos mês a mês")).toBeNull();
    digitar(/^Valor da pensão/, "50000");
    digitar(/^Modalidade/, "percentual_rendimentos");
    expect(screen.queryByLabelText(/^Valor da pensão/)).toBeNull();
    expect(screen.getByText("Tema 192")).toBeTruthy();
    expect(screen.getByLabelText<HTMLInputElement>(/^Incide sobre o 13º/).checked).toBe(true);
    digitar(/^Percentual/, "30");
    preencherAlimentos();
    fireEvent.click(screen.getAllByRole("button", { name: "Adicionar linha" })[0] as HTMLElement);
    digitar(/^Mês \(linha 1\)/, "012025");
    digitar(/^Rendimento \(R\$\) \(linha 1\)/, "300000");
    calcular();
    await screen.findByText("Total a executar");
    expect(corpos[0]).toMatchObject({
      tipo: "alimentos_atrasados",
      formulario: {
        modalidade: "percentual_rendimentos",
        percentual: "30",
        diaVencimento: 10,
        inicio: "2025-01",
        ajuizamento: "2026-12-15",
        incideDecimoTerceiro: true,
        rendimentos: [{ mes: "2025-01", valor: "3000.00" }],
      },
    });
    expect(corpos[0]).not.toHaveProperty("formulario.valor");
  });

  it("lista de pagamentos: a condição vale por linha", async () => {
    montar();
    await screen.findByRole("heading", { name: "Pensão fixada" });
    digitar(/^Valor da pensão/, "50000");
    preencherAlimentos();
    const adicionar = screen.getByRole("button", { name: "Adicionar linha" });
    fireEvent.click(adicionar);
    fireEvent.click(adicionar);
    expect(screen.getByText("(2 de 600)")).toBeTruthy();
    digitar(/^Data \(linha 1\)/, "10022025");
    digitar(/^Valor pago \(R\$\) \(linha 1\)/, "25000");
    fireEvent.click(screen.getByLabelText("Indicou a prestação (linha 1)"));
    digitar(/^Prestação indicada \(linha 1\)/, "012025");
    expect(screen.queryByLabelText(/^Prestação indicada \(linha 2\)/)).toBeNull();
    digitar(/^Data \(linha 2\)/, "10032025");
    digitar(/^Valor pago \(R\$\) \(linha 2\)/, "10000");
    calcular();
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({
      formulario: {
        valor: "500.00",
        pagamentos: [
          { data: "2025-02-10", valor: "250.00", indicada: true, prestacao: "2025-01" },
          { data: "2025-03-10", valor: "100.00", indicada: false },
        ],
      },
    });
    expect(corpos[0]).not.toHaveProperty("formulario.pagamentos.1.prestacao");
  });
});

describe("PlanilhaDeCalculo, cível", () => {
  it("campo vazio da linha é marcado ali e nada vai ao servidor", async () => {
    montar(undefined, "civel_atualizacao");
    await screen.findByRole("heading", { name: "Parcelas e lançamentos" });
    digitar(/^Data final do cálculo/, "31122026");
    calcular();
    const campo = screen.getByLabelText(/^Valor \(R\$\) \(linha 1\)/);
    const erro = document.getElementById(campo.getAttribute("aria-describedby") ?? "");
    expect(erro?.textContent).toBe("Preencha este campo.");
    expect(screen.getByText("Confira os campos marcados.")).toBeTruthy();
    expect(corpos).toHaveLength(0);
  });

  it("422 do servidor numa linha aparece embaixo do campo daquela linha", async () => {
    const problema = {
      status: 422,
      title: "inválido",
      campo: "parcelas[1].inicioJuros",
      motivo: "O início dos juros é anterior à data-base.",
    };
    montar(() => HttpResponse.json(problema, { status: 422 }), "civel_atualizacao");
    await screen.findByRole("heading", { name: "Parcelas e lançamentos" });
    digitar(/^Data final do cálculo/, "31122026");
    fireEvent.click(screen.getAllByRole("button", { name: "Adicionar linha" })[0] as HTMLElement);
    for (const n of [1, 2]) {
      digitar(new RegExp(`^Descrição \\(linha ${n}\\)`), "Dano moral");
      digitar(new RegExp(`^Valor \\(R\\$\\) \\(linha ${n}\\)`), "1000000");
      digitar(new RegExp(`^Data-base \\(linha ${n}\\)`), "01102024");
    }
    digitar(/^Início dos juros \(linha 2\)/, "01092024");
    calcular();
    const erro = await screen.findByText("O início dos juros é anterior à data-base.");
    expect(
      screen.getByLabelText(/^Início dos juros \(linha 2\)/).getAttribute("aria-describedby"),
    ).toBe(erro.id);
    expect(
      screen.getByLabelText(/^Início dos juros \(linha 1\)/).getAttribute("aria-invalid"),
    ).toBe("false");
  });

  it("a intimação só aparece com a multa do art. 523 marcada", async () => {
    montar(undefined, "civel_atualizacao");
    await screen.findByRole("heading", { name: "Critérios" });
    expect(screen.queryByLabelText(/^Intimação para pagar/)).toBeNull();
    fireEvent.click(screen.getByLabelText("Multa e honorários do art. 523"));
    expect(screen.getByLabelText(/^Intimação para pagar/)).toBeTruthy();
    expect(screen.getByLabelText<HTMLInputElement>(/^Honorários/).value).toBe("10");
  });
});

describe("PlanilhaDeCalculo, resultado com várias tabelas", () => {
  it("mostra uma tabela por rito, números à direita e em formato brasileiro", async () => {
    montar();
    await screen.findByRole("heading", { name: "Pensão fixada" });
    digitar(/^Valor da pensão/, "50000");
    preencherAlimentos();
    calcular();
    expect(await screen.findByText("R$ 4.321,09")).toBeTruthy();
    const prisao = screen.getByRole("heading", { name: "Prestações — rito da prisão" });
    const penhora = screen.getByRole("heading", { name: "Prestações — rito da penhora" });
    const tabelaDaPrisao = within(prisao.closest("section") ?? document.body);
    expect(tabelaDaPrisao.getAllByRole("row")).toHaveLength(5);
    const celula = tabelaDaPrisao.getByText("R$ 1.509,35");
    expect(celula.className).toContain("text-right");
    expect(celula.closest("table")?.className).toContain("tabular-nums");
    expect(tabelaDaPrisao.getByText("10/10/2026").className).not.toContain("text-right");
    const tabelaDaPenhora = within(penhora.closest("section") ?? document.body);
    expect(tabelaDaPenhora.getByText("prescrita").closest("tr")?.dataset.marca).toBe("prescrita");
    expect(tabelaDaPenhora.getAllByText("1,25%").length).toBe(2);
    expect(screen.getByText("33,33%")).toBeTruthy();
    expect(screen.getByText("Uma prestação prescrita ficou fora do total.")).toBeTruthy();
  });
});
