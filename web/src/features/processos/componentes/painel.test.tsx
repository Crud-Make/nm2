import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { useState } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { BuscaDeProcessos } from "../busca";
import { criarHandlersDeProcessos } from "../mocks/handlers";
import type { OrigemDaManifestacao } from "./prazos-e-audiencias";
import { TelaDeProcessos } from "./tela-de-processos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  manifestar.mockClear();
});
afterAll(() => servidor.close());
const manifestar = vi.fn<(origem: OrigemDaManifestacao) => void>();

function Tela({ inicial }: { inicial: BuscaDeProcessos }) {
  const [busca, setBusca] = useState(inicial);
  return (
    <TelaDeProcessos
      busca={busca}
      aoNavegar={setBusca}
      movimentacoes={<p>Lista de movimentações</p>}
      emails={<p>E-mails conectados</p>}
      aoManifestar={manifestar}
    />
  );
}

function montar(inicial: BuscaDeProcessos = {}, antes: RequestHandler[] = []) {
  servidor.use(...antes, ...criarHandlersDeProcessos());
  const cliente = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={cliente}>
      <Tela inicial={inicial} />
    </QueryClientProvider>,
  );
}

describe("painel de processos", () => {
  it("abre no Painel, com o trilho do NM ONE", async () => {
    montar();
    expect(screen.getByRole("button", { name: "Painel", pressed: true })).toBeTruthy();
    expect(await screen.findByRole("button", { name: /Chegaram hoje\s*2/ })).toBeTruthy();
    expect(screen.getAllByText("ainda não disponível").length).toBeGreaterThan(0);
    expect(within(screen.getByRole("group", { name: "Em produção" })).getByText("2")).toBeTruthy();
  });

  it("a aba Processos continua com a lista e a ficha", async () => {
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Processos" }));
    expect(await screen.findByRole("heading", { name: "Processos" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Cadastrar processo" })).toBeTruthy();
  });

  it("trocar o período pede os números daquele período", async () => {
    montar();
    expect(await screen.findByText("Movimentações por dia")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Hoje" }));
    expect(await screen.findByText("Nenhuma movimentação no período")).toBeTruthy();
  });

  it("só os indicadores clicáveis abrem a lista, com o filtro do NM ONE", async () => {
    montar();
    expect(await screen.findByRole("button", { name: /Chegaram hoje/ })).toBeTruthy();
    fireEvent.click(screen.getByText("Últimos 7 dias"));
    expect(screen.queryByText("Lista de movimentações")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: /Esperando alguém/ }));
    expect(await screen.findByText("Mostrando as que ainda não foram lidas")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Painel" }));
    fireEvent.click(await screen.findByRole("button", { name: /^A conferir/ }));
    expect(screen.getByText("Mostrando as que ainda não foram lidas")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Painel" }));
    fireEvent.click(await screen.findByRole("button", { name: /Prazos vencidos/ }));
    expect(screen.getByText("Mostrando as que têm prazo")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Painel" }));
    fireEvent.click(await screen.findByRole("button", { name: /Chegaram hoje/ }));
    expect(screen.getByText("Todas as movimentações")).toBeTruthy();
  });

  it("Prazos e audiências lista os prazos e começa a manifestação pela movimentação", async () => {
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Prazos e audiências" }));
    expect(await screen.findByText("Prazos em aberto")).toBeTruthy();
    fireEvent.click(screen.getAllByRole("button", { name: "Começar a manifestação" })[0]!);
    expect(manifestar).toHaveBeenCalledWith(
      expect.objectContaining({ movimentacao: expect.any(String), processo: expect.any(String) }),
    );
    expect(screen.getByText("de 8 em andamento no escritório")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Abrir o processo" }));
    expect(await screen.findByRole("heading", { name: "Processos" })).toBeTruthy();
  });

  it("Movimentações novas abre a aba sem filtro", async () => {
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Prazos e audiências" }));
    fireEvent.click(await screen.findByRole("button", { name: /Movimentações novas/ }));
    expect(screen.getByText("Todas as movimentações")).toBeTruthy();
  });

  it("erro do painel diz o que houve e oferece tentar de novo", async () => {
    montar({}, [
      http.get("*/v1/processos/painel", () =>
        HttpResponse.json({ status: 500, title: "falhou" }, { status: 500 }),
      ),
    ]);
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível carregar o painel",
    );
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
