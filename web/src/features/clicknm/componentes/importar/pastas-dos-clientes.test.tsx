import { screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import type { Relatorio, Vinculos } from "../../api/importacoes";
import {
  BASE,
  RELATORIO,
  abrir,
  clicar,
  importacao,
  ligarServidor,
  lista,
  uma,
} from "../../teste/importacao";

const montar = ligarServidor();

const VINCULOS: Vinculos = {
  porRegra: { documento: 31, nomeTarefa: 12, nomeLista: 7, tarefaPai: 44, pastaCriada: 3 },
  anexosNaPasta: 210,
  anexosRetidos: 0,
  docsNaPasta: 9,
  docsSemCliente: 5,
  docsRetidos: 0,
  semCliente: [
    {
      idExterno: "t9",
      nome: "Tarefa de exemplo",
      motivo: "2 clientes com o mesmo nome",
      candidatos: 2,
    },
  ],
  semClienteTotal: 1200,
};
const FALHA_GRANDE = {
  tipo: "anexo",
  idExterno: "a9",
  nome: "video.mp4",
  motivo: "anexo acima de 100 MB",
  tarefaIdExterno: "86abc1",
  tamanho: 157_286_400,
};

async function abrirRelatorio(extra: Partial<Relatorio>) {
  const corpos: unknown[] = [];
  const concluida = importacao({ estado: "concluida", relatorio: { ...RELATORIO, ...extra } });
  montar([
    lista([concluida]),
    uma(concluida),
    http.post(`${BASE}/:id/retomar`, async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
    }),
  ]);
  await abrir();
  await clicar(/Workspace de exemplo/);
  const relatorio = within(await screen.findByRole("region", { name: "Relatório" }));
  const linha = (name: string) =>
    relatorio.getByRole("rowheader", { name }).parentElement?.textContent;
  return { relatorio, linha, corpos };
}

describe("importação ligada às pastas dos clientes (spec 100)", () => {
  it("o relatório mostra os vínculos, as tarefas sem cliente e o link do ClickUp", async () => {
    const { relatorio, linha, corpos } = await abrirRelatorio({
      falhas: [FALHA_GRANDE],
      falhasTotal: 1,
      vinculos: VINCULOS,
    });
    expect(linha("Ligadas pela tarefa pai")).toContain("44");
    expect(linha("Docs sem cliente")).toContain("5");
    relatorio.getByText("Tarefa de exemplo");
    relatorio.getByText("2 clientes com o mesmo nome");
    relatorio.getByText("(1200)");
    relatorio.getByText("e mais 1199");
    const link = relatorio.getByRole("link", { name: "Abrir no ClickUp" });
    expect(link.getAttribute("href")).toBe("https://app.clickup.com/t/86abc1");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toContain("noopener");
    relatorio.getByText("150,0 MB");
    await clicar("Trazer o que mudou");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ completa: false, indexarNoCaco: false }]);
  });
});

describe("retidos por espaço fechado (specs 100 e 102)", () => {
  const COMO_LEVAR = /desmarque Privado e use Trazer o que mudou/;

  it.each([
    [12, 0],
    [0, 4],
  ])("com %i anexos e %i Docs retidos, mostra os números e o que fazer", async (anexos, docs) => {
    const { relatorio, linha } = await abrirRelatorio({
      vinculos: { ...VINCULOS, anexosRetidos: anexos, docsRetidos: docs },
    });
    expect(linha("Anexos retidos por espaço fechado")).toMatch(new RegExp(`fechado${anexos}$`));
    expect(linha("Docs retidos por espaço fechado")).toMatch(new RegExp(`fechado${docs}$`));
    relatorio.getByText(COMO_LEVAR);
  });

  it("relatório antigo, sem os dois campos, mostra zero e nenhuma instrução", async () => {
    const { anexosRetidos: _a, docsRetidos: _d, ...antigo } = VINCULOS;
    // o tipo gerado exige os dois; o relatório já guardado no banco não os tem
    const { relatorio, linha } = await abrirRelatorio({ vinculos: antigo as Vinculos });
    expect(linha("Anexos retidos por espaço fechado")).toMatch(/fechado0$/);
    expect(linha("Docs retidos por espaço fechado")).toMatch(/fechado0$/);
    expect(relatorio.queryByText(COMO_LEVAR)).toBeNull();
  });
});

describe("Docs sem pasta (spec 102, cenário 18)", () => {
  const TITULO = { name: "Docs sem pasta" };

  it("lista o nome e o link de cada um, e conta os que passaram da lista", async () => {
    const url = "https://app.clickup.com/w1/v/dc/d1";
    const { relatorio } = await abrirRelatorio({
      vinculos: { ...VINCULOS, docsSemPasta: [{ nome: "Doc de exemplo", url }] },
    });
    const bloco = relatorio.getByRole("heading", TITULO).parentElement;
    if (bloco === null) throw new Error("sem o bloco dos Docs");
    const linha = within(within(bloco).getByRole("listitem"));
    linha.getByText("Doc de exemplo");
    expect(linha.getByRole("link", { name: "Abrir no ClickUp" }).getAttribute("href")).toBe(url);
    within(bloco).getByText("e mais 4");
  });

  it("relatório antigo, sem a lista, não mostra o bloco", async () => {
    const { relatorio, linha } = await abrirRelatorio({ vinculos: VINCULOS });
    expect(linha("Docs sem cliente")).toContain("5");
    expect(relatorio.queryByRole("heading", TITULO)).toBeNull();
  });
});
