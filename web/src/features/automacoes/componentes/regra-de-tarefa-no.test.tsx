import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { handlersDoClickNM, LISTA, OUTRA_LISTA, STATUS_FEITO, TAG } from "../mocks/clicknm";
import { criarHandlersDeAutomacoes } from "../mocks/handlers";
import { TelaDeAutomacoes } from "./tela-de-automacoes";

// status e tag dependem do nó; definir_responsavel sem pessoa só vale no substituir

const servidor = setupServer();
let enviados = 0;
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  enviados = 0;
});
afterAll(() => servidor.close());

const AVISO = "Escolha um espaço, pasta ou lista para usar status ou tags.";

async function novaRegraDeTarefa() {
  servidor.use(
    http.post("*/v1/automacoes", () => {
      enviados++;
      return HttpResponse.json({}, { status: 500 });
    }),
    ...criarHandlersDeAutomacoes({ regras: [] }),
    ...handlersDoClickNM,
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeAutomacoes alvo="tarefa" />
    </QueryClientProvider>,
  );
  fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
  await screen.findByRole("option", { name: /Prazos/ });
  muda("Nome", "Regra de exemplo");
}

const muda = (rotulo: string | RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value } });

function incluirAcao(tipo: string) {
  muda("Tipo da nova ação", tipo);
  fireEvent.click(screen.getByRole("button", { name: "Incluir ação" }));
}

const salvar = () => fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));

describe("Status e tag sem nó", () => {
  it("avisam no lugar do seletor e não deixam salvar", async () => {
    await novaRegraDeTarefa();
    incluirAcao("mudar_status");
    incluirAcao("por_tag");
    fireEvent.click(screen.getByRole("button", { name: "Incluir condição" }));
    expect(screen.queryByLabelText("Status da ação 1")).toBeNull();
    expect(screen.getAllByText(AVISO)).toHaveLength(3);
    salvar();
    expect(document.getElementById("regra-acao-1-erro")?.textContent).toBe(AVISO);
    expect(document.getElementById("regra-acao-2-erro")?.textContent).toBe(AVISO);
    expect(document.getElementById("regra-condicao-1-erro")?.textContent).toBe(AVISO);
    expect(enviados).toBe(0);
  });
});

describe("Trocar o nó", () => {
  it("limpa o status e a tag escolhidos no nó antigo", async () => {
    await novaRegraDeTarefa();
    muda("Espaço, pasta ou lista", `lista:${LISTA}`);
    fireEvent.click(screen.getByRole("button", { name: "Incluir condição" }));
    await screen.findByRole("option", { name: "Feito" });
    muda("Valor da condição 1", STATUS_FEITO);
    incluirAcao("mudar_status");
    muda("Status da ação 1", STATUS_FEITO);
    incluirAcao("por_tag");
    await screen.findAllByRole("option", { name: "urgente (exemplo)" });
    muda("Tag da ação 2", TAG);
    muda("Espaço, pasta ou lista", `lista:${OUTRA_LISTA}`);
    expect(screen.getByLabelText<HTMLSelectElement>("Valor da condição 1").value).toBe("");
    expect(screen.getByLabelText<HTMLSelectElement>("Status da ação 1").value).toBe("");
    expect(screen.getByLabelText<HTMLSelectElement>("Tag da ação 2").value).toBe("");
    salvar();
    expect(document.getElementById("regra-acao-1-erro")?.textContent).toBe(
      "Preencha os campos da ação.",
    );
    expect(document.getElementById("regra-condicao-1-erro")).toBeTruthy();
    expect(enviados).toBe(0);
  });
});

describe("Definir responsável sem pessoas", () => {
  it("barra adicionar e remover; substituir vale vazio", async () => {
    await novaRegraDeTarefa();
    incluirAcao("definir_responsavel");
    muda("Modo da ação 1", "adicionar");
    salvar();
    expect(document.getElementById("regra-acao-1-erro")?.textContent).toBe(
      "Escolha ao menos uma pessoa.",
    );
    const pessoas = screen.getByRole("group", { name: "Pessoas da ação 1" });
    expect(pessoas.getAttribute("aria-invalid")).toBe("true");
    expect(enviados).toBe(0);
    muda("Modo da ação 1", "substituir");
    salvar();
    expect(document.getElementById("regra-acao-1-erro")).toBeNull();
    await screen.findByText(/Não foi possível salvar/);
    expect(enviados).toBe(1);
  });
});
