import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { TarefaCompleta } from "../../api/tipos";
import {
  A_FAZER,
  CHECKLIST,
  FEITO,
  ITEM,
  PESSOA,
  STATUS,
  TAREFA,
  TAREFA_2,
  espaco,
  ficha,
  tarefa,
} from "../../teste/dados";
import { semTempo } from "../../teste/tempo";
import { PainelDaTarefa } from "./painel-da-tarefa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const base = [
  ...semTempo,
  http.get("*/v1/eu", () =>
    HttpResponse.json({ id: PESSOA, nome: "Pessoa exemplo", papel: "atendente" }),
  ),
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] })),
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({ itens: [{ id: PESSOA, nome: "Pessoa exemplo", papel: "atendente" }] }),
  ),
  http.get("*/v1/clicknm/espacos/:id/tags", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/clicknm/tipos-tarefa", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/clicknm/listas/:id/campos", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/clicknm/listas/:id/status", () =>
    HttpResponse.json({ herdado: true, donoTipo: "espaco", donoId: "x", itens: STATUS }),
  ),
  http.get("*/v1/clicknm/listas/:id/tarefas", () =>
    HttpResponse.json({
      status: { herdado: true, donoTipo: "espaco", donoId: "x", itens: STATUS },
      tarefas: [tarefa(TAREFA_2, "Outra tarefa", A_FAZER)],
      temMais: false,
    }),
  ),
];

function montar(dados: TarefaCompleta, extra: RequestHandler[] = []) {
  servidor.use(
    ...extra,
    http.get("*/v1/clicknm/tarefas/:id", () => HttpResponse.json(dados)),
    ...base,
  );
  const aoAbrirTarefa = vi.fn();
  const aoFechar = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDaTarefa tarefaId={dados.id} aoAbrirTarefa={aoAbrirTarefa} aoFechar={aoFechar} />
    </QueryClientProvider>,
  );
  return { aoAbrirTarefa, aoFechar };
}

function gravando(metodo: "patch" | "post", rota: string, resposta: object = ficha()) {
  const corpos: unknown[] = [];
  const handler = http[metodo](rota, async ({ request }) => {
    corpos.push(await request.json());
    return HttpResponse.json(resposta, { status: metodo === "post" ? 201 : 200 });
  });
  return { corpos, handler };
}

describe("painel da tarefa", () => {
  it("mostra nome e responsáveis; Fechar painel avisa quem abriu", async () => {
    const { aoFechar } = montar(ficha({ responsaveis: [{ id: PESSOA, nome: "Pessoa exemplo" }] }));
    expect(await screen.findByDisplayValue("Tarefa de exemplo")).toBeTruthy();
    expect((await screen.findAllByText("Pessoa exemplo")).length).toBeGreaterThan(0);
    fireEvent.click(screen.getByRole("button", { name: "Fechar painel" }));
    expect(aoFechar).toHaveBeenCalled();
  });

  it.each([
    ["que veio do ClickUp abre lá", { linkClickUp: "https://app.clickup.com/t/86abc1" }],
    ["que nasceu no NM não tem o link", {}],
  ])("tarefa %s (spec 102, cenário 20)", async (_caso, extra) => {
    montar(ficha(extra));
    await screen.findByDisplayValue("Tarefa de exemplo");
    const link = screen.queryByRole("link", { name: "Abrir no ClickUp" });
    expect(link?.getAttribute("href")).toBe(ficha(extra).linkClickUp);
  });

  it("tarefa de outro escritório ou sem acesso diz isso", async () => {
    servidor.use(
      http.get("*/v1/clicknm/tarefas/:id", () => HttpResponse.json({}, { status: 404 })),
      ...base,
    );
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <PainelDaTarefa tarefaId={TAREFA} aoAbrirTarefa={vi.fn()} aoFechar={vi.fn()} />
      </QueryClientProvider>,
    );
    expect(await screen.findByText(/não existe mais ou você não tem acesso/)).toBeTruthy();
  });

  it("fechar com subtarefa aberta mostra o aviso, sem bloquear", async () => {
    const lugar = http.put("*/v1/clicknm/tarefas/:id/lugar", () =>
      HttpResponse.json({
        ...tarefa(TAREFA, "Tarefa de exemplo", FEITO),
        avisos: ["subtarefas_abertas"],
      }),
    );
    montar(ficha(), [lugar]);
    fireEvent.change(await screen.findByRole("combobox", { name: "Status" }), {
      target: { value: FEITO },
    });
    expect(await screen.findByText("Fechada com subtarefa ainda aberta.")).toBeTruthy();
  });
});

