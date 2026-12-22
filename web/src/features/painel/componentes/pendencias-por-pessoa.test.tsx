import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ItemPendente, PendenciasDaEquipe } from "../api/pendencias-equipe";
import { PendenciasPorPessoa } from "./pendencias-por-pessoa";
import { SlotsProvider } from "./slots";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = (n: number) => `0199a1f0-0000-7000-8000-0000000000${String(n).padStart(2, "0")}`;
const PASTA = ID(40);

const item = (n: number, extra: Partial<ItemPendente> = {}): ItemPendente => ({
  tipo: "tarefa",
  id: ID(n),
  titulo: `Tarefa ${n}`,
  fatal: false,
  papel: "responsavel",
  destino: `/tarefas?aberto=${ID(n)}`,
  ...extra,
});

const documento = item(1, {
  tipo: "documento",
  id: PASTA,
  titulo: "Faltam RG, Comprovante de residência",
  clienteId: PASTA,
  clienteNome: "Maria Oliveira",
  papel: "advogado",
  destino: `/controladoria/${PASTA}?aba=barema`,
});
const fatal = item(2, {
  titulo: "Protocolar contestação",
  fatal: true,
  prazo: "2099-01-05T21:00:00Z",
});
const muitas = Array.from({ length: 7 }, (_, i) => item(10 + i));

const equipe: PendenciasDaEquipe = {
  pessoas: [
    {
      nome: "Sem responsável",
      total: 1,
      fatais: 0,
      itens: [item(30, { tipo: "pendencia" })],
    },
    {
      usuarioId: ID(20),
      nome: "Ana Souza",
      total: 2,
      fatais: 1,
      itens: [fatal, documento],
    },
    {
      usuarioId: ID(21),
      nome: "Bruno Lima",
      total: 7,
      fatais: 0,
      itens: muitas,
    },
    {
      usuarioId: ID(22),
      nome: "Carla Dias",
      total: 1,
      fatais: 0,
      itens: [item(31)],
    },
    {
      usuarioId: ID(23),
      nome: "Davi Rocha",
      total: 1,
      fatais: 0,
      itens: [item(32)],
    },
  ],
};

function montar(corpo: PendenciasDaEquipe, admin: boolean, abertos: string[] = []) {
  servidor.use(http.get("*/v1/painel/pendencias-equipe", () => HttpResponse.json(corpo)));
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <SlotsProvider slots={{ abrir: (d) => abertos.push(d) }}>
        <PendenciasPorPessoa admin={admin} hoje="2026-12-22" />
      </SlotsProvider>
    </QueryClientProvider>,
  );
}

const deQuem = (nome: string) =>
  within(screen.getByRole("listitem", { name: `Pendências de ${nome}` }));

describe("pendências por pessoa (spec 096)", () => {
  it("admin vê cada pessoa com o que fazer, 'Sem responsável' por último e as 3 primeiras abertas", async () => {
    montar(equipe, true);
    const grupos = await screen.findAllByRole("listitem", {
      name: /^Pendências de /,
    });
    expect(grupos.map((g) => g.getAttribute("aria-label"))).toEqual([
      "Pendências de Ana Souza",
      "Pendências de Bruno Lima",
      "Pendências de Carla Dias",
      "Pendências de Davi Rocha",
      "Pendências de Sem responsável",
    ]);
    const ana = deQuem("Ana Souza");
    expect(ana.getByText("1 fatal")).toBeTruthy();
    const link = ana.getByRole("link", {
      name: /Faltam RG, Comprovante de residência/,
    });
    expect(link.textContent).toContain("Pasta de Maria Oliveira");
    expect(link.textContent).toContain("como advogado(a)");
    expect(link.textContent).toContain("Documento");
    expect(ana.getByRole("link", { name: /Protocolar contestação/ }).textContent).toMatch(/vence/);
    expect(deQuem("Davi Rocha").getByRole("button").getAttribute("aria-expanded")).toBe("false");
    expect(deQuem("Sem responsável").getByText("Delegue na controladoria")).toBeTruthy();
    expect(screen.queryByText("Exemplo")).toBeNull();
  });

  it("mostra 5 por pessoa e 'Ver mais N' expande ali", async () => {
    montar(equipe, true);
    await screen.findAllByRole("listitem", { name: /^Pendências de / });
    const bruno = deQuem("Bruno Lima");
    expect(bruno.getAllByRole("link")).toHaveLength(5);
    fireEvent.click(bruno.getByRole("button", { name: "Ver mais 2" }));
    expect(bruno.getAllByRole("link")).toHaveLength(7);
  });

  it("atendente vê só 'Minhas pendências', sem o próprio nome", async () => {
    const minhas = equipe.pessoas[1];
    montar({ pessoas: minhas === undefined ? [] : [minhas] }, false);
    expect(await screen.findByRole("link", { name: /Faltam RG/ })).toBeTruthy();
    expect(screen.getByText("Minhas pendências")).toBeTruthy();
    expect(screen.queryByText("Ana Souza")).toBeNull();
    expect(screen.queryByRole("listitem", { name: /^Pendências de / })).toBeNull();
  });

  it("clique leva ao destino pelo router", async () => {
    const abertos: string[] = [];
    montar(equipe, true, abertos);
    fireEvent.click(await screen.findByRole("link", { name: /Faltam RG/ }));
    expect(abertos).toEqual([`/controladoria/${PASTA}?aba=barema`]);
  });

  it("escritório sem pendência mostra a prévia 'Exemplo', que não navega", async () => {
    montar({ pessoas: [] }, true);
    expect(await screen.findByText("Exemplo")).toBeTruthy();
    expect(screen.getByText(/Assim aparece quando a controladoria/)).toBeTruthy();
    const ex = within(screen.getByRole("group", { name: "Exemplo de pendências" }));
    expect(ex.getByText("Ana Souza")).toBeTruthy();
    expect(ex.getByText("Faltam CTPS, Extrato do FGTS")).toBeTruthy();
    expect(ex.getByText("Protocolar contestação")).toBeTruthy();
    expect(ex.queryAllByRole("link")).toHaveLength(0);
  });
});
