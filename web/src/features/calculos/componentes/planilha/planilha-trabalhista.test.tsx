import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { mascaraDeMes, mesSeguinte } from "../../formatacao";
import { TelaDeCalculos } from "../tela-de-calculos";
import { itensDoGrupo } from "./blocos";
import { catalogoTrabalhista, trabalhista } from "./dados-de-teste-trabalhista";
import { PlanilhaDeCalculo } from "./planilha-de-calculo";
import { calculoTrabalhista } from "./resultado-de-teste-trabalhista";
import { valoresIniciais } from "./valores";
import { abrirMemoria, pdfDeTeste } from "./memoria-de-teste";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const corpos: unknown[] = [];

function renderizar(no: ReactNode) {
  corpos.length = 0;
  servidor.use(
    http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogoTrabalhista)),
    http.get("*/v1/calculos", () => HttpResponse.json({ itens: [] })),
    pdfDeTeste,
    http.post("*/v1/calculos", async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json(calculoTrabalhista, { status: 201 });
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

const digitar = (rotulo: RegExp, valor: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value: valor } });
const marcar = (rotulo: RegExp) => fireEvent.click(screen.getByLabelText(rotulo));
const escolher = (rotulo: RegExp, valor: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value: valor } });
const blocoDa = (lista: string) => {
  const titulo = screen.getByText(
    (_, el) => el?.tagName === "P" && el.textContent?.startsWith(lista) === true,
  );
  const bloco = titulo.parentElement;
  if (bloco === null) throw new Error(`sem bloco em ${lista}`);
  return bloco;
};
const adicionarEm = (lista: string) =>
  fireEvent.click(within(blocoDa(lista)).getByRole("button", { name: "Adicionar linha" }));
const digitarEm = (lista: string, rotulo: RegExp, valor: string) =>
  fireEvent.change(within(blocoDa(lista)).getByLabelText(rotulo), { target: { value: valor } });
const valorDe = (rotulo: RegExp) => screen.getByLabelText<HTMLInputElement>(rotulo).value;

// o exemplo de trabalhista.md §10, com três meses de horas extras
function preencherContrato() {
  digitar(/^Reclamante/, "Reclamante Exemplo");
  digitar(/^Reclamada/, "Reclamada Exemplo");
  digitar(/^Admissão/, "02052022");
  digitar(/^Último dia trabalhado/, "15032025");
  escolher(/^Modalidade da rescisão/, "sem_justa_causa");
  escolher(/^Aviso prévio/, "indenizado");
  digitar(/^Ajuizamento/, "10062025");
  digitar(/^Atualizar até/, "20122026");
  digitar(/^Salário base/, "300000");
  escolher(/^Jornada semanal/, "44");
}

describe("Início, área Trabalhista", () => {
  it("a aba Trabalhista abre a rescisão e verbas na planilha de cálculo", async () => {
    renderizar(<TelaDeCalculos />);
    fireEvent.click(await screen.findByRole("tab", { name: "Trabalhista" }));
    expect(
      await screen.findByRole("heading", { name: /Parâmetros do cálculo — Trabalhista/ }),
    ).toBeTruthy();
    expect(screen.getByRole("tab", { name: "Trabalhista" }).getAttribute("aria-selected")).toBe(
      "true",
    );
    expect(screen.getByText(/Rescisão e verbas/)).toBeTruthy();
  });
});

