import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { Alteracao } from "../api/alteracoes";
import type { Citacao } from "../api/citacoes";
import type { Minuta } from "../api/minuta";
import { EditorDaMinuta } from "./editor-da-minuta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const RESPOSTA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c21";
const ALT = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c31";

const doc = (texto: string) => ({
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [
        {
          type: "text",
          text: "Dos fatos (exemplo). REsp 1.234.567/SP [CONFERIR]",
        },
      ],
    },
    { type: "paragraph", content: [{ type: "text", text: texto }] },
  ],
});

function minuta(
  versaoAtual = 1,
  texto = "O autor pede danos morais e materiais.",
): Minuta {
  return {
    id: ID,
    contatoId: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10",
    titulo: "Inicial (exemplo)",
    instrucao: "",
    documentoIds: [],
    estado: "pronta",
    modo: "minuta",
    versaoAtual,
    conteudo: doc(texto),
    criadaEm: "2026-11-06T13:00:00Z",
    atualizadaEm: "2026-11-06T13:00:00Z",
  };
}

function alteracao(estado: Alteracao["estado"] = "pendente"): Alteracao {
  return {
    id: ALT,
    mensagemId: RESPOSTA,
    versaoBase: 1,
    paragrafo: 2,
    antes: "danos morais e materiais",
    depois: "danos morais",
    estado,
    criadaEm: "2026-11-06T13:10:00Z",
  };
}

const conversa = (alteracoes: Alteracao[]) => ({
  minutaId: ID,
  respondendo: false,
  mensagens: [
    {
      id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c20",
      papel: "usuario",
      texto: "Tire os materiais",
      estado: "enviada",
      criadaEm: "2026-11-06T13:09:00Z",
    },
    {
      id: RESPOSTA,
      papel: "assistente",
      texto: "Tirei os danos materiais.",
      estado: "respondida",
      alteracoes,
      criadaEm: "2026-11-06T13:10:00Z",
    },
  ],
});

// serve o editor com uma alteração pendente; `estado.versao` sobe quando o servidor grava versão nova
function servir() {
  const estado = { versao: 1, alteracao: alteracao(), leiturasDeAlteracoes: 0 };
  servidor.use(
    http.get("*/v1/minutas/:id", () =>
      HttpResponse.json(
        estado.versao === 1
          ? minuta()
          : minuta(2, "O autor pede danos morais."),
      ),
    ),
    http.get("*/v1/timbrado", () => new HttpResponse(null, { status: 404 })),
    http.get("*/v1/minutas/:id/conversa", () =>
      HttpResponse.json(conversa([estado.alteracao])),
    ),
    http.get("*/v1/minutas/:id/alteracoes", () => {
      estado.leiturasDeAlteracoes++;
      return HttpResponse.json({ itens: [estado.alteracao] });
    }),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <EditorDaMinuta minutaId={ID} />
    </QueryClientProvider>,
  );
  return estado;
}

const texto = () => document.querySelector(".ProseMirror")?.textContent ?? "";

async function abrir(aba: string) {
  fireEvent.click(await screen.findByRole("tab", { name: new RegExp(aba) }));
}

