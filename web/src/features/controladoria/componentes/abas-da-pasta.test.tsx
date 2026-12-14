import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Honorario, Minuta, Tarefa } from "../api/abas";
import type { Pasta } from "../api/pasta";
import { AbaFinanceiro } from "./aba-financeiro";
import { AbaProducaoJuridica } from "./aba-producao-juridica";
import { providenciaDaLinha } from "./proxima-providencia";
import { Visao360 } from "./visao-360";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-4000-8000-000000000101";
const CONTATO = "00000000-0000-4000-8000-000000000201";
const QUANDO = "2026-10-01T12:00:00Z";

const pasta: Pasta = {
  id: ID,
  nome: "Cliente Exemplo",
  area: "previdenciario",
  status: "em_andamento",
  urgencia: "normal",
  contatos: [{ id: CONTATO, nome: "Maria", canal: "whatsapp" }],
  criadoEm: QUANDO,
  atualizadoEm: QUANDO,
};

// o que a Visão 360º e a Produção Jurídica leem além do que cada teste define
const EXTRAS = [
  http.get("*/v1/processos", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/audiencias", () =>
    HttpResponse.json({ itens: [], total: 0, pagina: 1, porPagina: 20 }),
  ),
  http.get("*/v1/documentos-producao", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/listas/:tipo", () => HttpResponse.json([])),
  http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/clientes/:id/barema", () =>
    HttpResponse.json({ recebidos: 1, total: 1, percentual: 100, itens: [] }),
  ),
];

function montar(handlers: HttpHandler[], tela: ReactNode) {
  servidor.use(...handlers, ...EXTRAS);
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>{tela}</QueryClientProvider>,
  );
}

const tarefa = (extra: Partial<Tarefa>): Tarefa => ({
  id: "00000000-0000-4000-8000-000000000501",
  descricao: "Juntar procuração\ndetalhe",
  prioridade: "media",
  status: "pendente",
  precisaAjuda: false,
  fatal: false,
  origem: "pessoa",
  criadaEm: QUANDO,
  atualizadaEm: QUANDO,
  ...extra,
});

describe("próxima providência da linha (cenários 7 e 39)", () => {
  it("só aparece com documentação completa", () => {
    const completo = { recebidos: 2, total: 2, percentual: 100 };
    expect(
      providenciaDaLinha({ status: "em_andamento", barema: completo }),
    ).toBe("Iniciar Produção Jurídica");
    expect(
      providenciaDaLinha({ status: "pronto_para_protocolo", barema: completo }),
    ).toBe("Protocolar");
    expect(
      providenciaDaLinha({
        status: "em_andamento",
        barema: { recebidos: 1, total: 2, percentual: 50 },
      }),
    ).toBeNull();
    expect(
      providenciaDaLinha({
        status: "em_andamento",
        barema: { recebidos: 0, total: 0 },
      }),
    ).toBeNull();
    expect(
      providenciaDaLinha({ status: "concluido", barema: completo }),
    ).toBeNull();
  });
});

describe("Visão 360º", () => {
  it("monta providência, histórico e compromissos com o que a pasta tem", async () => {
    montar(
      [
        http.get("*/v1/clientes/:id/barema", () =>
          HttpResponse.json({
            recebidos: 1,
            total: 1,
            percentual: 100,
            itens: [
              {
                id: "i1",
                modelo: "Básica",
                rotulo: "RG",
                ordem: 0,
                status: "recebido",
                atualizadoEm: QUANDO,
              },
            ],
          }),
        ),
        http.get("*/v1/clientes/:id/anexos", () =>
          HttpResponse.json({ itens: [] }),
        ),
        http.get("*/v1/tarefas", () =>
          HttpResponse.json({
            itens: [tarefa({ prazo: "2026-11-10T15:00:00Z", fatal: true })],
            total: 1,
          }),
        ),
      ],
      <Visao360 pasta={pasta} />,
    );
    expect(
      await screen.findByText("Juntar procuração", { selector: "strong" }),
    ).toBeTruthy();
    expect(
      await screen.findByText(/0 processo\(s\) · 0 documento\(s\)/),
    ).toBeTruthy();
    expect(screen.getByText(/apta para Produção Jurídica/)).toBeTruthy();
    expect(screen.getByText("Documento conferido: RG")).toBeTruthy();
    expect(screen.getByText("Tarefa criada: Juntar procuração")).toBeTruthy();
    expect(screen.getByText(/10\/11\/2026/)).toBeTruthy();
  });

  it("erro mostra tentar de novo", async () => {
    montar(
      [
        http.get("*/v1/clientes/:id/barema", () =>
          HttpResponse.json({}, { status: 500 }),
        ),
        http.get("*/v1/clientes/:id/anexos", () =>
          HttpResponse.json({ itens: [] }),
        ),
        http.get("*/v1/tarefas", () =>
          HttpResponse.json({ itens: [], total: 0 }),
        ),
      ],
      <Visao360 pasta={pasta} />,
    );
    expect(
      await screen.findByRole("button", { name: "Tentar de novo" }),
    ).toBeTruthy();
  });
});

