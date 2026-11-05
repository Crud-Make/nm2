import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { useState } from "react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { AtendimentoDetalhe } from "../api/atendimentos";
import type { BuscaDoAgente } from "../busca";
import { ATENDIMENTOS_DE_EXEMPLO, criarHandlersDosAtendimentos } from "../mocks/atendimentos";
import { criarHandlersDoAgente } from "../mocks/handlers";
import { TelaDoAgente } from "./tela-do-agente";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

// a busca da URL vira estado: a tela muda como a rota mudaria
function ComBusca({ inicial }: { inicial: BuscaDoAgente }) {
  const [busca, setBusca] = useState(inicial);
  return (
    <TelaDoAgente
      admin={false}
      busca={busca}
      aoMudar={(mudanca) => setBusca((atual) => ({ ...atual, ...mudanca }))}
    />
  );
}

function montar(inicial: BuscaDoAgente = { aba: "atendimentos" }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <ComBusca inicial={inicial} />
    </QueryClientProvider>,
  );
}

const [passou, removido] = ATENDIMENTOS_DE_EXEMPLO as [AtendimentoDetalhe, AtendimentoDetalhe];
const lista = () => screen.findAllByRole("button", { name: /Cliente de exemplo|contato removido/ });

describe("Aba Atendimentos: abas e resumo", () => {
  it("troca de aba pela navegação e ninguém edita nada nela", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar({});
    expect(await screen.findByText("Atendimento automático")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Atendimentos" }));
    expect(await screen.findByText("Últimos 30 dias")).toBeTruthy();
    expect(screen.queryByRole("switch")).toBeNull();
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.queryByText(/Só um admin liga/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Configuração" }));
    expect(await screen.findByText("Atendimento automático")).toBeTruthy();
  });

  it("resumo mostra número e % por resultado, vetos em frase e falhas, sem custo", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    const resumo = await screen.findByRole("region", { name: "Últimos 30 dias" });
    // 2 atendimentos: 1 respondeu e 1 passou, metade cada; filtrado e falhou em zero
    expect(within(resumo).getAllByText("50%")).toHaveLength(2);
    expect(within(resumo).getAllByText("0%")).toHaveLength(2);
    expect(within(resumo).getByText("prometia resultado")).toBeTruthy();
    expect(within(resumo).getByText("Responder o cliente")).toBeTruthy();
    expect(document.body.textContent).not.toMatch(/token|R\$|\bIA\b/);
  });

  it("ferramenta que falhou mostra quantas vezes", async () => {
    const resumo = {
      dias: 30,
      total: 3,
      porResultado: { respondeu: 3, passou: 0, filtrado: 0, falhou: 0 },
      vetos: [],
      ferramentas: [{ nome: "marcar_reuniao", vezes: 3, falhas: 2 }],
    };
    servidor.use(...criarHandlersDosAtendimentos({ resumo }), ...criarHandlersDoAgente());
    montar();
    expect(await screen.findByText("Marcar reunião")).toBeTruthy();
    expect(screen.getByText("2 falhas")).toBeTruthy();
    expect(screen.getByText("Nenhuma mensagem foi barrada.")).toBeTruthy();
  });

  it("período sem atendimento: resumo e lista vazios com texto próprio", async () => {
    const resumo = {
      dias: 30,
      total: 0,
      porResultado: { respondeu: 0, passou: 0, filtrado: 0, falhou: 0 },
      vetos: [],
      ferramentas: [],
    };
    servidor.use(
      ...criarHandlersDosAtendimentos({ resumo, atendimentos: [] }),
      ...criarHandlersDoAgente(),
    );
    montar();
    expect(
      await screen.findByText("O agente ainda não atendeu ninguém nos últimos 30 dias."),
    ).toBeTruthy();
    expect(await screen.findByText("Nenhum atendimento ainda")).toBeTruthy();
  });
});

