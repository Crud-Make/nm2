import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { MensagemConversa } from "../api/conversa";
import type { Minuta } from "../api/minutas";
import { EditorDaMinuta } from "../editor";
import { ListaDeMinutas } from "./lista-de-minutas";
import { PedirMinuta } from "./pedir-minuta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  window.localStorage.clear();
});
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const ID = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const ORIGEM = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c12";
const DOC = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c13";
const MODELO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c14";
const vazio = { itens: [] };

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: ID,
    contatoId: CONTATO,
    titulo: "Conversa de exemplo",
    instrucao: "Quais prazos aparecem?",
    documentoIds: [],
    estado: "pronta",
    modo: "chat",
    versaoAtual: 0,
    criadaEm: "2026-11-05T13:05:00Z",
    atualizadaEm: "2026-11-05T13:06:00Z",
    ...parcial,
  };
}

function mensagem(parcial: Partial<MensagemConversa>): MensagemConversa {
  return {
    id: crypto.randomUUID(),
    papel: "usuario",
    texto: "Quais prazos aparecem?",
    estado: "enviada",
    criadaEm: "2026-11-05T13:05:00Z",
    ...parcial,
  };
}

const pergunta = mensagem({});
const conversa = (
  resposta: Partial<MensagemConversa>,
  respondendo = false,
) => ({
  minutaId: ID,
  mensagens: [
    pergunta,
    mensagem({ papel: "assistente", texto: "", ...resposta }),
  ],
  respondendo,
});

// o botão "Gerar minuta com…" navega: a tela roda dentro de um router de memória
function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const raiz = createRootRoute({ component: Outlet });
  const inicio = createRoute({
    getParentRoute: () => raiz,
    path: "/",
    component: () => ui,
  });
  const caixa = createRoute({ getParentRoute: () => raiz, path: "/minutonm" });
  const router = createRouter({
    routeTree: raiz.addChildren([inicio, caixa]),
    history: createMemoryHistory({ initialEntries: ["/"] }),
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return router;
}

function capturarPedido(extra: Parameters<typeof servidor.use> = []) {
  const capturado: { corpo: Record<string, unknown> } = { corpo: {} };
  servidor.use(
    ...extra,
    http.get("*/v1/contatos/:id/documentos-minuta", () =>
      HttpResponse.json(vazio),
    ),
    http.get("*/v1/modelos-peca", () => HttpResponse.json(vazio)),
    http.get("*/v1/perfis-escrita", () => HttpResponse.json(vazio)),
    http.get("*/v1/minutas/:id", () =>
      HttpResponse.json(minuta({ estado: "gerando" })),
    ),
    http.post("*/v1/minutas", async ({ request }) => {
      const recebido = await request.json();
      if (typeof recebido === "object" && recebido !== null)
        capturado.corpo = { ...recebido };
      return HttpResponse.json(minuta({ estado: "gerando" }), { status: 202 });
    }),
  );
  return capturado;
}

async function irAoModelo(origem?: Minuta) {
  montar(
    <PedirMinuta contatoId={CONTATO} aoAbrir={() => {}} origem={origem} />,
  );
  fireEvent.click(
    await screen.findByRole("button", { name: "Seguir para o modelo" }),
  );
  fireEvent.change(screen.getByLabelText("Título"), {
    target: { value: "Prazos" },
  });
}

const confirmarSemDocumentos = () =>
  fireEvent.click(screen.getByRole("button", { name: "Gerar sem documentos" }));

describe("caixa: Minuta | Chat | Análise", () => {
  it("Chat mostra Rápido, começa em Curto, exige a instrução e vai com modo chat", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    fireEvent.click(screen.getByRole("radio", { name: /Chat/ }));
    expect(screen.queryByRole("radio", { name: /Profundo/ })).toBeNull();
    expect(screen.queryByRole("radio", { name: /Planejada/ })).toBeNull();
    expect(
      screen.getByText((_, el) => el?.textContent === "Esforço: Rápido"),
    ).toBeTruthy();
    expect(screen.getByRole("radio", { name: /Curto/ })).toHaveProperty(
      "checked",
      true,
    );
    const abrir = screen.getByRole("button", { name: "Abrir conversa" });
    expect(abrir).toHaveProperty("disabled", true);
    fireEvent.change(screen.getByLabelText("Instrução"), {
      target: { value: "Quais prazos?" },
    });
    fireEvent.click(abrir);
    confirmarSemDocumentos();
    await waitFor(() => expect(capturado.corpo.modo).toBe("chat"));
    expect(capturado.corpo).toMatchObject({
      esforco: "rapido",
      tamanho: "curto",
      planejamento: "instantanea",
    });
  });

  it("Análise esconde Instantânea/Planejada e mantém o esforço", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    fireEvent.click(screen.getByRole("radio", { name: /^Análise/ }));
    expect(screen.queryByRole("radio", { name: /Planejada/ })).toBeNull();
    fireEvent.click(screen.getByRole("radio", { name: /Profundo/ }));
    fireEvent.click(screen.getByRole("button", { name: "Gerar análise" }));
    confirmarSemDocumentos();
    await waitFor(() => expect(capturado.corpo.modo).toBe("analise"));
    expect(capturado.corpo).toMatchObject({
      esforco: "profundo",
      planejamento: "instantanea",
    });
  });

  it("com origem: modo Minuta, documentos e modelo dela, origemId no corpo e o Veio de", async () => {
    const origem = minuta({
      id: ORIGEM,
      documentoIds: [DOC],
      modeloId: MODELO,
    });
    const capturado = capturarPedido([
      http.get(`*/v1/minutas/${ORIGEM}`, () => HttpResponse.json(origem)),
    ]);
    await irAoModelo(origem);
    expect(screen.queryByRole("radio", { name: /Chat/ })).toBeNull();
    expect(
      await screen.findByText(/Veio de: conversa “Conversa de exemplo”/),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    await waitFor(() => expect(capturado.corpo.origemId).toBe(ORIGEM));
    expect(capturado.corpo).toMatchObject({
      modo: "minuta",
      documentoIds: [DOC],
      modeloId: MODELO,
    });
  });

  it("422 da origem mostra o motivo perto do botão", async () => {
    capturarPedido([
      http.post("*/v1/minutas", () =>
        HttpResponse.json({ status: 422, title: "origem" }, { status: 422 }),
      ),
    ]);
    await irAoModelo(minuta({ id: ORIGEM }));
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    confirmarSemDocumentos();
    expect(await screen.findByText(/precisa ser deste cliente/)).toBeTruthy();
  });
});

