import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Automacao, EntradaAutomacao } from "../api/automacoes";
import { handlersDoClickNM, LISTA, STATUS_FEITO } from "../mocks/clicknm";
import { criarHandlersDeAutomacoes } from "../mocks/handlers";
import { TelaDeAutomacoes } from "./tela-de-automacoes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(alvo?: "tarefa") {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeAutomacoes alvo={alvo} />
    </QueryClientProvider>,
  );
}

const muda = (rotulo: string | RegExp, value: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value } });

// guarda o corpo do POST ou do PATCH e devolve a regra como o servidor
function capturar(metodo: "post" | "patch", corpos: EntradaAutomacao[], regra?: Automacao) {
  const rota = metodo === "post" ? "*/v1/automacoes" : "*/v1/automacoes/:id";
  return http[metodo](rota, async ({ request }) => {
    const corpo = (await request.json()) as EntradaAutomacao;
    corpos.push(corpo);
    return HttpResponse.json({ ...regra, ...corpo, id: regra?.id ?? crypto.randomUUID() });
  });
}

const regraDeConversa: Automacao = {
  id: "a0000000-0000-4000-8000-000000000009",
  nome: "Etiquetar quem veio do anúncio (exemplo)",
  gatilho: "sem_resposta",
  configGatilho: { horas: 30, direcao: "da_equipe" },
  alvoTipo: "conversa",
  condicoes: [
    {
      ou: [
        { campo: "canal", operador: "e", valor: "whatsapp" },
        { campo: "origem", operador: "contem", valor: "anuncio" },
      ],
    },
    { campo: "etiquetas", operador: "e", valor: "trabalhista" },
  ],
  acoes: [
    { tipo: "por_etiqueta", etiquetas: ["anuncio"] },
    { tipo: "deixar_nota", nota: "Veio do anúncio." },
  ],
  ativa: true,
  alteradaEm: "2026-11-01T12:00:00Z",
};

describe("Regra de tarefa", () => {
  it("monta de ponta a ponta: nó, condição com grupo ou e mudar_status", async () => {
    const corpos: EntradaAutomacao[] = [];
    servidor.use(
      capturar("post", corpos),
      ...criarHandlersDeAutomacoes({ regras: [] }),
      ...handlersDoClickNM,
    );
    montar("tarefa");
    fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
    expect(
      (await screen.findByRole("radio", { name: "Tarefa" })).getAttribute("aria-checked"),
    ).toBe("true");
    muda("Nome", "Fechar o que ficou urgente");
    await screen.findByRole("option", { name: /Prazos/ });
    muda("Espaço, pasta ou lista", `lista:${LISTA}`);
    muda("Gatilho", "tarefa.status_mudou");
    fireEvent.click(screen.getByRole("button", { name: "Incluir condição" }));
    await screen.findByRole("option", { name: "Feito" });
    muda("Valor da condição 1", STATUS_FEITO);
    fireEvent.click(screen.getByRole("button", { name: 'Incluir "ou" na condição 1' }));
    muda("Campo da condição 1, ou 2", "prioridade");
    muda("Valor da condição 1, ou 2", "urgente");
    muda("Tipo da nova ação", "mudar_status");
    fireEvent.click(screen.getByRole("button", { name: "Incluir ação" }));
    muda("Status da ação 1", STATUS_FEITO);
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toEqual({
      nome: "Fechar o que ficou urgente",
      gatilho: "tarefa.status_mudou",
      configGatilho: {},
      escopo: { noTipo: "lista", noId: LISTA, aplicaA: "tarefas" },
      condicoes: [
        {
          ou: [
            { campo: "status", operador: "e", valor: STATUS_FEITO },
            { campo: "prioridade", operador: "e", valor: "urgente" },
          ],
        },
      ],
      acoes: [{ tipo: "mudar_status", statusId: STATUS_FEITO }],
    });
  });

  it("fontes começam no padrão do catálogo; ações de conversa ficam de fora", async () => {
    const corpos: EntradaAutomacao[] = [];
    servidor.use(
      capturar("post", corpos),
      ...criarHandlersDeAutomacoes({ regras: [] }),
      ...handlersDoClickNM,
    );
    montar("tarefa");
    fireEvent.click(await screen.findByRole("button", { name: "Nova regra" }));
    const importacao = await screen.findByRole("checkbox", { name: "Importação" });
    expect(importacao).toHaveProperty("checked", false);
    expect(screen.getByRole("checkbox", { name: "Pessoa" })).toHaveProperty("checked", true);
    expect(screen.queryByRole("option", { name: "Mandar mensagem" })).toBeNull();
    expect(screen.getByRole("option", { name: "Avisar outro sistema" })).toBeTruthy();
    fireEvent.click(importacao);
    muda("Nome", "Avisar o que veio importado");
    muda("Tipo da nova ação", "comentar");
    fireEvent.click(screen.getByRole("button", { name: "Incluir ação" }));
    muda("Texto da ação 1", "Conferir.");
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]?.escopo?.fontes).toEqual([
      "pessoa",
      "agente",
      "formulario",
      "importacao",
      "api",
      "recorrencia",
    ]);
  });
});

