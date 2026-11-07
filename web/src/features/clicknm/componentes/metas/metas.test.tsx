import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { PESSOA } from "../../teste/dados";
import { ALVO_NUMERO, ALVO_SIM_NAO, ALVOS, META, PASTA_DE_METAS, meta } from "../../teste/metas";
import { TelaDeMetas } from "./tela-de-metas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const PASTA = {
  id: PASTA_DE_METAS,
  nome: "Metas do trimestre",
  ordem: 0,
  criadoEm: "2026-11-01T12:00:00Z",
};

function base(metas = [meta()]): { handlers: RequestHandler[]; buscas: string[] } {
  const buscas: string[] = [];
  return {
    buscas,
    handlers: [
      http.get("*/v1/clicknm/metas/pastas", () => HttpResponse.json({ itens: [PASTA] })),
      http.get("*/v1/clicknm/metas", ({ request }) => {
        buscas.push(new URL(request.url).search);
        return HttpResponse.json({ itens: metas });
      }),
      http.get("*/v1/clicknm/metas/:id", () => HttpResponse.json(meta({ alvos: ALVOS }))),
      http.get("*/v1/usuarios", () =>
        HttpResponse.json({ itens: [{ id: PESSOA, nome: "Pessoa exemplo", papel: "atendente" }] }),
      ),
    ],
  };
}

function montar(handlers: RequestHandler[], podeGerir = true) {
  servidor.use(...handlers);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeMetas podeGerir={podeGerir} />
    </QueryClientProvider>,
  );
}

async function abrirMeta() {
  fireEvent.click(await screen.findByRole("button", { name: /Abrir meta 7/ }));
  return screen.findByRole("list", { name: "Alvos" });
}

describe("metas: cartões e pastas", () => {
  it("cartão mostra número, nome, progresso, prazo e donos", async () => {
    const { handlers } = base();
    montar(handlers);
    // primeiro teste do arquivo: a primeira montagem é lenta
    const cartao = await screen.findByRole(
      "button",
      { name: /Abrir meta 7 Meta exemplo/ },
      { timeout: 5000 },
    );
    expect(within(cartao).getByText("#7")).toBeTruthy();
    expect(within(cartao).getByText("42%")).toBeTruthy();
    expect(within(cartao).getByText("Prazo 31/12/2026")).toBeTruthy();
    expect(within(cartao).getByText("Pessoa exemplo")).toBeTruthy();
  });

  it("filtra pela pasta e pelas arquivadas", async () => {
    const { handlers, buscas } = base();
    montar(handlers);
    fireEvent.click(await screen.findByRole("button", { name: "Metas do trimestre" }));
    await waitFor(() => expect(buscas).toContain(`?pastaId=${PASTA_DE_METAS}`));
    fireEvent.click(screen.getByRole("checkbox", { name: "Só as arquivadas" }));
    await waitFor(() => expect(buscas).toContain(`?pastaId=${PASTA_DE_METAS}&arquivadas=true`));
    fireEvent.click(screen.getByRole("button", { name: "Sem pasta" }));
    await waitFor(() => expect(buscas).toContain("?semPasta=true&arquivadas=true"));
  });

  it("sem meta diz isso; erro oferece tentar de novo", async () => {
    const { handlers } = base([]);
    montar(handlers);
    expect(await screen.findByText("Nenhuma meta aqui")).toBeTruthy();
    servidor.use(http.get("*/v1/clicknm/metas", () => HttpResponse.json({}, { status: 500 })));
    fireEvent.click(screen.getByRole("button", { name: "Sem pasta" }));
    expect(await screen.findByText("Não foi possível carregar as metas.")).toBeTruthy();
  });
});

