import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitForElementToBeRemoved } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { useState } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { ContatoDaLista } from "../api/contatos";
import { criarHandlersDeContatos } from "../mocks/handlers";
import { TelaDeContatos } from "./tela-de-contatos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function contato(n: number, extra: Partial<ContatoDaLista> = {}): ContatoDaLista {
  return {
    id: `c${n}`,
    nome: `Cliente ${n}`,
    canal: "whatsapp",
    telefone: `55329000000${String(n).padStart(2, "0")}`,
    etiquetas: [],
    ultimaAtividade: "2026-11-01T12:00:00Z",
    conversaId: `conv${n}`,
    bloqueado: false,
    ...extra,
  };
}

function Tela({ aoAbrir }: { aoAbrir: (id: string) => void }) {
  const [busca, setBusca] = useState("");
  return <TelaDeContatos busca={busca} aoBuscar={setBusca} aoAbrirConversa={aoAbrir} />;
}

function montar(contatos: ContatoDaLista[], ...extras: Parameters<typeof servidor.use>) {
  const chamadas: URL[] = [];
  servidor.events.removeAllListeners();
  servidor.events.on("request:start", ({ request }) => void chamadas.push(new URL(request.url)));
  // os extras primeiro: no msw, o primeiro handler da lista responde
  servidor.use(...extras, ...criarHandlersDeContatos({ contatos }));
  const aoAbrir = vi.fn<(id: string) => void>();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <Tela aoAbrir={aoAbrir} />
    </QueryClientProvider>,
  );
  return { chamadas, aoAbrir };
}

const digitar = (texto: string) =>
  fireEvent.change(screen.getByLabelText("Buscar contato"), { target: { value: texto } });

describe("lista de contatos", () => {
  it("mostra carregando e depois as linhas, com o selo de bloqueado", async () => {
    montar([contato(1, { bloqueado: true, etiquetas: ["trabalhista"], etapa: "Proposta" })]);
    expect(screen.getByRole("status", { name: "Lendo os contatos" })).toBeTruthy();
    expect(await screen.findByText("Cliente 1")).toBeTruthy();
    expect(screen.getByText("Bloqueado")).toBeTruthy();
    expect(screen.getByText("+55 (32) 90000-0001")).toBeTruthy();
    expect(screen.getByText("trabalhista")).toBeTruthy();
    expect(screen.getByText("Proposta")).toBeTruthy();
  });

  it("sem nome mostra o telefone no WhatsApp e Sem nome no Instagram", async () => {
    montar([
      contato(1, { nome: "" }),
      contato(2, { nome: "", canal: "instagram", telefone: undefined }),
    ]);
    expect(await screen.findAllByText("+55 (32) 90000-0001")).toHaveLength(2);
    expect(screen.getByText("Sem nome")).toBeTruthy();
  });

  it("erro mostra tentar de novo, que relê a lista", async () => {
    let falhar = true;
    montar(
      [contato(1)],
      http.get("*/v1/contatos/lista", () =>
        falhar ? HttpResponse.json({ status: 500, title: "erro" }, { status: 500 }) : undefined,
      ),
    );
    await screen.findByText("Não foi possível ler os contatos.");
    falhar = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Cliente 1")).toBeTruthy();
  });

  it("lista vazia diz que não há contato", async () => {
    montar([]);
    expect(await screen.findByText("Nenhum contato ainda")).toBeTruthy();
  });

  it("clique na linha abre a caixa na conversa; sem conversa não abre", async () => {
    const { aoAbrir } = montar([contato(1), contato(2, { conversaId: undefined })]);
    fireEvent.click(await screen.findByText("Cliente 1"));
    expect(aoAbrir).toHaveBeenCalledWith("conv1");
    expect(screen.getByText("Sem conversa")).toBeTruthy();
    fireEvent.click(screen.getByText("Cliente 2"));
    expect(aoAbrir).toHaveBeenCalledTimes(1);
  });

  it("carregar mais traz a página seguinte pelo cursor", async () => {
    const lista = Array.from({ length: 51 }, (_, i) => contato(i + 1));
    const { chamadas } = montar(lista);
    expect(await screen.findByText("Cliente 50")).toBeTruthy();
    expect(screen.queryByText("Cliente 51")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Carregar mais" }));
    expect(await screen.findByText("Cliente 51")).toBeTruthy();
    expect(chamadas.at(-1)?.searchParams.get("cursor")).toBe("50");
    expect(screen.queryByRole("button", { name: "Carregar mais" })).toBeNull();
  });
});

describe("busca", () => {
  it("espera a digitação parar e busca pelo termo; busca curta não chama a API", async () => {
    const { chamadas } = montar([contato(1, { nome: "João Silva" }), contato(2)]);
    await screen.findByText("Cliente 2");
    digitar("a");
    await act(() => new Promise((ok) => setTimeout(ok, 300)));
    expect(chamadas.some((u) => u.searchParams.has("busca"))).toBe(false);
    digitar("joao");
    await act(() => new Promise((ok) => setTimeout(ok, 150)));
    expect(chamadas.some((u) => u.searchParams.has("busca"))).toBe(false);
    await waitForElementToBeRemoved(() => screen.queryByText("Cliente 2"));
    expect(await screen.findByText("João Silva")).toBeTruthy();
    expect(chamadas.at(-1)?.searchParams.get("busca")).toBe("joao");
  });

  it("sem resultado diz o termo e limpa a busca", async () => {
    montar([contato(1)]);
    await screen.findByText("Cliente 1");
    digitar("ninguém");
    expect(await screen.findByText("Nenhum contato com ninguém")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Limpar busca" }));
    expect(await screen.findByText("Cliente 1")).toBeTruthy();
    expect(screen.getByLabelText<HTMLInputElement>("Buscar contato").value).toBe("");
  });
});
