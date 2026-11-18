import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { RespostaRapida } from "../api/respostas";
import { criarHandlersDeRespostasRapidas } from "../mocks/handlers";
import { TelaDeRespostasRapidas } from "./tela-de-respostas-rapidas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function resposta(titulo: string, atalho: string, compartilhada: boolean): RespostaRapida {
  return {
    id: crypto.randomUUID(),
    titulo,
    texto: `Texto de ${titulo}`,
    atalho,
    compartilhada,
    criadaEm: "2026-11-18T12:00:00Z",
    atualizadaEm: "2026-11-18T12:00:00Z",
  };
}

const escritorio = resposta("Endereço do escritório", "end", true);
const pessoal = resposta("Minha despedida", "tchau", false);

function montar(
  gestor: boolean,
  respostas = [escritorio, pessoal],
  ...extras: Parameters<typeof servidor.use>
) {
  servidor.use(...criarHandlersDeRespostasRapidas({ respostas }));
  servidor.use(...extras);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeRespostasRapidas gestor={gestor} />
    </QueryClientProvider>,
  );
}

function preencher(titulo: string, atalho: string, texto: string) {
  fireEvent.change(screen.getByLabelText("Título"), { target: { value: titulo } });
  fireEvent.change(screen.getByLabelText("Atalho (opcional)"), { target: { value: atalho } });
  fireEvent.change(screen.getByLabelText("Texto"), { target: { value: texto } });
}

describe("tela de respostas rápidas", () => {
  it("atendente só mexe na pessoal e não escolhe a do escritório", async () => {
    montar(false);
    const itens = await screen.findAllByRole("listitem");
    expect(within(itens[0] ?? document.body).queryByRole("button", { name: "Editar" })).toBeNull();
    expect(within(itens[1] ?? document.body).getByRole("button", { name: "Editar" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Nova resposta" }));
    expect(screen.queryByLabelText(/Do escritório/)).toBeNull();
  });

  it("criar manda a chave de idempotência e a nova aparece na lista", async () => {
    const chaves: (string | null)[] = [];
    montar(
      true,
      [],
      http.post("*/v1/respostas-rapidas", ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        return undefined;
      }),
    );
    expect(await screen.findByText("Nenhuma resposta rápida")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Nova resposta" }));
    preencher("  Documentos pedidos ", "docs", "Olá {{primeiro_nome}}");
    fireEvent.click(screen.getByLabelText(/Do escritório/));
    fireEvent.click(screen.getByRole("button", { name: "Salvar resposta" }));
    expect(await screen.findByText("Documentos pedidos")).toBeTruthy();
    expect(screen.getByText("Do escritório")).toBeTruthy();
    expect(chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("atalho repetido mostra o 409 e mantém o formulário", async () => {
    montar(false);
    fireEvent.click(await screen.findByRole("button", { name: "Nova resposta" }));
    preencher("Outra", "END", "x");
    fireEvent.click(screen.getByRole("button", { name: "Salvar resposta" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Esse atalho já existe");
  });

  it("editar sem mudar nada não chama a API", async () => {
    montar(false);
    fireEvent.click(await screen.findByRole("button", { name: "Editar" }));
    fireEvent.click(screen.getByRole("button", { name: "Salvar resposta" }));
    expect(screen.getByRole("alert").textContent).toBe("Nada mudou nesta resposta.");
  });

  it("editar e apagar refletem na lista", async () => {
    montar(false);
    fireEvent.click(await screen.findByRole("button", { name: "Editar" }));
    fireEvent.change(screen.getByLabelText("Título"), { target: { value: "Até logo" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar resposta" }));
    expect(await screen.findByText("Até logo")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apagar" }));
    fireEvent.click(screen.getByRole("button", { name: "Apagar resposta" }));
    await waitFor(() => expect(screen.queryByText("Até logo")).toBeNull());
  });

  it("erro ao ler mostra o aviso com Tentar de novo", async () => {
    montar(
      false,
      [],
      http.get("*/v1/respostas-rapidas", () => HttpResponse.error()),
    );
    expect(await screen.findByText("Não foi possível ler as respostas rápidas.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