// spec 052, cenários 1, 2 e 4: 1ª resposta, acerto do material e o fallback "sem dado"
describe("Resumo: 1ª resposta e acerto da base de conhecimento", () => {
  it("mostra o tempo médio e a mediana até a 1ª resposta", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    const resumo = await screen.findByRole("region", { name: "Últimos 30 dias" });
    expect(within(resumo).getByText("Tempo até a 1ª resposta")).toBeTruthy();
    expect(within(resumo).getByText("42 s")).toBeTruthy();
    expect(within(resumo).getByText("mediana 38 s")).toBeTruthy();
  });

  it("mostra o acerto da base de conhecimento em %", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    const resumo = await screen.findByRole("region", { name: "Últimos 30 dias" });
    expect(within(resumo).getByText("Acerto da base de conhecimento")).toBeTruthy();
    expect(within(resumo).getByText("75%")).toBeTruthy();
  });

  it("sem 1ª resposta nem consulta ao material no período, mostra 'sem dado'", async () => {
    const resumo = {
      dias: 30,
      total: 1,
      porResultado: { respondeu: 1, passou: 0, filtrado: 0, falhou: 0 },
      vetos: [],
      ferramentas: [],
    };
    servidor.use(...criarHandlersDosAtendimentos({ resumo }), ...criarHandlersDoAgente());
    montar();
    const regiao = await screen.findByRole("region", { name: "Últimos 30 dias" });
    expect(within(regiao).getAllByText("sem dado")).toHaveLength(2);
    expect(within(regiao).queryByText(/mediana/)).toBeNull();
  });
});

describe("Lista de atendimentos", () => {
  it("lista mostra resultado, motivo, versão, vetos e contato removido", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    const [primeiro, segundo] = await lista();
    expect(primeiro?.textContent).toContain("Passou ao advogado · O cliente pediu");
    expect(primeiro?.textContent).toContain("Versão 1 · barrado: prometia resultado");
    expect(segundo?.textContent).toContain("contato removido");
    expect(segundo?.textContent).toContain("Versão não registrada");
  });

  it("atendimento sem fim aparece como em andamento", async () => {
    const { terminadoEm: _fim, ...semFim } = removido;
    const emCurso: AtendimentoDetalhe = { ...semFim, resultado: "em_andamento" };
    servidor.use(
      ...criarHandlersDosAtendimentos({ atendimentos: [emCurso] }),
      ...criarHandlersDoAgente(),
    );
    montar();
    expect((await lista())[0]?.textContent).toContain("Em andamento");
  });

  it("filtra por resultado e pela conversa que veio da caixa", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar({ aba: "atendimentos", conversa: passou.conversaId });
    expect(await lista()).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: "Ver de todas as conversas" }));
    expect(await screen.findByText("contato removido")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Falhou" }));
    expect(await screen.findByText('Nenhum atendimento com "Falhou"')).toBeTruthy();
    expect(screen.getByRole("button", { name: "Falhou" }).getAttribute("aria-pressed")).toBe(
      "true",
    );
  });

  it("carrega a próxima página pelo cursor", async () => {
    const muitos = Array.from({ length: 51 }, (_, i) => ({
      ...removido,
      id: `a0000000-0000-4000-8000-${String(i).padStart(12, "0")}`,
    }));
    servidor.use(
      ...criarHandlersDosAtendimentos({ atendimentos: muitos }),
      ...criarHandlersDoAgente(),
    );
    montar();
    expect(await lista()).toHaveLength(50);
    fireEvent.click(screen.getByRole("button", { name: "Carregar mais" }));
    await waitFor(() => expect(screen.getAllByText("contato removido")).toHaveLength(51));
    expect(screen.queryByRole("button", { name: "Carregar mais" })).toBeNull();
  });
});

describe("Aba Atendimentos de um agente criado (spec 029)", () => {
  const TRABALHISTA = "0199a1f0-0000-7000-8000-0000000000b1";

  it("pede só os do agente aberto e volta para todos", async () => {
    const pedidos: (string | null)[] = [];
    servidor.use(
      http.get("*/v1/atendimentos/resumo", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams.get("agente"));
        return HttpResponse.json({ status: 503 }, { status: 503 });
      }),
      http.get("*/v1/atendimentos", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams.get("agente"));
        return HttpResponse.json({ itens: [] });
      }),
      ...criarHandlersDoAgente(),
    );
    montar({ aba: "atendimentos", agente: TRABALHISTA });
    expect(await screen.findByText("Só os atendimentos de Trabalhista.")).toBeTruthy();
    await waitFor(() => expect(pedidos).toEqual([TRABALHISTA, TRABALHISTA]));
    fireEvent.click(screen.getByRole("button", { name: "Ver os de todos os agentes" }));
    await waitFor(() => expect(pedidos.slice(2)).toEqual([null, null]));
    expect(screen.queryByText(/Só os atendimentos de/)).toBeNull();
  });
});
