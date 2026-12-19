import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { LinhaDoLote, Lote } from "../api/lotes";
import { AbaDoLote } from "./aba-do-lote";
import { TelaDoLote } from "./tela-do-lote";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CLIENTES = [
  {
    id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10",
    nome: "Cliente Um",
    canal: "whatsapp",
  },
  {
    id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c12",
    nome: "Cliente Dois",
    canal: "whatsapp",
  },
];
const MODELO = {
  id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c20",
  nome: "Notificação extrajudicial",
  criadoEm: "2026-11-01T12:00:00Z",
  arquivo: {
    id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c21",
    nome: "notificacao.docx",
  },
};
const PLANILHA = {
  id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c30",
  nomeArquivo: "destinatarios.csv",
  colunas: ["nome", "cpf"],
  linhas: 5,
  amostra: [{ nome: "Pessoa de exemplo", cpf: "000.000.000-00" }],
  criadoEm: "2026-11-06T12:00:00Z",
};

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

function lote(parcial: Partial<Lote>): Lote {
  return {
    id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c40",
    tipo: "analise",
    titulo: "Carteira de revisionais",
    instrucao: "Avalie o risco",
    estado: "concluido",
    minutas: [],
    criadoEm: "2026-11-06T12:00:00Z",
    ...parcial,
  };
}

function linha(parcial: Partial<LinhaDoLote>): LinhaDoLote {
  return { numero: 1, estado: "pronta", valores: {}, ...parcial };
}

function problema(status: number, detail?: string, title = "erro") {
  return HttpResponse.json(
    { status, title, ...(detail === undefined ? {} : { detail }) },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );
}

function escolherTipo(rotulo: string) {
  fireEvent.click(screen.getByRole("radio", { name: new RegExp(rotulo) }));
}

async function incluirClientes() {
  fireEvent.change(screen.getByLabelText(/Clientes/), {
    target: { value: "Cliente" },
  });
  for (const nome of ["Cliente Um", "Cliente Dois"]) {
    const item = await screen.findByText(nome);
    const botao = item.parentElement?.querySelector("button");
    if (botao === null || botao === undefined)
      throw new Error("sem botão Incluir");
    fireEvent.click(botao);
  }
}

function preencherAnalise() {
  const coluna = screen.getByLabelText(/Colunas da tabela/);
  for (const c of ["Risco", "Prazo"]) {
    fireEvent.change(coluna, { target: { value: c } });
    fireEvent.click(screen.getByRole("button", { name: "Incluir coluna" }));
  }
  fireEvent.change(screen.getByLabelText("Título"), {
    target: { value: "Carteira" },
  });
  fireEvent.change(screen.getByLabelText("Instrução"), {
    target: { value: "Avalie o risco" },
  });
}

describe("Aba Lote: Análise em lote", () => {
  it("pede com clientes, colunas e instrução e abre o lote", async () => {
    let corpo: Record<string, unknown> = {};
    const aoAbrirLote = vi.fn();
    servidor.use(
      http.get("*/v1/contatos", () => HttpResponse.json({ itens: CLIENTES })),
      http.post("*/v1/lotes", async ({ request }) => {
        corpo = (await request.json()) as Record<string, unknown>;
        return HttpResponse.json(lote({ estado: "gerando" }), { status: 202 });
      }),
    );
    montar(<AbaDoLote aoAbrirLote={aoAbrirLote} />);
    escolherTipo("Análise em lote");
    await incluirClientes();
    expect(screen.queryByText(/· molde/)).toBeNull();
    preencherAnalise();
    fireEvent.change(screen.getByLabelText(/Colunas da tabela/), {
      target: { value: "risco" },
    });
    expect(screen.getByText("Essa coluna já está na tabela.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Gerar as análises" }));
    await waitFor(() => expect(aoAbrirLote).toHaveBeenCalledWith(lote({}).id));
    expect(corpo).toMatchObject({
      tipo: "analise",
      colunas: ["Risco", "Prazo"],
      contatoIds: CLIENTES.map((c) => c.id),
      instrucao: "Avalie o risco",
    });
  });

  it("422 do servidor aparece perto do botão", async () => {
    servidor.use(
      http.get("*/v1/contatos", () => HttpResponse.json({ itens: CLIENTES })),
      http.post("*/v1/lotes", () => problema(422)),
    );
    montar(<AbaDoLote aoAbrirLote={() => {}} />);
    escolherTipo("Análise em lote");
    await incluirClientes();
    preencherAnalise();
    fireEvent.click(screen.getByRole("button", { name: "Gerar as análises" }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Confira os clientes (2 a 50), as colunas (até 10, sem repetir) e a instrução.",
    );
  });
});

