import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { ConsultasDoCaco } from "./consultas-do-caco";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "0199a1f0-0000-7000-8000-0000000000c1";
const consulta = (ferramenta: string, resto: object) => ({
  criadaEm: "2026-12-30T12:00:00Z",
  ferramenta,
  resultado: "ok",
  itens: 1,
  fontes: [],
  ...resto,
});

async function linhasDaTabela(itens: object[]) {
  servidor.use(http.get("*/v1/agente-interno/consultas", () => HttpResponse.json({ itens })));
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ConsultasDoCaco />
    </QueryClientProvider>,
  );
  const tabela = await screen.findByRole("table", { name: "Consultas do Caco" });
  return within(tabela).getAllByRole("row").slice(1);
}

describe("ConsultasDoCaco", () => {
  it("abre de quem foi a consulta: a pasta do cliente, o processo ou a tarefa, no NM ou no ClickUp", async () => {
    const linhas = await linhasDaTabela([
      consulta("ver_historico_do_cliente", { alvo: { tipo: "cliente", id: ID } }),
      consulta("ver_processo", { alvo: { tipo: "processo", id: ID } }),
      consulta("ver_tarefa_clickup", { alvo: { tipo: "tarefa", id: ID } }),
      consulta("ver_tarefa_clickup", { alvo: { tipo: "tarefa", id: "86exemplo1" } }),
    ]);
    const links = linhas.map((l) => within(l).getByRole("link"));
    expect(
      links.map((a) => [a.textContent, a.getAttribute("href"), a.getAttribute("target")]),
    ).toEqual([
      ["Cliente", `/controladoria/${ID}`, null],
      ["Processo", `/processos?aberto=${ID}`, null],
      ["Tarefa", `/clicknm/tarefas/${ID}`, null],
      ["Tarefa", "https://app.clickup.com/t/86exemplo1", "_blank"],
    ]);
  });

  it("sem alvo não há link, e o tempo só aparece na consulta que o mediu", async () => {
    const linhas = await linhasDaTabela([
      consulta("buscar_jurisprudencia", { enviado: "atraso voo", durMs: 1200 }),
      consulta("ver_operacao", {}),
    ]);
    expect(screen.queryByRole("link")).toBeNull();
    const celulas = linhas.map((l) =>
      within(l)
        .getAllByRole("cell")
        .map((c) => c.textContent),
    );
    expect(celulas).toEqual([
      [
        "30/12/2026 09:00",
        "—",
        "buscar_jurisprudencia",
        "—",
        "Ok",
        "—",
        "1",
        "1,2 s",
        "—",
        "atraso voo",
      ],
      ["30/12/2026 09:00", "—", "ver_operacao", "—", "Ok", "—", "1", "—", "—", "—"],
    ]);
  });
});
