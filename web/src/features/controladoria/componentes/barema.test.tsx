import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { BaremaDaPasta, ModeloBarema } from "../api/barema";
import { AbaAnexosEBarema } from "./aba-anexos-e-barema";
import { GerenciarBaremas } from "./gerenciar-baremas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const PASTA = "00000000-0000-4000-8000-000000000101";
const ITEM = "00000000-0000-4000-8000-000000000301";
const BASE = "00000000-0000-4000-8000-000000000401";
const BPC = "00000000-0000-4000-8000-000000000402";

const modelos: ModeloBarema[] = [
  { id: BASE, nome: "Documentação Básica", base: true, itens: ["RG", "CPF"] },
  {
    id: BPC,
    nome: "BPC/LOAS",
    area: "previdenciario",
    base: false,
    itens: ["Laudo", "CadÚnico"],
  },
];

const item = (status: "pendente" | "recebido") => ({
  id: ITEM,
  modelo: "Documentação Básica",
  rotulo: "RG",
  ordem: 0,
  status,
  atualizadoEm: "2026-10-01T12:00:00Z",
});

const barema = (status: "pendente" | "recebido"): BaremaDaPasta => ({
  recebidos: status === "recebido" ? 1 : 0,
  total: 1,
  percentual: status === "recebido" ? 100 : 0,
  itens: [item(status)],
});

// a aba também lista os anexos (031-D), aqui sempre vazios
const semAnexos = http.get("*/v1/clientes/:id/anexos", () =>
  HttpResponse.json({ itens: [] }),
);
const listarModelos = http.get("*/v1/modelos-barema", () =>
  HttpResponse.json({ modelos }),
);

function montar(no: ReactNode, handlers: HttpHandler[]) {
  servidor.use(semAnexos, ...handlers);
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

describe("barema da pasta", () => {
  it("pasta sem barema diz que não tem, nunca 100% (cenário 3)", async () => {
    montar(<AbaAnexosEBarema pastaId={PASTA} />, [
      listarModelos,
      http.get("*/v1/clientes/:id/barema", () =>
        HttpResponse.json({ recebidos: 0, total: 0, itens: [] }),
      ),
    ]);
    expect(
      await screen.findByText("Nenhum barema atribuído a esta pasta ainda."),
    ).toBeTruthy();
    expect(screen.getByText("Sem checklist ainda.")).toBeTruthy();
    expect(screen.queryByText(/Completa/)).toBeNull();
  });

  it("marca o item como recebido e redesenha o progresso (cenário 28)", async () => {
    let atual = barema("pendente");
    let corpo: unknown;
    montar(<AbaAnexosEBarema pastaId={PASTA} />, [
      listarModelos,
      http.get("*/v1/clientes/:id/barema", () => HttpResponse.json(atual)),
      http.patch("*/v1/itens-barema/:id", async ({ request }) => {
        corpo = await request.json();
        atual = barema("recebido");
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    expect(await screen.findByText("Faltam: RG")).toBeTruthy();
    fireEvent.click(screen.getByRole("checkbox", { name: "RG" }));
    expect(await screen.findByText("100% Completa")).toBeTruthy();
    expect(corpo).toEqual({ status: "recebido" });
    expect(
      screen.getByRole("checkbox", { name: "RG" }).getAttribute("aria-checked"),
    ).toBe("true");
  });

  it("oferece só os modelos que a pasta não tem, sem o base, e atribui (cenários 26 e 27)", async () => {
    let enviado: unknown;
    let atual = barema("pendente");
    montar(<AbaAnexosEBarema pastaId={PASTA} />, [
      listarModelos,
      http.get("*/v1/clientes/:id/barema", () => HttpResponse.json(atual)),
      http.post("*/v1/clientes/:id/barema", async ({ request }) => {
        enviado = await request.json();
        atual = {
          recebidos: 0,
          total: 2,
          percentual: 0,
          itens: [
            item("pendente"),
            {
              ...item("pendente"),
              id: BPC,
              modelo: "BPC/LOAS",
              rotulo: "Laudo",
              ordem: 1,
            },
          ],
        };
        return HttpResponse.json(atual);
      }),
    ]);
    const escolha = await screen.findByRole("combobox", {
      name: "Adicionar barema",
    });
    const opcoes = within(escolha)
      .getAllByRole("option")
      .map((o) => o.textContent);
    expect(opcoes).toEqual(["+ Adicionar barema", "BPC/LOAS"]);
    fireEvent.change(escolha, { target: { value: BPC } });
    expect(await screen.findByText("Laudo")).toBeTruthy();
    expect(enviado).toEqual({ modeloId: BPC });
  });

  it("erro ao carregar mostra tentar de novo", async () => {
    montar(<AbaAnexosEBarema pastaId={PASTA} />, [
      http.get(
        "*/v1/clientes/:id/barema",
        () => new HttpResponse(null, { status: 500 }),
      ),
    ]);
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});

describe("Gerenciar Baremas", () => {
  it("lista com o base sem lixeira e adiciona item trocando o modelo inteiro (cenário 24)", async () => {
    let corpo: unknown;
    montar(<GerenciarBaremas aoFechar={() => undefined} />, [
      listarModelos,
      http.patch("*/v1/modelos-barema/:id", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(modelos[1]);
      }),
    ]);
    expect(await screen.findByText("Base — toda pasta")).toBeTruthy();
    expect(
      screen.queryByRole("button", {
        name: "Apagar o barema Documentação Básica",
      }),
    ).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: /^BPC\/LOAS/ }));
    fireEvent.change(screen.getByLabelText("Novo item de BPC/LOAS"), {
      target: { value: "Comprovante de renda" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Adicionar item" }));
    await waitFor(() =>
      expect(corpo).toEqual({
        nome: "BPC/LOAS",
        area: "previdenciario",
        itens: ["Laudo", "CadÚnico", "Comprovante de renda"],
      }),
    );
  });

  it("cria modelo e recusa sem item; apaga modelo", async () => {
    let criado: unknown;
    let apagado = false;
    montar(<GerenciarBaremas aoFechar={() => undefined} />, [
      listarModelos,
      http.post("*/v1/modelos-barema", async ({ request }) => {
        criado = await request.json();
        return HttpResponse.json(modelos[1], { status: 201 });
      }),
      http.delete("*/v1/modelos-barema/:id", () => {
        apagado = true;
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Novo barema" }));
    fireEvent.change(screen.getByPlaceholderText("Ex: Revisão de Benefício"), {
      target: { value: "Pensão por Morte" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar barema" }));
    expect(await screen.findByText("Adicione ao menos um item")).toBeTruthy();
    fireEvent.change(
      screen.getByLabelText("Itens do checklist (um por linha) *"),
      {
        target: { value: "Certidão de óbito\n\nCNIS" },
      },
    );
    fireEvent.click(screen.getByRole("button", { name: "Criar barema" }));
    await waitFor(() =>
      expect(criado).toEqual({
        nome: "Pensão por Morte",
        itens: ["Certidão de óbito", "CNIS"],
      }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: "Apagar o barema BPC/LOAS" }),
    );
    await waitFor(() => expect(apagado).toBe(true));
  });
});
