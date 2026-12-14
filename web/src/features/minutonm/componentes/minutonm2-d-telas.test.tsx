import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ItemBiblioteca, PastaBiblioteca } from "../api/biblioteca";
import type { PromptMinuta } from "../api/prompts";
import { TelaDaBiblioteca } from "./tela-da-biblioteca";
import { TelaDePrompts } from "./tela-de-prompts";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const criado = "2026-11-06T12:00:00Z";
const vazio = { itens: [] };
const corpo = async (r: Request) => ({
  ...((await r.json()) as Record<string, unknown>),
});

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

const prompt = (parcial: Partial<PromptMinuta>): PromptMinuta => ({
  id: "p-1",
  nome: "Inicial de alimentos",
  texto: "Peça alimentos provisórios.",
  modo: "minuta",
  escopo: "meu",
  meu: true,
  criadoEm: criado,
  ...parcial,
});

describe("Prompts", () => {
  it("sem prompt mostra o vazio com a ação (cenário 29)", async () => {
    servidor.use(
      http.get("*/v1/prompts-minuta", () => HttpResponse.json(vazio)),
    );
    montar(<TelaDePrompts gestor={false} />);
    expect(await screen.findByText("Nenhum prompt salvo")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Novo prompt" })).toBeTruthy();
  });

  it("o do colega não tem Editar nem Apagar; o escritório só aparece para gestor", async () => {
    const colega = prompt({
      id: "p-2",
      nome: "Do escritório",
      escopo: "escritorio",
      meu: false,
    });
    servidor.use(
      http.get("*/v1/prompts-minuta", () =>
        HttpResponse.json({ itens: [prompt({}), colega] }),
      ),
    );
    montar(<TelaDePrompts gestor={false} />);
    expect(
      await screen.findByText("Do escritório", { selector: "p" }),
    ).toBeTruthy();
    expect(screen.getAllByRole("button", { name: "Editar" })).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: "Novo prompt" }));
    expect(screen.getByRole("radio", { name: "Só seu" })).toBeTruthy();
    expect(screen.queryByRole("radio", { name: "Do escritório" })).toBeNull();
  });

  it("gestor cria do escritório; 403 mostra o motivo", async () => {
    let recebido: Record<string, unknown> = {};
    servidor.use(
      http.get("*/v1/prompts-minuta", () => HttpResponse.json(vazio)),
      http.post("*/v1/prompts-minuta", async ({ request }) => {
        recebido = await corpo(request);
        return HttpResponse.json(
          {
            title: "proibido",
            detail: "Só o gestor cria prompt do escritório.",
          },
          { status: 403 },
        );
      }),
    );
    montar(<TelaDePrompts gestor />);
    fireEvent.click(await screen.findByRole("button", { name: "Novo prompt" }));
    fireEvent.change(screen.getByLabelText("Nome"), {
      target: { value: "Padrão" },
    });
    fireEvent.change(screen.getByLabelText("Texto"), {
      target: { value: "Siga o padrão." },
    });
    fireEvent.click(screen.getByRole("radio", { name: "Do escritório" }));
    fireEvent.click(screen.getByRole("radio", { name: "Chat" }));
    fireEvent.click(screen.getByRole("button", { name: "Salvar prompt" }));
    expect(
      await screen.findByText("Só o gestor cria prompt do escritório."),
    ).toBeTruthy();
    expect(recebido).toMatchObject({
      nome: "Padrão",
      texto: "Siga o padrão.",
      modo: "chat",
      escopo: "escritorio",
    });
    expect(typeof recebido.chaveIdempotencia).toBe("string");
  });

  it("editar manda PUT e apagar manda DELETE", async () => {
    const pedidos: string[] = [];
    servidor.use(
      http.get("*/v1/prompts-minuta", () =>
        HttpResponse.json({ itens: [prompt({})] }),
      ),
      http.put("*/v1/prompts-minuta/:id", async ({ request, params }) => {
        pedidos.push(
          `PUT ${String(params.id)} ${String((await corpo(request)).nome)}`,
        );
        return HttpResponse.json(prompt({ nome: "Novo nome" }));
      }),
      http.delete("*/v1/prompts-minuta/:id", ({ params }) => {
        pedidos.push(`DELETE ${String(params.id)}`);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    montar(<TelaDePrompts gestor={false} />);
    fireEvent.click(await screen.findByRole("button", { name: "Editar" }));
    fireEvent.change(screen.getByLabelText("Nome"), {
      target: { value: "Novo nome" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar prompt" }));
    fireEvent.click(
      await screen.findByRole("button", {
        name: "Apagar Inicial de alimentos",
      }),
    );
    await waitFor(() =>
      expect(pedidos).toEqual(["PUT p-1 Novo nome", "DELETE p-1"]),
    );
  });
});

const PASTA: PastaBiblioteca = {
  id: "f-1",
  nome: "Família",
  meu: true,
  permissao: "dono",
  criadaEm: criado,
};
const SUB: PastaBiblioteca = {
  id: "f-2",
  paiId: "f-1",
  nome: "Alimentos",
  meu: true,
  permissao: "dono",
  criadaEm: criado,
};
const MODELOS: PastaBiblioteca = {
  id: "f-3",
  nome: "Modelos de peça",
  meu: false,
  permissao: "ver",
  criadaEm: criado,
};
const ITEM: ItemBiblioteca = {
  id: "i-1",
  pastaId: "f-1",
  tipo: "documento",
  nome: "Contrato.pdf",
  estado: "extraindo",
  permissao: "dono",
  criadoEm: criado,
};

function servirBiblioteca(
  pastas: PastaBiblioteca[],
  itens: ItemBiblioteca[] = [],
) {
  const pedidos: { rota: string; corpo?: Record<string, unknown> }[] = [];
  servidor.use(
    http.get("*/v1/biblioteca/pastas", () =>
      HttpResponse.json({ itens: pastas }),
    ),
    http.get("*/v1/biblioteca/itens", ({ request }) =>
      HttpResponse.json({
        itens: itens.filter(
          (i) => i.pastaId === new URL(request.url).searchParams.get("pastaId"),
        ),
      }),
    ),
    http.get("*/v1/usuarios", () =>
      HttpResponse.json({
        itens: [{ id: "u-1", nome: "Marina Souza", papel: "atendente" }],
      }),
    ),
    http.delete("*/v1/biblioteca/pastas/:id", () =>
      HttpResponse.json({ title: "a pasta nao esta vazia" }, { status: 409 }),
    ),
    http.post("*/v1/biblioteca/documentos", () => {
      pedidos.push({ rota: "documentos" });
      return HttpResponse.json(
        {
          id: "a-9",
          tipo: "processo",
          nomeArquivo: "peca.pdf",
          mime: "application/pdf",
          tamanho: 10,
          estado: "extraindo",
          criadoEm: criado,
        },
        { status: 201 },
      );
    }),
    http.post("*/v1/biblioteca/itens", async ({ request }) => {
      pedidos.push({ rota: "itens", corpo: await corpo(request) });
      return HttpResponse.json(ITEM, { status: 201 });
    }),
    http.get("*/v1/biblioteca/pastas/:id/compartilhamentos", () =>
      HttpResponse.json({
        compartilhamentos: [
          { com: "usuario", usuarioId: "u-1", permissao: "editar" },
        ],
      }),
    ),
    http.put(
      "*/v1/biblioteca/pastas/:id/compartilhamentos",
      async ({ request }) => {
        const recebido = await corpo(request);
        pedidos.push({ rota: "compartilhar", corpo: recebido });
        return HttpResponse.json(recebido);
      },
    ),
  );
  montar(<TelaDaBiblioteca />);
  return pedidos;
}

describe("Biblioteca", () => {
  it("vazia mostra o vazio e a criação de pasta (cenário 29)", async () => {
    servirBiblioteca([]);
    expect(await screen.findByText("Nenhuma pasta na Biblioteca")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Criar pasta" })).toBeTruthy();
  });

  it("subpasta abaixo da mãe; a dos modelos só para ver; apagar pasta com itens dá o motivo", async () => {
    servirBiblioteca([MODELOS, SUB, PASTA], [ITEM]);
    const pastas = within(
      await screen.findByRole("navigation", { name: "Pastas" }),
    );
    const nomes = pastas
      .getAllByRole("button")
      .slice(1)
      .map((b) => b.textContent);
    expect(nomes).toEqual([
      "Família",
      "Alimentos",
      "Modelos de peça · compartilhada",
    ]);
    fireEvent.click(pastas.getByRole("button", { name: /Modelos de peça/ }));
    expect(
      await screen.findByText("Compartilhada com você: só ver"),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Enviar documento" }),
    ).toBeNull();
    fireEvent.click(pastas.getByRole("button", { name: "Família" }));
    expect(await screen.findByText("Contrato.pdf")).toBeTruthy();
    expect(screen.getByText("Lendo o texto")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apagar pasta" }));
    expect(
      await screen.findByText(
        "A pasta não está vazia: tire os itens e as subpastas antes.",
      ),
    ).toBeTruthy();
  });

  it("enviar peça pronta sobe o arquivo e põe o item na pasta", async () => {
    const pedidos = servirBiblioteca([PASTA]);
    fireEvent.click(await screen.findByRole("button", { name: "Família" }));
    const arquivo = new File(["%PDF"], "contestacao.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(await screen.findByLabelText("Enviar peça pronta"), {
      target: { files: [arquivo] },
    });
    await waitFor(() =>
      expect(pedidos.map((p) => p.rota)).toEqual(["documentos", "itens"]),
    );
    expect(pedidos[1]?.corpo).toMatchObject({
      pastaId: "f-1",
      tipo: "peca",
      nome: "contestacao.pdf",
      arquivoId: "a-9",
    });
  });

  it("parte do compartilhamento de hoje e acrescenta a equipe para ver", async () => {
    const pedidos = servirBiblioteca([PASTA]);
    fireEvent.click(await screen.findByRole("button", { name: "Família" }));
    fireEvent.click(
      await screen.findByRole("button", { name: "Compartilhar pasta" }),
    );
    fireEvent.change(
      await screen.findByLabelText("Permissão de Equipe inteira"),
      {
        target: { value: "ver" },
      },
    );
    const marina = await screen.findByLabelText<HTMLSelectElement>(
      "Permissão de Marina Souza",
    );
    expect(marina.value).toBe("editar");
    fireEvent.click(
      screen.getByRole("button", { name: "Gravar compartilhamento" }),
    );
    await waitFor(() =>
      expect(pedidos[0]?.corpo).toEqual({
        compartilhamentos: [
          { com: "equipe", permissao: "ver" },
          { com: "usuario", usuarioId: "u-1", permissao: "editar" },
        ],
      }),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole("button", { name: "Gravar compartilhamento" }),
      ).toBeNull(),
    );
  });
});
