import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { EntradaAutomacao } from "../api/automacoes";
import { handlersDoClickNM, PESSOA } from "../mocks/clicknm";
import { criarHandlersDeAutomacoes } from "../mocks/handlers";
import { TelaDeAutomacoes } from "./tela-de-automacoes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const muda = (rotulo: string | RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value } });

describe("Ação triar (spec 055-L1)", () => {
  it("mostra candidatos, critério, prioridade e prazo do catálogo e manda no corpo", async () => {
    const corpos: EntradaAutomacao[] = [];
    servidor.use(
      http.post("*/v1/automacoes", async ({ request }) => {
        const corpo = (await request.json()) as EntradaAutomacao;
        corpos.push(corpo);
        return HttpResponse.json({ ...corpo, id: crypto.randomUUID() });
      }),
      ...criarHandlersDeAutomacoes({ regras: [] }),
      ...handlersDoClickNM,
    );
    render(
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <TelaDeAutomacoes alvo="tarefa" />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
    await screen.findByRole("radio", { name: "Tarefa" });
    muda("Nome", "Triar o que chega");
    muda("Gatilho", "tarefa.criada");
    muda("Tipo da nova ação", "triar");
    fireEvent.click(screen.getByRole("button", { name: "Incluir ação" }));
    expect(screen.getByText("Candidatos da ação 1")).toBeTruthy();
    fireEvent.click(await screen.findByRole("checkbox", { name: "Pessoa de exemplo" }));
    muda("Critério da ação 1", "rodizio");
    muda("Prioridade da ação 1", "alta");
    muda("Prazo em dias úteis da ação 1", "3");
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]?.acoes).toEqual([
      {
        tipo: "triar",
        candidatos: [PESSOA],
        criterio: "rodizio",
        prioridade: "alta",
        prazoDiasUteis: 3,
      },
    ]);
  });

  it("recusa prazo 0 sem mandar a regra", async () => {
    const corpos: EntradaAutomacao[] = [];
    servidor.use(
      http.post("*/v1/automacoes", async ({ request }) => {
        corpos.push((await request.json()) as EntradaAutomacao);
        return HttpResponse.json({});
      }),
      ...criarHandlersDeAutomacoes({ regras: [] }),
      ...handlersDoClickNM,
    );
    render(
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <TelaDeAutomacoes alvo="tarefa" />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
    await screen.findByRole("radio", { name: "Tarefa" });
    muda("Nome", "Triar o que chega");
    muda("Gatilho", "tarefa.criada");
    muda("Tipo da nova ação", "triar");
    fireEvent.click(screen.getByRole("button", { name: "Incluir ação" }));
    fireEvent.click(await screen.findByRole("checkbox", { name: "Pessoa de exemplo" }));
    muda("Critério da ação 1", "rodizio");
    muda("Prazo em dias úteis da ação 1", "0");
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    // o campo de número barra o 0 (min 1) antes de salvar; a validação da regra repete a conta (validacao.ts)
    const prazo = screen.getByLabelText<HTMLInputElement>("Prazo em dias úteis da ação 1");
    expect(prazo.validity.rangeUnderflow).toBe(true);
    await new Promise((r) => setTimeout(r, 100));
    expect(corpos).toHaveLength(0);
  });
});
