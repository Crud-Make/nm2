import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { TelaDeCalculos } from "../tela-de-calculos";
import { agruparCampos } from "./agrupar";
import { catalogoCriminal, prescricao } from "./dados-de-teste-criminal";
import { abrirMemoria, pdfDeTeste } from "./memoria-de-teste";
import { PlanilhaDeCalculo } from "./planilha-de-calculo";
import { calculoDaExecucao, calculoDaPrescricao } from "./resultado-de-teste-criminal";
import { LinhaDeStatus } from "./status-do-resultado";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const corpos: unknown[] = [];

function renderizar(no: ReactNode) {
  corpos.length = 0;
  servidor.use(
    http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogoCriminal)),
    http.get("*/v1/calculos", () => HttpResponse.json({ itens: [] })),
    pdfDeTeste,
    http.post("*/v1/calculos", async ({ request }) => {
      const corpo: unknown = await request.json();
      corpos.push(corpo);
      const ehPrescricao = JSON.stringify(corpo).includes("criminal_prescricao");
      return HttpResponse.json(ehPrescricao ? calculoDaPrescricao : calculoDaExecucao, {
        status: 201,
      });
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

const digitar = (rotulo: RegExp, valor: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value: valor } });
const marcar = (rotulo: RegExp) => fireEvent.click(screen.getByLabelText(rotulo));
const calcular = () => fireEvent.click(screen.getByRole("button", { name: "Calcular" }));
const adicionarEm = (lista: string) => {
  const titulo = screen.getByText(
    (_, el) => el?.tagName === "P" && el.textContent?.startsWith(lista) === true,
  );
  const bloco = titulo.parentElement;
  if (bloco === null) throw new Error(`sem bloco em ${lista}`);
  fireEvent.click(within(bloco).getByRole("button", { name: "Adicionar linha" }));
};

function preencherExecucao() {
  digitar(/^Início do cumprimento/, "15062026");
  digitar(/^Data de referência/, "20122026");
  digitar(/^Tipo penal \(artigo\) \(linha 1\)/, "CP 157, §2º");
  digitar(/^Data do fato \(linha 1\)/, "10062026");
  digitar(/^Pena, Anos \(linha 1\)/, "9");
  digitar(/^Pena, Meses \(linha 1\)/, "4");
  marcar(/^Violência ou grave ameaça \(linha 1\)/);
  adicionarEm("Detração (prisão provisória)");
  digitar(/^De \(linha 1\)/, "01012026");
  digitar(/^Até \(linha 1\)/, "10012026");
  adicionarEm("Faltas graves");
  digitar(/^Data da falta \(linha 1\)/, "01032028");
  marcar(/^Homologada \(linha 1\)/);
}

describe("Planilha, execução da pena", () => {
  it("pena em três campos numa linha, condenação com marcas, e o envio vai no formato do contrato", async () => {
    renderizar(<PlanilhaDeCalculo tipoInicial="criminal_execucao" />);
    expect((await screen.findByLabelText<HTMLSelectElement>("Tipo de cálculo")).value).toBe(
      "criminal_execucao",
    );
    const pena = screen.getByRole("group", { name: "Pena" });
    expect(pena.querySelector(".grid-cols-3")).not.toBeNull();
    expect(pena.querySelectorAll("input")).toHaveLength(3);
    preencherExecucao();
    calcular();
    const memoria = await abrirMemoria();
    expect(memoria.getByText("Execução da pena — exemplo")).toBeTruthy();
    expect(corpos[0]).toMatchObject({
      tipo: "criminal_execucao",
      formulario: {
        inicioCumprimento: "2026-06-15",
        modoContagem: "calendario",
        condenacoes: [
          {
            artigo: "CP 157, §2º",
            dataFato: "2026-06-10",
            penaAnos: 9,
            penaMeses: 4,
            natureza: "reclusao",
            reincidencia: "primario",
            violencia: true,
            hediondo: false,
          },
        ],
        detracoes: [{ inicio: "2026-01-01", fim: "2026-01-10" }],
        faltasGraves: [{ data: "2028-03-01", homologada: true }],
      },
    });
  });

  it("mostra datas em dd/mm/aaaa e prazos em dias", async () => {
    renderizar(<PlanilhaDeCalculo tipoInicial="criminal_execucao" />);
    await screen.findByLabelText("Tipo de cálculo");
    preencherExecucao();
    calcular();
    expect(await screen.findByText("3.405 dias")).toBeTruthy();
    const memoria = await abrirMemoria();
    expect(memoria.getAllByText("10/09/2035")).toHaveLength(2);
    expect(memoria.getByText("12/09/2028")).toBeTruthy();
    expect(memoria.getByText("1.106 dias")).toBeTruthy();
    expect(memoria.getByText(/requisitos subjetivos/i)).toBeTruthy();
    expect(memoria.getByText(/Em conferência/)).toBeTruthy();
  });
});