function servirConversa(
  respostas: ReturnType<typeof conversa>[],
  m: Minuta = minuta({}),
) {
  const leituras = { total: 0 };
  servidor.use(
    http.get("*/v1/minutas/:id", () => HttpResponse.json(m)),
    http.get("*/v1/minutas/:id/conversa", () => {
      const atual = respostas[Math.min(leituras.total, respostas.length - 1)];
      leituras.total += 1;
      return HttpResponse.json(atual);
    }),
  );
  return leituras;
}

describe("tela da conversa", () => {
  it("sem editor nem exportar; escrevendo… relê até responder", async () => {
    servirConversa([
      conversa({ estado: "respondendo" }, true),
      conversa({ estado: "respondida", texto: "Prazo de 15 dias." }),
    ]);
    montar(<EditorDaMinuta minutaId={ID} />);
    expect(await screen.findByText("Escrevendo…")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Baixar .docx" })).toBeNull();
    expect(
      screen.getByRole("button", { name: "Mandar mensagem" }),
    ).toHaveProperty("disabled", true);
    expect(
      await screen.findByText("Prazo de 15 dias.", {}, { timeout: 4000 }),
    ).toBeTruthy();
  });

  it("falha mostra o motivo e Mandar de novo repete a pergunta", async () => {
    let corpo: unknown = null;
    servirConversa([
      conversa({ estado: "falhou", motivoFalha: "Serviço fora do ar" }),
    ]);
    servidor.use(
      http.post("*/v1/minutas/:id/conversa", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(conversa({ estado: "respondendo" }, true), {
          status: 202,
        });
      }),
    );
    montar(<EditorDaMinuta minutaId={ID} />);
    expect(await screen.findByText("Serviço fora do ar")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Mandar de novo" }));
    await waitFor(() =>
      expect(corpo).toMatchObject({ texto: "Quais prazos aparecem?" }),
    );
  });

  it("409 ao mandar recarrega a conversa e avisa; 422 diz conversa cheia", async () => {
    const leituras = servirConversa([
      conversa({ estado: "respondida", texto: "Ok." }),
    ]);
    let status = 409;
    servidor.use(
      http.post("*/v1/minutas/:id/conversa", () =>
        HttpResponse.json({ status, title: "estado" }, { status }),
      ),
    );
    montar(<EditorDaMinuta minutaId={ID} />);
    const caixa = await screen.findByLabelText("Mensagem");
    fireEvent.change(caixa, { target: { value: "E a audiência?" } });
    fireEvent.click(screen.getByRole("button", { name: "Mandar mensagem" }));
    expect(await screen.findByText(/Recarregamos a conversa/)).toBeTruthy();
    await waitFor(() => expect(leituras.total).toBeGreaterThan(1));
    expect(caixa).toHaveProperty("value", "E a audiência?");
    status = 422;
    fireEvent.click(screen.getByRole("button", { name: "Mandar mensagem" }));
    expect(await screen.findByText(/Conversa cheia/)).toBeTruthy();
  });

  it("Gerar minuta com esta conversa abre a caixa do cliente com a origem", async () => {
    servirConversa([conversa({ estado: "respondida", texto: "Ok." })]);
    const router = montar(<EditorDaMinuta minutaId={ID} />);
    fireEvent.click(
      await screen.findByRole("button", {
        name: "Gerar minuta com esta conversa",
      }),
    );
    await waitFor(() =>
      expect(router.state.location.pathname).toBe("/minutonm"),
    );
    expect(router.state.location.search).toEqual({
      contato: CONTATO,
      origem: ID,
    });
  });
});

describe("conversa: descartada, chave e mandar de novo", () => {
  it("409 de conversa descartada em outra aba relê a minuta e a caixa some", async () => {
    let leiturasDaMinuta = 0;
    servirConversa([conversa({ estado: "respondida", texto: "Ok." })]);
    servidor.use(
      http.get("*/v1/minutas/:id", () => {
        leiturasDaMinuta += 1;
        return HttpResponse.json(
          minuta({ estado: leiturasDaMinuta === 1 ? "pronta" : "descartada" }),
        );
      }),
      http.post("*/v1/minutas/:id/conversa", () =>
        HttpResponse.json({ status: 409, title: "estado" }, { status: 409 }),
      ),
    );
    montar(<EditorDaMinuta minutaId={ID} />);
    fireEvent.change(await screen.findByLabelText("Mensagem"), {
      target: { value: "E a audiência?" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Mandar mensagem" }));
    expect(
      await screen.findByText(/Conversa descartada; não recebe/),
    ).toBeTruthy();
    expect(leiturasDaMinuta).toBe(2);
    expect(screen.getByText(/Recarregamos a conversa/)).toBeTruthy();
    expect(screen.queryByLabelText("Mensagem")).toBeNull();
    expect(
      screen.queryByRole("button", { name: "Gerar minuta com esta conversa" }),
    ).toBeNull();
  });

  it("texto editado depois de queda de conexão vai com chave nova; o mesmo texto reusa", async () => {
    servirConversa([conversa({ estado: "respondida", texto: "Ok." })]);
    const chaves: string[] = [];
    servidor.use(
      http.post("*/v1/minutas/:id/conversa", async ({ request }) => {
        const corpo = await request.json();
        if (
          typeof corpo === "object" &&
          corpo !== null &&
          "chaveIdempotencia" in corpo
        ) {
          chaves.push(String(corpo.chaveIdempotencia));
        }
        return HttpResponse.error();
      }),
    );
    montar(<EditorDaMinuta minutaId={ID} />);
    const caixa = await screen.findByLabelText("Mensagem");
    const mandar = async (texto: string, total: number) => {
      fireEvent.change(caixa, { target: { value: texto } });
      fireEvent.click(screen.getByRole("button", { name: "Mandar mensagem" }));
      await waitFor(() => expect(chaves).toHaveLength(total));
      await screen.findByText(/Confira a conexão/);
    };
    await mandar("E a audiência?", 1);
    await mandar("E a audiência?", 2);
    await mandar("E o prazo?", 3);
    const [a, b, c] = chaves;
    expect(a).toBe(b);
    expect(c).not.toBe(a);
  });

  it("Mandar de novo só na última resposta que falhou", async () => {
    const falha = (motivo: string) =>
      mensagem({
        papel: "assistente",
        texto: "",
        estado: "falhou",
        motivoFalha: motivo,
      });
    servidor.use(
      http.get("*/v1/minutas/:id", () => HttpResponse.json(minuta({}))),
      http.get("*/v1/minutas/:id/conversa", () =>
        HttpResponse.json({
          minutaId: ID,
          respondendo: false,
          mensagens: [
            pergunta,
            falha("Primeira falha"),
            mensagem({ texto: "De novo" }),
            falha("Segunda falha"),
          ],
        }),
      ),
    );
    montar(<EditorDaMinuta minutaId={ID} />);
    expect(await screen.findByText("Segunda falha")).toBeTruthy();
    expect(screen.getByText("Primeira falha")).toBeTruthy();
    expect(
      screen.getAllByRole("button", { name: "Mandar de novo" }),
    ).toHaveLength(1);
  });
});

describe("lista e editor da análise", () => {
  it("a lista mostra o modo e o Veio de", async () => {
    const daConversa = minuta({ id: ORIGEM, titulo: "Prazos do caso" });
    const daMinuta = minuta({
      modo: "minuta",
      titulo: "Inicial",
      origemId: ORIGEM,
    });
    servidor.use(
      http.get("*/v1/minutas", () =>
        HttpResponse.json({ itens: [daMinuta, daConversa] }),
      ),
      http.get(`*/v1/minutas/${ORIGEM}`, () => HttpResponse.json(daConversa)),
    );
    montar(<ListaDeMinutas contatoId={CONTATO} aoAbrir={() => {}} />);
    expect(
      await screen.findByText(/Veio de: conversa “Prazos do caso”/),
    ).toBeTruthy();
    expect(screen.getByText("Chat")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Abrir conversa" })).toBeTruthy();
  });

  it("Análise abre no editor com exportar e Gerar minuta com esta análise", async () => {
    const conteudo = {
      type: "doc",
      content: [
        { type: "paragraph", content: [{ type: "text", text: "Resumo" }] },
      ],
    };
    servidor.use(
      http.get("*/v1/minutas/:id", () =>
        HttpResponse.json(
          minuta({ modo: "analise", versaoAtual: 1, conteudo }),
        ),
      ),
      http.get("*/v1/timbrado", () => new HttpResponse(null, { status: 404 })),
      http.get("*/v1/minutas/:id/conversa", () =>
        HttpResponse.json({ minutaId: ID, mensagens: [], respondendo: false }),
      ),
      http.get("*/v1/minutas/:id/alteracoes", () =>
        HttpResponse.json({ itens: [] }),
      ),
    );
    montar(<EditorDaMinuta minutaId={ID} />);
    expect(
      await screen.findByRole("button", {
        name: "Gerar minuta com esta análise",
      }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Baixar .docx" })).toBeTruthy();
  });

  it("Análise gerando mostra 2 passos: fatos e parecer", async () => {
    servidor.use(
      http.get("*/v1/minutas/:id", () =>
        HttpResponse.json(
          minuta({ modo: "analise", estado: "gerando", etapa: "redacao" }),
        ),
      ),
    );
    montar(<EditorDaMinuta minutaId={ID} />);
    expect(await screen.findByText("A análise está sendo gerada")).toBeTruthy();
    expect(screen.getByText(/Passo 2 de 2: Escrevendo o parecer/)).toBeTruthy();
  });
});