describe("partes da ficha", () => {
  it("descrição em blocos: muda o tipo, escreve e grava os blocos", async () => {
    const { corpos, handler } = gravando("patch", "*/v1/tarefas/:id");
    montar(ficha(), [handler]);
    const tipo = await screen.findByRole("combobox", { name: /Tipo do bloco/ });
    fireEvent.change(tipo, { target: { value: "titulo" } });
    fireEvent.change(screen.getByRole("textbox", { name: /Texto do bloco/ }), {
      target: { value: "Pedido de liminar" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gravar descrição" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({
      descricaoRica: { blocos: [{ tipo: "titulo", texto: "Pedido de liminar" }] },
    });
  });

  it("a descrição escrita continua lá depois de ir a Atividade e voltar", async () => {
    montar(ficha(), [
      http.get("*/v1/clicknm/tarefas/:id/comentarios", () =>
        HttpResponse.json({ itens: [], temMais: false }),
      ),
      http.get("*/v1/clicknm/tarefas/:id/historico", () =>
        HttpResponse.json({ itens: [], temMais: false }),
      ),
    ]);
    fireEvent.change(await screen.findByRole("textbox", { name: /Texto do bloco/ }), {
      target: { value: "Pedido de liminar" },
    });
    fireEvent.click(screen.getByRole("tab", { name: "Atividade" }));
    fireEvent.click(screen.getByRole("tab", { name: "Detalhes" }));
    expect(await screen.findByDisplayValue("Pedido de liminar")).toBeTruthy();
  });

  it("a descrição que outra pessoa mudou não é apagada: pergunta antes de gravar por cima", async () => {
    const { corpos, handler } = gravando("patch", "*/v1/tarefas/:id");
    const dados = ficha();
    montar(dados, [handler]);
    fireEvent.change(await screen.findByRole("textbox", { name: /Texto do bloco/ }), {
      target: { value: "O meu texto" },
    });
    const doColega = {
      id: crypto.randomUUID(),
      tipo: "paragrafo" as const,
      texto: "Texto do colega",
    };
    dados.descricaoRica = { blocos: [doColega] };
    fireEvent.click(screen.getByRole("button", { name: "Gravar descrição" }));
    expect(await screen.findByText(/Outra pessoa mudou esta descrição/)).toBeTruthy();
    expect(corpos).toHaveLength(0);
    expect(screen.getByDisplayValue("O meu texto")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Descartar a minha e ver a nova" }));
    expect(await screen.findByDisplayValue("Texto do colega")).toBeTruthy();
  });

  it("cria subtarefa e abre a que já existe", async () => {
    const { corpos, handler } = gravando("post", "*/v1/tarefas");
    const { aoAbrirTarefa } = montar(
      ficha({ subtarefasDiretas: [tarefa(TAREFA_2, "Juntar documentos", A_FAZER)] }),
      [handler],
    );
    fireEvent.click(await screen.findByRole("button", { name: "Juntar documentos" }));
    expect(aoAbrirTarefa).toHaveBeenCalledWith(TAREFA_2);
    fireEvent.change(screen.getByRole("textbox", { name: "Nome da subtarefa" }), {
      target: { value: "Ligar para o cliente" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar subtarefa" }));
    await waitFor(() =>
      expect(corpos).toEqual([
        { descricao: "Ligar para o cliente", tarefaPaiId: TAREFA, campos: [] },
      ]),
    );
  });

  it("marca o item do checklist como feito", async () => {
    const item = {
      id: ITEM,
      checklistId: CHECKLIST,
      texto: "Procuração",
      feito: false,
      ordem: "a0",
    };
    const checklist = {
      id: CHECKLIST,
      tarefaId: TAREFA,
      nome: "Documentos",
      ordem: "a0",
      itens: [item],
    };
    const { corpos, handler } = gravando("patch", "*/v1/clicknm/checklist-itens/:id", item);
    montar(ficha({ checklists: [checklist] }), [handler]);
    const grupo = await screen.findByRole("group", { name: "Documentos" });
    expect(within(grupo).getByText("0/1")).toBeTruthy();
    fireEvent.click(within(grupo).getByRole("checkbox", { name: "Feito: Procuração" }));
    await waitFor(() => expect(corpos).toEqual([{ feito: true }]));
  });

  it("dependência que fecharia um ciclo mostra o aviso perto", async () => {
    const dependencia = http.post("*/v1/tarefas/:id/dependencias", () =>
      HttpResponse.json({ title: "ciclo" }, { status: 422 }),
    );
    montar(ficha(), [dependencia]);
    const escolha = await screen.findByRole("combobox", { name: "Tarefa a ligar" });
    await screen.findByRole("option", { name: "Outra tarefa" });
    fireEvent.change(escolha, { target: { value: TAREFA_2 } });
    fireEvent.click(screen.getByRole("button", { name: "Ligar tarefa" }));
    expect(await screen.findByText(/fecharia um ciclo/)).toBeTruthy();
  });
});