describe("Planilha, prescrição", () => {
  it("duas penas lado a lado, marcos em lista e a linha de situação no resumo", async () => {
    renderizar(<PlanilhaDeCalculo tipoInicial="criminal_prescricao" />);
    await screen.findByRole("heading", { name: "Crime e pena" });
    expect(screen.getByRole("group", { name: "Pena máxima cominada" })).toBeTruthy();
    expect(screen.getByRole("group", { name: "Pena aplicada" })).toBeTruthy();
    digitar(/^Data do fato/, "01022021");
    digitar(/^Pena máxima cominada, Anos/, "4");
    digitar(/^Pena aplicada, Anos/, "1");
    digitar(/^Pena aplicada, Meses/, "2");
    marcar(/^Menor de 21 anos/);
    adicionarEm("Marcos interruptivos");
    fireEvent.change(screen.getByLabelText(/^Marco \(linha 1\)/), {
      target: { value: "denuncia" },
    });
    digitar(/^Data \(linha 1\)/, "10032022");
    calcular();
    const resumo = await screen.findByRole("region", { name: "Resumo do cálculo" });
    const status = within(resumo).getByRole("status");
    expect(status.textContent).toBe("Situação: Consumada em 09/03/2024");
    expect(status.className).toContain("text-emerald-700");
    expect(screen.getByText("730 dias")).toBeTruthy();
    expect(corpos[0]).toMatchObject({
      tipo: "criminal_prescricao",
      formulario: {
        dataFato: "2021-02-01",
        penaMaximaAnos: 4,
        penaAplicadaAnos: 1,
        penaAplicadaMeses: 2,
        menor21: true,
        maior70: false,
        marcos: [{ marco: "denuncia", data: "2022-03-10" }],
      },
    });
  });

  it("não consumada fica em âmbar, com a próxima data no formato brasileiro", () => {
    render(
      <LinhaDeStatus
        item={{
          chave: "status",
          rotulo: "Situação",
          valor: "Não consumada; próxima data 2027-05-04",
          tipo: "texto",
        }}
      />,
    );
    const status = screen.getByRole("status");
    expect(status.textContent).toBe("Situação: Não consumada; próxima data 04/05/2027");
    expect(status.className).toContain("text-atencao");
  });
});

describe("agruparCampos", () => {
  it("junta anos, meses e dias em sequência e deixa o resto sozinho", () => {
    const grupo = prescricao.grupos[0];
    const pecas = agruparCampos(grupo?.campos ?? []);
    expect(pecas.map((p) => p.tipo)).toEqual(["campo", "pena", "pena", "campo", "campo"]);
    const soMeses = agruparCampos([
      { chave: "penaMeses", rotulo: "Meses", tipo: "inteiro", obrigatorio: false },
    ]);
    expect(soMeses.map((p) => p.tipo)).toEqual(["campo"]);
  });
});

describe("TelaDeCalculos, área Criminal", () => {
  it("cada conta abre a planilha no próprio tipo", async () => {
    renderizar(<TelaDeCalculos />);
    fireEvent.click(await screen.findByRole("tab", { name: "Criminal" }));
    const tipo = await screen.findByLabelText<HTMLSelectElement>("Tipo de cálculo");
    expect(tipo.value).toBe("criminal_execucao");
    fireEvent.change(tipo, { target: { value: "criminal_prescricao" } });
    expect(screen.getByLabelText<HTMLSelectElement>("Tipo de cálculo").value).toBe(
      "criminal_prescricao",
    );
  });
});
