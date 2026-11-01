import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Tarefa } from "../rotulos";
import { tarefa } from "../teste/dados";
import { TelaDeTarefas } from "./tela-de-tarefas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID_OUTRA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";

function montar(aberto?: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeTarefas aberto={aberto} />
    </QueryClientProvider>,
  );
}

function lista(itens: Tarefa[], total = itens.length) {
  return http.get("*/v1/tarefas", () => HttpResponse.json({ itens, total }));
}

function cartao(nome: string) {
  return screen.getByRole("article", { name: nome });
}

describe("lista de tarefas", () => {
  it("sem tarefas mostra o vazio", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByText("Nenhuma tarefa")).toBeTruthy();
  });

  it("erro ao listar oferece tentar de novo e a lista volta", async () => {
    let falhas = 0;
    servidor.use(
      http.get("*/v1/tarefas", () => {
        falhas += 1;
        return falhas === 1
          ? new HttpResponse(null, { status: 500 })
          : HttpResponse.json({ itens: [tarefa()], total: 1 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Protocolar contestação")).toBeTruthy();
  });

  it("prazo fatal vem do servidor: só a marcada fica em destaque", async () => {
    servidor.use(
      lista([
        tarefa({ descricao: "Contestação fatal", fatal: true, prazo: "2026-11-02T18:00:00.000Z" }),
        tarefa({
          id: ID_OUTRA,
          descricao: "Peça sem pressa",
          fatal: false,
          prazo: "2026-11-02T18:00:00.000Z",
        }),
      ]),
    );
    montar();
    const fatal = await screen.findByRole("article", { name: "Contestação fatal" });
    expect(within(fatal).getByText(/Prazo fatal/)).toBeTruthy();
    expect(within(cartao("Peça sem pressa")).queryByText(/Prazo fatal/)).toBeNull();
  });

  it("tarefa sem responsável e sem vínculo continua na lista", async () => {
    servidor.use(
      lista([
        tarefa({
          descricao: "Tarefa órfã",
          responsavel: undefined,
          clienteId: undefined,
          processoId: undefined,
        }),
      ]),
    );
    montar();
    const artigo = await screen.findByRole("article", { name: "Tarefa órfã" });
    expect(within(artigo).getByText(/Sem responsável/)).toBeTruthy();
  });
});

describe("filtros da lista", () => {
  it("tarefa do agente mostra a origem e o motivo", async () => {
    servidor.use(
      lista([
        tarefa({
          descricao: "Falar do acordo",
          origem: "agente_tarefas",
          motivo: "Audiência de conciliação em 10 dias",
        }),
      ]),
    );
    montar();
    expect(
      await screen.findByText(/Criada pelo agente — Audiência de conciliação em 10 dias/),
    ).toBeTruthy();
  });

  it("filtros de minhas, status e prazo fatal vão para a API", async () => {
    const pedidos: URLSearchParams[] = [];
    servidor.use(
      http.get("*/v1/tarefas", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams);
        return HttpResponse.json({ itens: [tarefa()], total: 1 });
      }),
    );
    montar();
    await screen.findByText("Protocolar contestação");
    fireEvent.click(screen.getByRole("button", { name: "Minhas" }));
    await waitFor(() => expect(pedidos.some((q) => q.get("responsavel") === "eu")).toBe(true));
    fireEvent.click(screen.getByRole("button", { name: "Pendentes" }));
    await waitFor(() =>
      expect(
        pedidos.some((q) => q.get("status") === "pendente" && q.get("responsavel") === "eu"),
      ).toBe(true),
    );
    fireEvent.click(screen.getByRole("button", { name: "Prazo fatal" }));
    await waitFor(() => expect(pedidos.some((q) => q.get("fatal") === "true")).toBe(true));
  });

  it("a próxima página pede pagina=2", async () => {
    const pedidos: URLSearchParams[] = [];
    servidor.use(
      http.get("*/v1/tarefas", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams);
        return HttpResponse.json({ itens: [tarefa()], total: 60 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Próxima" }));
    await waitFor(() => expect(pedidos.some((q) => q.get("pagina") === "2")).toBe(true));
  });
});