describe("chat do documento", () => {
  it("marca a alteração no texto e aceitar traz a versão nova", async () => {
    const estado = servir();
    await waitFor(() =>
      expect(
        document.querySelector(".ProseMirror del.alteracao-removida")
          ?.textContent,
      ).toBe("danos morais e materiais"),
    );
    expect(
      document.querySelector(".ProseMirror ins.alteracao-inserida")
        ?.textContent,
    ).toBe("danos morais");
    let decisao = "";
    servidor.use(
      http.put("*/v1/minutas/:id/alteracoes/:aid", async ({ request }) => {
        decisao = ((await request.json()) as { decisao: string }).decisao;
        estado.versao = 2;
        estado.alteracao = alteracao("aceita");
        return HttpResponse.json({
          alteracao: estado.alteracao,
          versaoAtual: 2,
        });
      }),
    );
    await abrir("Chat do documento");
    expect(await screen.findByText("Tirei os danos materiais.")).toBeTruthy();
    expect(screen.getByText("1 alteração pendente")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Aceitar" }));
    await waitFor(() =>
      expect(texto()).toContain("O autor pede danos morais."),
    );
    expect(decisao).toBe("aceitar");
    await waitFor(() =>
      expect(
        document.querySelector(".ProseMirror .alteracao-removida"),
      ).toBeNull(),
    );
    expect(
      await screen.findByText(/Alteração · parágrafo 2 · Aceita/),
    ).toBeTruthy();
  });

  it("409 ao aceitar recarrega as alterações e avisa", async () => {
    const estado = servir();
    servidor.use(
      http.put("*/v1/minutas/:id/alteracoes/:aid", () => {
        estado.alteracao = alteracao("vencida");
        return HttpResponse.json(
          { status: 409, title: "vencida" },
          { status: 409 },
        );
      }),
    );
    await abrir("Chat do documento");
    fireEvent.click(await screen.findByRole("button", { name: "Aceitar" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "A minuta mudou depois da proposta",
    );
    expect(
      await screen.findByText(/Vencida: a minuta mudou antes da decisão/),
    ).toBeTruthy();
    expect(estado.leiturasDeAlteracoes).toBeGreaterThan(1);
  });

  it("Recusar todas manda a decisão e com texto não salvo Aceitar fica travado", async () => {
    servir();
    let corpo = {};
    servidor.use(
      http.post(
        "*/v1/minutas/:id/alteracoes/decidir-todas",
        async ({ request }) => {
          corpo = (await request.json()) as object;
          return HttpResponse.json({ decididas: 1, versaoAtual: 1 });
        },
      ),
    );
    await abrir("Chat do documento");
    fireEvent.click(
      await screen.findByRole("button", { name: "Recusar todas" }),
    );
    await waitFor(() => expect(corpo).toEqual({ decisao: "recusar" }));
    document.querySelector(".ProseMirror p")?.append(" novo");
    await waitFor(() =>
      expect(
        screen
          .getByRole("button", { name: "Aceitar todas" })
          .hasAttribute("disabled"),
      ).toBe(true),
    );
    expect(screen.getByText(/Salve a minuta antes de aceitar/)).toBeTruthy();
  });
});

describe("pedido no chat do documento", () => {
  it("manda o pedido com chave de idempotência", async () => {
    servir();
    let corpo: { texto?: string; chaveIdempotencia?: string } = {};
    servidor.use(
      http.post("*/v1/minutas/:id/conversa", async ({ request }) => {
        corpo = (await request.json()) as typeof corpo;
        return HttpResponse.json(
          { ...conversa([]), respondendo: true },
          { status: 202 },
        );
      }),
    );
    await abrir("Chat do documento");
    fireEvent.change(await screen.findByLabelText("Pedido sobre a minuta"), {
      target: { value: "Encurte o tópico 2" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Mandar pedido" }));
    await waitFor(() => expect(corpo.texto).toBe("Encurte o tópico 2"));
    expect(corpo.chaveIdempotencia).toMatch(/^[0-9a-f-]{36}$/);
  });
});

const CITACOES: Citacao[] = [
  {
    id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c41",
    versao: 1,
    texto: "art. 186 do Código Civil",
    tipo: "lei",
    norma: "CC",
    numero: "Art. 186",
    estado: "conferida",
  },
  {
    id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c42",
    versao: 1,
    texto: "REsp 1.234.567/SP",
    tipo: "jurisprudencia",
    estado: "conferir",
    motivo: "sem fonte no contexto",
  },
];

describe("citações e PDF", () => {
  it("lista as citações, a de conferir primeiro, e conferir manda a versão base", async () => {
    servir();
    let base = 0;
    servidor.use(
      http.get("*/v1/minutas/:id/citacoes", () =>
        HttpResponse.json({ versao: 1, itens: CITACOES }),
      ),
      http.post("*/v1/minutas/:id/citacoes/conferir", async ({ request }) => {
        base = ((await request.json()) as { versaoBase: number }).versaoBase;
        return HttpResponse.json(
          { status: 409, title: "mudou" },
          { status: 409 },
        );
      }),
    );
    await abrir("Citações");
    const lista = await screen.findByRole("list", {
      name: "Lista de citações",
    });
    const itens = within(lista).getAllByRole("listitem");
    expect(itens[0]?.textContent).toContain("REsp 1.234.567/SP");
    expect(itens[0]?.textContent).toContain(
      "Conferir · jurisprudência · sem fonte no contexto",
    );
    expect(itens[1]?.textContent).toContain("Conferida no acervo");
    expect(screen.getByText(/2 citações · 1 para conferir/)).toBeTruthy();
    expect(document.querySelector(".marcacao-conferir")?.textContent).toBe(
      "[CONFERIR]",
    );
    fireEvent.click(screen.getByRole("button", { name: "Conferir citações" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "A minuta mudou antes",
    );
    expect(base).toBe(1);
  });

  it("Baixar PDF com 503 mostra o motivo e o .docx continua", async () => {
    servir();
    servidor.use(
      http.get("*/v1/minutas/:id/pdf", () =>
        HttpResponse.json(
          { status: 503, title: "outra conversao em andamento, tente de novo" },
          { status: 503 },
        ),
      ),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Baixar PDF" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Outro PDF do escritório está sendo gerado agora",
    );
    expect(screen.getByRole("button", { name: "Baixar .docx" })).toBeTruthy();
    const imprimir = vi
      .spyOn(window, "print")
      .mockImplementation(() => undefined);
    fireEvent.click(
      screen.getByRole("button", { name: "Imprimir como PDF pelo navegador" }),
    );
    expect(imprimir).toHaveBeenCalled();
  });
});