describe("aba Produção Jurídica", () => {
  it("lista as peças do contato ligado", async () => {
    const minuta: Minuta = {
      id: "m1",
      contatoId: CONTATO,
      titulo: "Petição inicial BPC",
      instrucao: "",
      documentoIds: [],
      estado: "pronta",
      versaoAtual: 1,
      criadaEm: QUANDO,
      atualizadaEm: QUANDO,
    };
    montar(
      [http.get("*/v1/minutas", () => HttpResponse.json({ itens: [minuta] }))],
      <AbaProducaoJuridica pasta={pasta} />,
    );
    expect(await screen.findByText("Petição inicial BPC")).toBeTruthy();
    expect(screen.getByText("Pronta")).toBeTruthy();
  });

  it("Iniciar Produção Jurídica cria a tarefa da pasta (item 15)", async () => {
    const corpos: unknown[] = [];
    montar(
      [
        http.get("*/v1/minutas", () => HttpResponse.json({ itens: [] })),
        http.post("*/v1/tarefas", async ({ request }) => {
          corpos.push(await request.json());
          return HttpResponse.json(tarefa({}), { status: 201 });
        }),
      ],
      <AbaProducaoJuridica pasta={pasta} />,
    );
    const botao = await screen.findByRole("button", {
      name: "Iniciar Produção Jurídica",
    });
    await waitFor(() =>
      expect((botao as HTMLButtonElement).disabled).toBe(false),
    );
    fireEvent.click(botao);
    fireEvent.change(screen.getByLabelText("Tipo da demanda"), {
      target: { value: "BPC" },
    });
    fireEvent.click(
      screen.getByRole("button", { name: "Criar tarefa da produção" }),
    );
    expect(
      await screen.findByText(/tarefa criada para o responsável/),
    ).toBeTruthy();
    expect(corpos).toEqual([
      {
        descricao: "Produção Jurídica — BPC (Cliente Exemplo)",
        prioridade: "media",
        clienteId: ID,
      },
    ]);
  });

  it("sem contato ligado pede para ligar", () => {
    montar([], <AbaProducaoJuridica pasta={{ ...pasta, contatos: [] }} />);
    expect(screen.getByText("Nenhum contato ligado")).toBeTruthy();
  });
});

describe("aba Financeiro", () => {
  it("filtra pelo cliente no servidor e marca parcela vencida", async () => {
    let filtro: string | null = null;
    const honorario: Honorario = {
      id: "h1",
      contato: { id: CONTATO, nome: "Maria" },
      descricao: "Ação previdenciária",
      valorTotalCentavos: 100000,
      forma: "parcelado",
      situacao: "ativo",
      criadoEm: QUANDO,
      parcelas: [
        {
          id: "p1",
          numero: 1,
          valorCentavos: 50000,
          vencimento: "2026-10-01",
          situacao: "aberta",
          vencida: true,
        },
      ],
    };
    montar(
      [
        http.get("*/v1/honorarios", ({ request }) => {
          filtro = new URL(request.url).searchParams.get("cliente");
          return HttpResponse.json({ itens: [honorario], total: 1 });
        }),
      ],
      <AbaFinanceiro pastaId={ID} />,
    );
    expect(await screen.findByText("Ação previdenciária")).toBeTruthy();
    expect(screen.getByText("1 parcela vencida")).toBeTruthy();
    expect(filtro).toBe(ID);
  });

  it("vazio diz que não há honorário", async () => {
    montar(
      [
        http.get("*/v1/honorarios", () =>
          HttpResponse.json({ itens: [], total: 0 }),
        ),
      ],
      <AbaFinanceiro pastaId={ID} />,
    );
    expect(
      await screen.findByText("Nenhum honorário nesta pasta"),
    ).toBeTruthy();
  });
});