describe("Regra de conversa existente", () => {
  it("abrir e salvar sem mudar manda o mesmo corpo", async () => {
    const corpos: EntradaAutomacao[] = [];
    servidor.use(
      capturar("patch", corpos, regraDeConversa),
      ...criarHandlersDeAutomacoes({ regras: [regraDeConversa] }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Editar" }));
    expect(screen.queryByRole("radio", { name: "Tarefa" })).toBeNull();
    fireEvent.click(await screen.findByRole("button", { name: "Salvar regra" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    const { nome, gatilho, configGatilho, condicoes, acoes } = regraDeConversa;
    expect(corpos[0]).toEqual({ nome, gatilho, configGatilho, condicoes, acoes });
  });
});

const grupoDeSete = {
  ou: Array.from({ length: 7 }, (_, i) => ({
    campo: "nome" as const,
    operador: "contem" as const,
    valor: `prazo ${i}`,
  })),
};

const regraDeTarefa: Automacao = {
  id: "a0000000-0000-4000-8000-000000000010",
  nome: "Cobrar prazo (exemplo)",
  gatilho: "tarefa.criada",
  configGatilho: {},
  alvoTipo: "tarefa",
  escopo: { noTipo: "lista", noId: LISTA, aplicaA: "tarefas" },
  condicoes: [grupoDeSete, grupoDeSete],
  acoes: [{ tipo: "comentar", texto: "Ver o prazo." }],
  ativa: false,
  alteradaEm: "2026-11-01T12:00:00Z",
};

describe("Limite e numeração das condições de tarefa", () => {
  it("conta as condições dos grupos até 15 e põe o 422 no número do grupo", async () => {
    servidor.use(
      http.patch("*/v1/automacoes/:id", () =>
        HttpResponse.json(
          { status: 422, title: "Condição 2: o operador vazio não vale para o campo nome" },
          { status: 422, headers: { "content-type": "application/problem+json" } },
        ),
      ),
      ...criarHandlersDeAutomacoes({ regras: [regraDeTarefa] }),
      ...handlersDoClickNM,
    );
    montar("tarefa");
    expect(
      await screen.findByText(/Tarefa · Tarefa criada · Escritório \(exemplo\) \/ Prazos/),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Editar" }));
    fireEvent.click(await screen.findByRole("button", { name: "Incluir condição" }));
    expect(screen.queryByRole("button", { name: "Incluir condição" })).toBeNull();
    expect(screen.queryByRole("button", { name: /Incluir "ou"/ })).toBeNull();
    muda("Campo da condição 3", "nome");
    muda("Valor da condição 3", "audiência");
    fireEvent.click(screen.getByRole("button", { name: "Salvar regra" }));
    expect((await screen.findByText(/Condição 2: o operador/)).id).toBe("regra-condicao-2-erro");
  });
});
