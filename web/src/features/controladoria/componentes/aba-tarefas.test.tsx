import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Tarefa } from "../api/abas";
import { AbaTarefas } from "./aba-tarefas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const PASTA = "00000000-0000-4000-8000-000000000101";
const QUANDO = "2026-10-01T12:00:00Z";

const tarefa = (n: number, extra: Partial<Tarefa> = {}): Tarefa => ({
  id: `00000000-0000-4000-8000-${String(n).padStart(12, "0")}`,
  descricao: `Tarefa ${n}`,
  prioridade: "media",
  status: "pendente",
  precisaAjuda: false,
  fatal: false,
  origem: "pessoa",
  criadaEm: QUANDO,
  atualizadaEm: QUANDO,
  ...extra,
});

function montar(paginas: Record<string, { itens: Tarefa[]; total: number }>) {
  const pedidas: string[] = [];
  servidor.use(
    http.get("*/v1/tarefas", ({ request }) => {
      const url = new URL(request.url);
      expect(url.searchParams.get("clienteId")).toBe(PASTA);
      const pagina = url.searchParams.get("pagina") ?? "1";
      pedidas.push(pagina);
      return HttpResponse.json(paginas[pagina] ?? { itens: [], total: 0 });
    }),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <AbaTarefas pastaId={PASTA} />
    </QueryClientProvider>,
  );
  return pedidas;
}

describe("aba Tarefas da pasta (spec 096)", () => {
  it("lista as tarefas sem prazo, com a subtarefa sob a pai", async () => {
    montar({
      "1": {
        itens: [
          tarefa(1, { descricao: "Contrato de honorários" }),
          tarefa(2, { descricao: "Assinar", tarefaPaiId: tarefa(1).id }),
        ],
        total: 2,
      },
    });
    expect(await screen.findByText("Contrato de honorários")).toBeTruthy();
    expect(screen.getAllByText("Sem prazo")).toHaveLength(2);
    const sub = screen.getByRole("list", { name: "Subtarefas" });
    expect(sub.textContent).toContain("Assinar");
  });

  it("pede a página 2 ao carregar mais e para quando acaba", async () => {
    const pedidas = montar({
      "1": { itens: [tarefa(1)], total: 2 },
      "2": { itens: [tarefa(2)], total: 2 },
    });
    fireEvent.click(await screen.findByText("Carregar mais tarefas"));
    expect(await screen.findByText("Tarefa 2")).toBeTruthy();
    expect(pedidas).toEqual(["1", "2"]);
    expect(screen.queryByText("Carregar mais tarefas")).toBeNull();
    expect(screen.getByText("2 de 2 tarefas")).toBeTruthy();
  });

  it("mostra o estado vazio", async () => {
    montar({ "1": { itens: [], total: 0 } });
    expect(
      await screen.findByText("Nenhuma tarefa ligada a este cliente."),
    ).toBeTruthy();
    expect(
      screen.getByText(/aparecem aqui quando a importação identifica o cliente/),
    ).toBeTruthy();
  });

  it("o link aponta para o detalhe da tarefa no ClickNM", async () => {
    montar({ "1": { itens: [tarefa(7)], total: 1 } });
    const link = await screen.findByRole("link", { name: /Tarefa 7/ });
    expect(link.getAttribute("href")).toBe(`/clicknm/tarefas/${tarefa(7).id}`);
  });

  it("mostra o erro com Tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/tarefas", () =>
        HttpResponse.json({ title: "falhou" }, { status: 500 }),
      ),
    );
    render(
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <AbaTarefas pastaId={PASTA} />
      </QueryClientProvider>,
    );
    expect(await screen.findByText("Tentar de novo")).toBeTruthy();
  });
});
