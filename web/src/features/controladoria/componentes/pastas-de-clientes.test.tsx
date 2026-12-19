import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PastaDaCarteira } from "../api/clientes";
import type { GrupoCliente } from "../api/grupos";
import { TelaDaControladoria } from "./tela-da-controladoria";

// spec 092: barra de pastas, nova pasta, cliente novo dentro da pasta e mover
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const PREV = "00000000-0000-4000-8000-0000000002a1";
const CLIENTE: PastaDaCarteira = {
  id: "00000000-0000-4000-8000-000000000101",
  nome: "Cliente Exemplo 01",
  area: "previdenciario",
  status: "falta_documento",
  processos: 0,
  barema: { recebidos: 0, total: 0 },
};

interface Estado {
  grupos: GrupoCliente[];
  consultas: URLSearchParams[];
  criados: unknown[];
  movidos: unknown[];
}

function montar() {
  const estado: Estado = {
    grupos: [{ id: PREV, nome: "Previdenciários", clientes: 1 }],
    consultas: [],
    criados: [],
    movidos: [],
  };
  servidor.use(
    http.get("*/v1/grupos-clientes", () => HttpResponse.json({ itens: estado.grupos })),
    http.post("*/v1/grupos-clientes", async ({ request }) => {
      const { nome } = (await request.json()) as { nome: string };
      if (estado.grupos.some((g) => g.nome.toLowerCase() === nome.toLowerCase()))
        return HttpResponse.json(
          { status: 409, title: "Já existe uma pasta com esse nome" },
          { status: 409 },
        );
      const novo = { id: "00000000-0000-4000-8000-0000000002b2", nome, clientes: 0 };
      estado.grupos = [...estado.grupos, novo];
      return HttpResponse.json(novo, { status: 201 });
    }),
    http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
    http.get("*/v1/listas/:tipo", () =>
      HttpResponse.json([
        { id: "a1", chave: "previdenciario", rotulo: "Previdenciário", ativa: true },
      ]),
    ),
    http.get("*/v1/clientes/resumo", () => HttpResponse.json({})),
    http.get("*/v1/clientes", ({ request }) => {
      estado.consultas.push(new URL(request.url).searchParams);
      return HttpResponse.json({ itens: [CLIENTE], total: 1, pagina: 1, porPagina: 12 });
    }),
    http.post("*/v1/clientes", async ({ request }) => {
      estado.criados.push(await request.json());
      return HttpResponse.json(CLIENTE, { status: 201 });
    }),
    http.patch("*/v1/clientes/:id", async ({ request }) => {
      estado.movidos.push(await request.json());
      return HttpResponse.json({ ...CLIENTE });
    }),
  );
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <TelaDaControladoria caco={null} usuarioId="u1" admin aoAbrir={() => undefined} />
    </QueryClientProvider>,
  );
  return estado;
}

describe("pastas de clientes (spec 092)", () => {
  it("clicar na pasta filtra a lista e o cliente novo nasce nela", async () => {
    const estado = montar();
    fireEvent.click(await screen.findByRole("button", { name: /^Previdenciários/ }));
    await waitFor(() => expect(estado.consultas.at(-1)?.get("grupo")).toBe(PREV));
    fireEvent.click(screen.getByRole("button", { name: "Novo cliente" }));
    const form = screen.getByRole("dialog");
    expect(within(form).getByLabelText<HTMLSelectElement>("Pasta").value).toBe(PREV);
    fireEvent.change(within(form).getByLabelText("Nome completo *"), {
      target: { value: "Maria" },
    });
    fireEvent.change(within(form).getByLabelText("Área jurídica *"), {
      target: { value: "previdenciario" },
    });
    fireEvent.click(within(form).getByRole("button", { name: "Cadastrar cliente" }));
    await waitFor(() => expect(estado.criados[0]).toMatchObject({ nome: "Maria", grupoId: PREV }));
  });

  it("nova pasta mostra o 409 perto do campo e cria com nome novo", async () => {
    const estado = montar();
    fireEvent.click(await screen.findByRole("button", { name: "Nova pasta" }));
    const form = screen.getByRole("dialog");
    fireEvent.change(within(form).getByLabelText("Nome da pasta"), {
      target: { value: "previdenciários" },
    });
    fireEvent.click(within(form).getByRole("button", { name: "Criar pasta" }));
    expect(await within(form).findByText("Já existe uma pasta com esse nome")).toBeTruthy();
    fireEvent.change(within(form).getByLabelText("Nome da pasta"), {
      target: { value: "Trabalhistas" },
    });
    fireEvent.click(within(form).getByRole("button", { name: "Criar pasta" }));
    expect(await screen.findByRole("button", { name: /^Trabalhistas/ })).toBeTruthy();
    expect(estado.grupos).toHaveLength(2);
  });

  it("mover para pasta grava o grupoId do cliente", async () => {
    const estado = montar();
    fireEvent.click(
      await screen.findByRole("button", { name: "Ações da pasta de Cliente Exemplo 01" }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Mover para pasta" }));
    fireEvent.click(await screen.findByRole("button", { name: "Previdenciários" }));
    await waitFor(() => expect(estado.movidos[0]).toEqual({ grupoId: PREV }));
  });
});