describe("Aba Lote: Mala direta", () => {
  function servirMala(pedido: Parameters<typeof http.post>[1]) {
    servidor.use(
      http.get("*/v1/modelos-peca", () =>
        HttpResponse.json({ itens: [MODELO] }),
      ),
      http.post("*/v1/lotes/planilhas", () =>
        HttpResponse.json(PLANILHA, { status: 201 }),
      ),
      http.post("*/v1/lotes", pedido),
    );
  }

  async function prepararMala() {
    montar(<AbaDoLote aoAbrirLote={() => {}} />);
    escolherTipo("Mala direta");
    const modelo = await screen.findByRole("option", { name: MODELO.nome });
    fireEvent.change(screen.getByLabelText("Modelo de peça"), {
      target: { value: modelo.getAttribute("value") },
    });
    const arquivo = new File(["nome;cpf\n"], "destinatarios.csv", {
      type: "text/csv",
    });
    fireEvent.change(screen.getByLabelText("Enviar planilha"), {
      target: { files: [arquivo] },
    });
    expect(await screen.findByText("destinatarios.csv")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Título"), {
      target: { value: "Notificações" },
    });
  }

  it("mostra colunas e amostra e manda modelo e planilha", async () => {
    let corpo: Record<string, unknown> = {};
    servirMala(async ({ request }) => {
      corpo = (await request.json()) as Record<string, unknown>;
      return HttpResponse.json(lote({ tipo: "mala_direta" }), { status: 202 });
    });
    await prepararMala();
    expect(screen.getByRole("columnheader", { name: "cpf" })).toBeTruthy();
    expect(screen.getByText("Pessoa de exemplo")).toBeTruthy();
    expect(screen.getByText("Mostrando a primeira linha.")).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Gerar os documentos" }),
    );
    await waitFor(() =>
      expect(corpo).toMatchObject({
        tipo: "mala_direta",
        modeloId: MODELO.id,
        planilhaId: PLANILHA.id,
      }),
    );
    expect(corpo).not.toHaveProperty("contatoIds");
  });

  it("422: campos do modelo que faltam na planilha, nada gerado", async () => {
    const detalhe =
      "o modelo usa campos que não são colunas da planilha: endereco, cep";
    servirMala(() =>
      problema(422, detalhe, "campos do modelo fora da planilha"),
    );
    await prepararMala();
    fireEvent.click(
      screen.getByRole("button", { name: "Gerar os documentos" }),
    );
    expect(
      await screen.findByText("Nenhum documento foi gerado."),
    ).toBeTruthy();
    expect(screen.getByText(detalhe)).toBeTruthy();
  });

  it("planilha recusada mostra o motivo do servidor", async () => {
    servidor.use(
      http.get("*/v1/modelos-peca", () => HttpResponse.json({ itens: [] })),
      http.post("*/v1/lotes/planilhas", () =>
        problema(422, "a planilha tem mais de 200 linhas"),
      ),
    );
    montar(<AbaDoLote aoAbrirLote={() => {}} />);
    escolherTipo("Mala direta");
    expect(await screen.findByText(/Nenhum modelo de peça ainda/)).toBeTruthy();
    const arquivo = new File(["x"], "grande.xlsx");
    fireEvent.change(screen.getByLabelText("Enviar planilha"), {
      target: { files: [arquivo] },
    });
    expect(
      await screen.findByText("a planilha tem mais de 200 linhas"),
    ).toBeTruthy();
  });
});