describe("Planilha, formulário trabalhista", () => {
  it("o bloco do pedido só aparece ligado e a competência seguinte vem pronta", async () => {
    renderizar(<PlanilhaDeCalculo tipoInicial="trabalhista_rescisao_e_verbas" />);
    await screen.findByRole("heading", { name: "Pedidos" });
    expect(screen.queryByText(/^Horas extras por competência/)).toBeNull();
    marcar(/^Horas extras/);
    adicionarEm("Horas extras por competência");
    digitar(/^Competência \(linha 1\)/, "2025-01");
    expect(valorDe(/^Competência \(linha 1\)/)).toBe("01/2025");
    adicionarEm("Horas extras por competência");
    adicionarEm("Horas extras por competência");
    expect(valorDe(/^Competência \(linha 2\)/)).toBe("02/2025");
    expect(valorDe(/^Competência \(linha 3\)/)).toBe("03/2025");
    const bloco = blocoDa("Horas extras por competência");
    expect(within(bloco).getByText("HE 50%: Horas no mês com adicional de 50%.")).toBeTruthy();
    expect(within(bloco).getAllByRole("button", { name: /^Remover linha/ })).toHaveLength(3);
    marcar(/^Horas extras/);
    expect(screen.queryByText(/^Horas extras por competência/)).toBeNull();
  });

  it("a rubrica do TRCT ocupa a linha inteira no celular e as férias ficam em cartão", async () => {
    renderizar(<PlanilhaDeCalculo tipoInicial="trabalhista_rescisao_e_verbas" />);
    await screen.findByRole("heading", { name: "Pedidos" });
    adicionarEm("Verbas já pagas no TRCT");
    const rubrica = screen.getByLabelText(/^Rubrica \(linha 1\)/);
    expect(rubrica.closest(".col-span-2")).not.toBeNull();
    adicionarEm("Férias por período aquisitivo");
    expect(screen.getByText("Linha 1")).toBeTruthy();
    expect(screen.getByLabelText(/^Gozadas \(linha 1\)/)).toBeTruthy();
  });

  it("envia o formulário no formato do contrato, sem o bloco desligado", async () => {
    renderizar(<PlanilhaDeCalculo tipoInicial="trabalhista_rescisao_e_verbas" />);
    await screen.findByRole("heading", { name: "Pedidos" });
    preencherContrato();
    marcar(/^Horas extras/);
    adicionarEm("Horas extras por competência");
    digitarEm("Horas extras por competência", /^Competência \(linha 1\)/, "012025");
    digitar(/^HE 50% \(linha 1\)/, "10");
    adicionarEm("Histórico salarial");
    digitarEm("Histórico salarial", /^Competência \(linha 1\)/, "05/2022");
    digitar(/^Salário \(R\$\) \(linha 1\)/, "300000");
    fireEvent.click(screen.getByRole("button", { name: "Calcular" }));
    expect(await screen.findByRole("region", { name: "Resumo do cálculo" })).toBeTruthy();
    expect(corpos[0]).toMatchObject({
      tipo: "trabalhista_rescisao_e_verbas",
      formulario: {
        dataAdmissao: "2022-05-02",
        modalidadeRescisao: "sem_justa_causa",
        salarioBase: "3000.00",
        pedidoHorasExtras: true,
        horasExtras: [{ mes: "2025-01", qtd50: "10" }],
        historicoSalarial: [{ mes: "2022-05", valor: "3000.00" }],
        honorarios: "10",
        pedidoDanosMorais: false,
      },
    });
    expect(JSON.stringify(corpos[0])).not.toContain("valorDanosMorais");
  });
});

describe("Planilha, resultado trabalhista", () => {
  it("avisos no topo e a Mensal rolando com a primeira coluna parada", async () => {
    renderizar(<PlanilhaDeCalculo tipoInicial="trabalhista_rescisao_e_verbas" />);
    await screen.findByRole("heading", { name: "Pedidos" });
    preencherContrato();
    fireEvent.click(screen.getByRole("button", { name: "Calcular" }));
    const memoria = await abrirMemoria();
    expect(memoria.getByText("Rescisão e verbas — exemplo")).toBeTruthy();
    const avisos = memoria.getByRole("list", { name: "Avisos do cálculo" });
    expect(within(avisos).getByText(/sem gabarito do PJe-Calc/)).toBeTruthy();
    const total = memoria.getByText("Total devido");
    expect(avisos.compareDocumentPosition(total) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    const mensal = memoria.getByRole("heading", { name: "Mensal" }).parentElement;
    const tabela = within(mensal ?? document.body).getByRole("table");
    expect(within(tabela).getAllByRole("columnheader")).toHaveLength(29);
    expect(tabela.parentElement?.className).toContain("overflow-auto");
    const competencia = within(tabela).getByText("jan/2025");
    expect(competencia.className).toContain("sticky");
    expect(within(tabela).getAllByText("R$ 204,60")[0]?.className).toContain("text-right");
    expect(memoria.getAllByText("R$ 14.588,00")).toHaveLength(2);
  });
});

describe("Formulário trabalhista, peças", () => {
  it("monta os blocos pelo campo que liga, só com o que vale agora", () => {
    const pedidos = trabalhista.grupos.find((g) => g.chave === "parametros")?.campos ?? [];
    const valores = { ...valoresIniciais(trabalhista), pedidoDanosMorais: true };
    const itens = itensDoGrupo(pedidos, valores);
    expect(itens.map((i) => i.tipo)).toEqual(["bloco", "bloco", "campo", "bloco"]);
    const danos = itens[3];
    expect(danos?.tipo === "bloco" ? danos.dentro.length : 0).toBe(2);
    const horas = itens[0];
    expect(horas?.tipo === "bloco" ? horas.dentro.length : -1).toBe(0);
  });

  it("o mês aceita aaaa-mm colado, o mês com um dígito e passa o ano", () => {
    expect(mascaraDeMes("2025-3")).toBe("03/2025");
    expect(mascaraDeMes("3/")).toBe("03/");
    expect(mascaraDeMes("032025")).toBe("03/2025");
    expect(mesSeguinte("12/2024")).toBe("01/2025");
    expect(mesSeguinte("13/2024")).toBeNull();
  });
});
