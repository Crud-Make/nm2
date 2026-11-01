import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Tarefa } from "../rotulos";
import { ID, ID_ANA, ANA, observacao, tarefa } from "../teste/dados";
import { TelaDeTarefas } from "./tela-de-tarefas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID_CLIENTE = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c30";
const ID_OUTRA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";

function montar(aberto?: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeTarefas aberto={aberto} euId={ID_ANA} />
    </QueryClientProvider>,
  );
}

function lista(itens: Tarefa[], total = itens.length) {
  return http.get("*/v1/tarefas", () => HttpResponse.json({ itens, total }));
}

function equipe() {
  return http.get("*/v1/usuarios", () =>
    HttpResponse.json({ itens: [{ id: ANA.id, nome: ANA.nome, papel: "atendente" }] }),
  );
}

function cartao(nome: string) {
  return screen.getByRole("article", { name: nome });
}

describe("lista de tarefas", () => {
  it("sem tarefas mostra o vazio com Nova tarefa", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByText("Nenhuma tarefa")).toBeTruthy();
    expect(screen.getByText("Use Nova tarefa para criar a primeira.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Nova tarefa" })).toBeTruthy();
  });

  it("erro ao listar oferece tentar de novo e a lista volta", async () => {
    let falhas = 0;
    servidor.use(
      http.get("*/v1/tarefas", () => {
        falhas += 1;
        return falhas === 1
          ? new HttpResponse(null, { status: 500 })
          : HttpResponse.json({ itens: [tarefa()], total: 1 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Protocolar contestação")).toBeTruthy();
  });

  it("prazo fatal vem do servidor: só a marcada fica em destaque", async () => {
    servidor.use(
      lista([
        tarefa({ descricao: "Contestação fatal", fatal: true, prazo: "2026-11-02T18:00:00.000Z" }),
        tarefa({
          id: ID_OUTRA,
          descricao: "Peça sem pressa",
          fatal: false,
          prazo: "2026-11-02T18:00:00.000Z",
        }),
      ]),
    );
    montar();
    const fatal = await screen.findByRole("article", { name: "Contestação fatal" });
    expect(within(fatal).getByText(/Prazo fatal/)).toBeTruthy();
    expect(within(cartao("Peça sem pressa")).queryByText(/Prazo fatal/)).toBeNull();
  });

  it("tarefa sem responsável e sem vínculo continua na lista", async () => {
    servidor.use(
      lista([
        tarefa({
          descricao: "Tarefa órfã",
          responsavel: undefined,
          clienteId: undefined,
          processoId: undefined,
        }),
      ]),
    );
    montar();
    const artigo = await screen.findByRole("article", { name: "Tarefa órfã" });
    expect(within(artigo).getByText(/Sem responsável/)).toBeTruthy();
  });
});

describe("filtros da lista", () => {
  it("tarefa do agente mostra a origem e o motivo", async () => {
    servidor.use(
      lista([
        tarefa({
          descricao: "Falar do acordo",
          origem: "agente_tarefas",
          motivo: "Audiência de conciliação em 10 dias",
        }),
      ]),
    );
    montar();
    expect(
      await screen.findByText(/Criada pelo agente — Audiência de conciliação em 10 dias/),
    ).toBeTruthy();
  });

  it("filtros de minhas, status e prazo fatal vão para a API", async () => {
    const pedidos: URLSearchParams[] = [];
    servidor.use(
      http.get("*/v1/tarefas", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams);
        return HttpResponse.json({ itens: [tarefa()], total: 1 });
      }),
    );
    montar();
    await screen.findByText("Protocolar contestação");
    fireEvent.click(screen.getByRole("button", { name: "Minhas" }));
    await waitFor(() => expect(pedidos.some((q) => q.get("responsavel") === "eu")).toBe(true));
    fireEvent.click(screen.getByRole("button", { name: "Pendentes" }));
    await waitFor(() =>
      expect(
        pedidos.some((q) => q.get("status") === "pendente" && q.get("responsavel") === "eu"),
      ).toBe(true),
    );
    fireEvent.click(screen.getByRole("button", { name: "Prazo fatal" }));
    await waitFor(() => expect(pedidos.some((q) => q.get("fatal") === "true")).toBe(true));
  });

  it("a próxima página pede pagina=2", async () => {
    const pedidos: URLSearchParams[] = [];
    servidor.use(
      http.get("*/v1/tarefas", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams);
        return HttpResponse.json({ itens: [tarefa()], total: 60 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Próxima" }));
    await waitFor(() => expect(pedidos.some((q) => q.get("pagina") === "2")).toBe(true));
  });
});

describe("status, ajuda e observações", () => {
  it("inicia, conclui pulando a etapa e reabre para pendente", async () => {
    const estado = { atual: tarefa() };
    servidor.use(
      http.get("*/v1/tarefas", () => HttpResponse.json({ itens: [{ ...estado.atual }], total: 1 })),
      http.put("*/v1/tarefas/:id/status", async ({ request }) => {
        const corpo = (await request.json()) as { status: Tarefa["status"] };
        estado.atual = {
          ...estado.atual,
          status: corpo.status,
          concluidaPor: corpo.status === "concluida" ? ANA : undefined,
          concluidaEm: corpo.status === "concluida" ? "2026-11-01T18:00:00.000Z" : undefined,
        };
        return HttpResponse.json(estado.atual);
      }),
    );
    montar();
    const nome = "Protocolar contestação";
    fireEvent.click(
      await within(await screen.findByRole("article", { name: nome })).findByRole("button", {
        name: "Concluir",
      }),
    );
    expect(await screen.findByText(/Concluída por Ana Lima/)).toBeTruthy();
    fireEvent.click(within(cartao(nome)).getByRole("button", { name: "Reabrir" }));
    fireEvent.click(await within(cartao(nome)).findByRole("button", { name: "Iniciar" }));
    expect(await within(cartao(nome)).findByText("Em andamento")).toBeTruthy();
  });

  it("pede ajuda e a marcação volta na lista", async () => {
    const estado = { atual: tarefa() };
    servidor.use(
      http.get("*/v1/tarefas", () => HttpResponse.json({ itens: [{ ...estado.atual }], total: 1 })),
      http.patch("*/v1/tarefas/:id", async ({ request }) => {
        const corpo = (await request.json()) as { precisaAjuda?: boolean };
        estado.atual = {
          ...estado.atual,
          precisaAjuda: corpo.precisaAjuda ?? estado.atual.precisaAjuda,
        };
        return HttpResponse.json(estado.atual);
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Solicitar ajuda" }));
    expect(await screen.findByRole("button", { name: "Ajuda pedida" })).toBeTruthy();
  });

  it("abre as observações, acrescenta e não oferece editar nem apagar", async () => {
    const itens = [observacao("Liguei, sem resposta")];
    servidor.use(
      lista([tarefa()]),
      http.get("*/v1/tarefas/:id/observacoes", () => HttpResponse.json({ itens: [...itens] })),
      http.post("*/v1/tarefas/:id/observacoes", async ({ request }) => {
        const corpo = (await request.json()) as { texto: string };
        const nova = observacao(corpo.texto, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c21");
        itens.push(nova);
        return HttpResponse.json(nova, { status: 201 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Observações" }));
    expect(await screen.findByText(/Liguei, sem resposta/)).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Adicionar observação"), {
      target: { value: "Cliente confirmou" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText(/Cliente confirmou/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Editar observação" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Apagar observação" })).toBeNull();
  });

  it("?aberto= abre as observações da tarefa sem outro clique", async () => {
    servidor.use(
      lista([tarefa()]),
      http.get("*/v1/tarefas/:id/observacoes", () =>
        HttpResponse.json({ itens: [observacao("Aberta pelo aviso")] }),
      ),
    );
    montar(ID);
    expect(await screen.findByText(/Aberta pelo aviso/)).toBeTruthy();
  });
});

describe("criar tarefa", () => {
  it("cria com Idempotency-Key, sem origem, e a tarefa aparece", async () => {
    const itens: Tarefa[] = [];
    const chaves: (string | null)[] = [];
    let corpo: Record<string, unknown> = {};
    servidor.use(
      equipe(),
      http.get("*/v1/clientes", () =>
        HttpResponse.json({
          itens: [
            {
              id: ID_CLIENTE,
              nome: "Cliente Exemplo",
              area: "civel",
              status: "em_andamento",
              processos: 1,
            },
          ],
          total: 1,
          pagina: 1,
          porPagina: 8,
        }),
      ),
      http.get("*/v1/tarefas", () => HttpResponse.json({ itens: [...itens], total: itens.length })),
      http.post("*/v1/tarefas", async ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        corpo = (await request.json()) as Record<string, unknown>;
        const nova = tarefa({
          id: ID_OUTRA,
          descricao: String(corpo.descricao),
          clienteId: typeof corpo.clienteId === "string" ? corpo.clienteId : undefined,
        });
        itens.unshift(nova);
        return HttpResponse.json(nova, { status: 201 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Nova tarefa" }));
    const dialogo = screen.getByRole("dialog");
    fireEvent.change(within(dialogo).getByLabelText("Descrição *"), {
      target: { value: "Juntar procuração" },
    });
    fireEvent.change(within(dialogo).getByLabelText("Cliente (opcional)"), {
      target: { value: "Cliente" },
    });
    fireEvent.click(await within(dialogo).findByRole("button", { name: "Cliente Exemplo" }));
    fireEvent.click(within(dialogo).getByRole("button", { name: "Criar tarefa" }));
    expect(await screen.findByText("Juntar procuração")).toBeTruthy();
    expect(chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
    expect(corpo).toMatchObject({
      descricao: "Juntar procuração",
      clienteId: ID_CLIENTE,
      responsavelId: ID_ANA,
    });
    expect(corpo).not.toHaveProperty("origem");
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("editar e validar", () => {
  it("descrição vazia avisa no campo e o 422 da API também", async () => {
    const chaves: (string | null)[] = [];
    servidor.use(
      equipe(),
      lista([]),
      http.post("*/v1/tarefas", ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        return HttpResponse.json(
          { status: 422, title: "Descrição deve ter de 1 a 500 caracteres" },
          { status: 422 },
        );
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Nova tarefa" }));
    const dialogo = screen.getByRole("dialog");
    fireEvent.click(within(dialogo).getByRole("button", { name: "Criar tarefa" }));
    expect(within(dialogo).getByText("Descreva a tarefa")).toBeTruthy();
    expect(chaves).toHaveLength(0);
    fireEvent.change(within(dialogo).getByLabelText("Descrição *"), { target: { value: "x" } });
    fireEvent.click(within(dialogo).getByRole("button", { name: "Criar tarefa" }));
    expect(
      await within(dialogo).findByText("Descrição deve ter de 1 a 500 caracteres"),
    ).toBeTruthy();
    fireEvent.click(within(dialogo).getByRole("button", { name: "Criar tarefa" }));
    await waitFor(() => expect(chaves).toHaveLength(2));
    expect(chaves[0]).toBe(chaves[1]);
  });

  it("edita a descrição e apaga a tarefa", async () => {
    const estado = { itens: [tarefa()] };
    servidor.use(
      equipe(),
      http.get("*/v1/tarefas", () =>
        HttpResponse.json({
          itens: estado.itens.map((item) => ({ ...item })),
          total: estado.itens.length,
        }),
      ),
      http.patch("*/v1/tarefas/:id", async ({ request }) => {
        const corpo = (await request.json()) as { descricao?: string };
        const atual = estado.itens[0];
        if (atual === undefined) return new HttpResponse(null, { status: 404 });
        estado.itens = [{ ...atual, descricao: corpo.descricao ?? atual.descricao }];
        return HttpResponse.json(estado.itens[0]);
      }),
      http.delete("*/v1/tarefas/:id", () => {
        estado.itens = [];
        return new HttpResponse(null, { status: 204 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Editar" }));
    fireEvent.change(screen.getByLabelText("Descrição"), {
      target: { value: "Juntar procuração" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByText("Juntar procuração")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apagar" }));
    fireEvent.click(screen.getByRole("button", { name: "Apagar tarefa" }));
    expect(await screen.findByText("Nenhuma tarefa")).toBeTruthy();
  });
});