describe("TelaDoLote: análise", () => {
  const gerando = lote({
    estado: "gerando",
    colunas: ["Risco"],
    linhas: [
      linha({
        contatoNome: "Cliente Um",
        minutaId: "m1",
        valores: { Risco: "baixo" },
      }),
      linha({ numero: 2, contatoNome: "Cliente Dois", estado: "gerando" }),
      linha({
        numero: 3,
        contatoNome: "Cliente Três",
        estado: "falhou",
        motivo:
          "Sem documento lido: o processo deste contato não tem documento pronto para analisar.",
      }),
    ],
  });

  it("uma linha por cliente, resposta por coluna, estado e Abrir análise", async () => {
    const aoAbrir = vi.fn();
    servidor.use(http.get("*/v1/lotes/:id", () => HttpResponse.json(gerando)));
    montar(
      <TelaDoLote loteId={gerando.id} aoAbrir={aoAbrir} aoVoltar={() => {}} />,
    );
    expect(
      await screen.findByText("Análise em lote: Carteira de revisionais"),
    ).toBeTruthy();
    expect(screen.getByText("Gerando as análises · 3 clientes")).toBeTruthy();
    expect(screen.getByRole("columnheader", { name: "Risco" })).toBeTruthy();
    expect(screen.getByText("baixo")).toBeTruthy();
    expect(screen.getByText(/Sem documento lido/)).toBeTruthy();
    expect(
      screen.getByText("1 de 3 prontas · 1 gerando · 1 não geradas"),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Abrir análise" }));
    expect(aoAbrir).toHaveBeenCalledWith("m1");
  });

  it("relê enquanto gera e baixa a planilha", { timeout: 20000 }, async () => {
    const pronto = lote({
      colunas: ["Risco"],
      linhas: [linha({ contatoNome: "Cliente Um" })],
    });
    let leituras = 0;
    URL.createObjectURL = vi.fn(() => "blob:planilha");
    URL.revokeObjectURL = vi.fn();
    servidor.use(
      http.get("*/v1/lotes/:id", () => {
        leituras += 1;
        return HttpResponse.json(leituras === 1 ? gerando : pronto);
      }),
      http.get("*/v1/lotes/:id/planilha", () =>
        HttpResponse.text("Contato;Risco;Situação", {
          headers: {
            "Content-Disposition": 'attachment; filename="analise-lote-1.csv"',
          },
        }),
      ),
    );
    montar(
      <TelaDoLote loteId={gerando.id} aoAbrir={() => {}} aoVoltar={() => {}} />,
    );
    expect(
      await screen.findByText("Concluído · 1 clientes", {}, { timeout: 10000 }),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Baixar planilha" }));
    await waitFor(() => expect(URL.createObjectURL).toHaveBeenCalled());
  });
});

describe("TelaDoLote: mala direta", () => {
  const mala = lote({
    tipo: "mala_direta",
    colunas: ["nome", "cpf"],
    linhas: [
      linha({ valores: { nome: "Pessoa A", cpf: "1" } }),
      linha({
        numero: 2,
        estado: "erro",
        motivo: "a coluna cpf está vazia",
        valores: {},
      }),
    ],
  });

  it("linha com erro diz o motivo; baixa o .docx da linha", async () => {
    let pedida = "";
    URL.createObjectURL = vi.fn(() => "blob:docx");
    URL.revokeObjectURL = vi.fn();
    servidor.use(
      http.get("*/v1/lotes/:id", () => HttpResponse.json(mala)),
      http.get("*/v1/lotes/:id/linhas/:numero/docx", ({ params }) => {
        pedida = String(params.numero);
        return HttpResponse.arrayBuffer(new ArrayBuffer(4));
      }),
    );
    montar(
      <TelaDoLote loteId={mala.id} aoAbrir={() => {}} aoVoltar={() => {}} />,
    );
    expect(
      await screen.findByText("Mala direta: Carteira de revisionais"),
    ).toBeTruthy();
    expect(screen.getByText("a coluna cpf está vazia")).toBeTruthy();
    expect(
      screen.getByText("1 pronta · 1 com erro (ficam fora do .zip)"),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Baixar .docx da linha 2" }),
    ).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: "Baixar .docx da linha 1" }),
    );
    await waitFor(() => expect(pedida).toBe("1"));
  });

  it("Baixar todos com 409 mostra a frase do servidor", async () => {
    servidor.use(
      http.get("*/v1/lotes/:id", () => HttpResponse.json(mala)),
      http.get("*/v1/lotes/:id/documentos", () =>
        problema(409, "Nenhuma linha ficou pronta para gerar o documento."),
      ),
    );
    montar(
      <TelaDoLote loteId={mala.id} aoAbrir={() => {}} aoVoltar={() => {}} />,
    );
    fireEvent.click(
      await screen.findByRole("button", { name: "Baixar todos (.zip)" }),
    );
    expect(
      await screen.findByText(
        "Nenhuma linha ficou pronta para gerar o documento.",
      ),
    ).toBeTruthy();
  });

  it("erro ao ler o lote oferece tentar de novo", async () => {
    servidor.use(http.get("*/v1/lotes/:id", () => problema(500)));
    montar(
      <TelaDoLote loteId={mala.id} aoAbrir={() => {}} aoVoltar={() => {}} />,
    );
    expect(
      await screen.findByText("Não foi possível ler o lote."),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