describe("metas: escrita de pastas e metas", () => {
  it("atendente não vê renomear nem apagar pasta", async () => {
    const { handlers } = base();
    montar(handlers, false);
    expect(await screen.findByRole("button", { name: "Metas do trimestre" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Renomear Metas do trimestre" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Apagar Metas do trimestre" })).toBeNull();
  });

  it("cria, renomeia e apaga a pasta", async () => {
    const pedidos: string[] = [];
    const { handlers } = base();
    montar([
      ...handlers,
      http.post("*/v1/clicknm/metas/pastas", async ({ request }) => {
        pedidos.push(`POST ${JSON.stringify(await request.json())}`);
        return HttpResponse.json(PASTA, { status: 201 });
      }),
      http.patch("*/v1/clicknm/metas/pastas/:id", async ({ request }) => {
        pedidos.push(`PATCH ${JSON.stringify(await request.json())}`);
        return HttpResponse.json(PASTA);
      }),
      http.delete("*/v1/clicknm/metas/pastas/:id", () => {
        pedidos.push("DELETE");
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    fireEvent.change(await screen.findByRole("textbox", { name: "Nome da pasta nova" }), {
      target: { value: "Metas do ano" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar pasta" }));
    fireEvent.click(await screen.findByRole("button", { name: "Renomear Metas do trimestre" }));
    fireEvent.change(screen.getByRole("textbox", { name: "Novo nome de Metas do trimestre" }), {
      target: { value: "Trimestre 4" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gravar nome" }));
    fireEvent.click(await screen.findByRole("button", { name: "Apagar Metas do trimestre" }));
    await waitFor(() =>
      expect(pedidos).toEqual([
        'POST {"nome":"Metas do ano"}',
        'PATCH {"nome":"Trimestre 4"}',
        "DELETE",
      ]),
    );
  });

  it("422 do criar meta fica embaixo do campo dos donos", async () => {
    const { handlers } = base();
    montar([
      ...handlers,
      http.post("*/v1/clicknm/metas", () =>
        HttpResponse.json({ title: "Dono fora do escritório", detail: "donoIds" }, { status: 422 }),
      ),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Criar meta" }));
    fireEvent.change(screen.getByRole("textbox", { name: "Nome da meta" }), {
      target: { value: "Fechar 20 contratos" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar meta" }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Dono fora do escritório",
    );
  });
});

describe("metas: meta aberta e alvos", () => {
  it("mostra os alvos com o progresso; Atualizar só no manual; histórico do alvo", async () => {
    const { handlers } = base();
    montar(handlers);
    const alvos = await abrirMeta();
    const numero = within(alvos).getByRole("listitem", { name: "Petições protocoladas" });
    expect(within(numero).getByText("5 petições de 10 petições")).toBeTruthy();
    expect(within(numero).getByText("50%")).toBeTruthy();
    expect(within(numero).getByText("Semana fechada")).toBeTruthy();
    expect(within(numero).getByText("05/11/2026, 12:30")).toBeTruthy();
    const tarefas = within(alvos).getByRole("listitem", { name: "Tarefas do mutirão" });
    expect(within(tarefas).getByText("3 de 4 tarefas concluídas")).toBeTruthy();
    expect(within(tarefas).queryByRole("button", { name: "Atualizar" })).toBeNull();
  });

  it("Atualizar grava o valor e a nota; sim/não grava feito", async () => {
    const corpos: unknown[] = [];
    const { handlers } = base();
    montar([
      ...handlers,
      http.post("*/v1/clicknm/metas/alvos/:id/atualizar", async ({ request, params }) => {
        corpos.push([params.id, await request.json()]);
        return HttpResponse.json(ALVOS[0]);
      }),
    ]);
    const alvos = await abrirMeta();
    const numero = within(alvos).getByRole("listitem", { name: "Petições protocoladas" });
    fireEvent.click(within(numero).getByRole("button", { name: "Atualizar" }));
    fireEvent.change(within(numero).getByRole("textbox", { name: "Valor atual" }), {
      target: { value: "7,5" },
    });
    fireEvent.change(within(numero).getByRole("textbox", { name: "Nota da atualização" }), {
      target: { value: "Mais duas" },
    });
    fireEvent.click(within(numero).getByRole("button", { name: "Gravar atualização" }));
    const simNao = within(alvos).getByRole("listitem", { name: "Contrato assinado" });
    fireEvent.click(within(simNao).getByRole("button", { name: "Atualizar" }));
    fireEvent.click(within(simNao).getByRole("checkbox", { name: "Feito" }));
    fireEvent.click(within(simNao).getByRole("button", { name: "Gravar atualização" }));
    await waitFor(() =>
      expect(corpos).toEqual([
        [ALVO_NUMERO, { atual: 7.5, nota: "Mais duas" }],
        [ALVO_SIM_NAO, { feito: true }],
      ]),
    );
  });
});

describe("metas: erros do alvo", () => {
  it("403 ao atualizar diz que só os donos editam; o reenvio leva a mesma Idempotency-Key", async () => {
    const chaves: (string | null)[] = [];
    const { handlers } = base();
    montar([
      ...handlers,
      http.post("*/v1/clicknm/metas/alvos/:id/atualizar", ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        return HttpResponse.json({ title: "Proibido" }, { status: 403 });
      }),
    ]);
    const alvos = await abrirMeta();
    const simNao = within(alvos).getByRole("listitem", { name: "Contrato assinado" });
    fireEvent.click(within(simNao).getByRole("button", { name: "Atualizar" }));
    fireEvent.click(within(simNao).getByRole("button", { name: "Gravar atualização" }));
    expect(await within(simNao).findByText(/Só os donos editam/)).toBeTruthy();
    fireEvent.click(within(simNao).getByRole("button", { name: "Gravar atualização" }));
    await waitFor(() => expect(chaves).toHaveLength(2));
    expect(chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
    expect(chaves[1]).toBe(chaves[0]);
  });

  it("cria alvo de moeda; o 422 do alvo fica embaixo do campo", async () => {
    const corpos: unknown[] = [];
    const { handlers } = base();
    montar([
      ...handlers,
      http.post(`*/v1/clicknm/metas/${META}/alvos`, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(
          { title: "Alvo igual ao início", detail: "alvo" },
          { status: 422 },
        );
      }),
    ]);
    await abrirMeta();
    fireEvent.click(screen.getByRole("button", { name: "Adicionar alvo" }));
    const form = screen.getByRole("form", { name: "Alvo novo" });
    fireEvent.change(within(form).getByRole("textbox", { name: "Nome do alvo" }), {
      target: { value: "Honorários" },
    });
    fireEvent.change(within(form).getByRole("combobox", { name: "Tipo do alvo" }), {
      target: { value: "moeda" },
    });
    fireEvent.change(within(form).getByRole("textbox", { name: "Valor do alvo" }), {
      target: { value: "50.000,00" },
    });
    fireEvent.click(within(form).getByRole("button", { name: "Criar alvo" }));
    expect(await within(form).findByText("Alvo igual ao início")).toBeTruthy();
    expect(corpos).toEqual([{ nome: "Honorários", tipo: "moeda", alvo: 50000 }]);
  });
});
