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

import type { Estilo } from "../api/estilo";
import type { Minuta } from "../api/minutas";
import type { PerfilEscrita } from "../api/perfis";
import { ListaDeMinutas } from "./lista-de-minutas";
import { PedirMinuta } from "./pedir-minuta";
import { PerfisDeEscrita } from "./perfis-de-escrita";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  window.localStorage.clear();
});
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const MINUTA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const PERFIL = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c20";
const PECAS = ["21", "22", "23", "24"].map(
  (fim) => `0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c${fim}`,
);
const vazio = { itens: [] };

const peca = (
  id: string,
  i: number,
  estado: Estilo["pecas"][number]["estado"] = "pronto",
) => ({
  id,
  tipo: "estilo" as const,
  nomeArquivo: `Peça de exemplo ${i + 1}.docx`,
  mime: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  tamanho: 1000,
  estado,
  criadoEm: "2026-11-05T13:00:00Z",
});

const estilo: Estilo = {
  ativo: true,
  minimo: 3,
  pecas: PECAS.map((id, i) => peca(id, i, i === 3 ? "extraindo" : "pronto")),
};

const perfil: PerfilEscrita = {
  id: PERFIL,
  nome: "Contestação trabalhista",
  campos: {
    tom: "firme e técnico",
    formalidade: "formal",
    extensao: "media",
    usar: ["data venia"],
  },
  pecaIds: [PECAS[0] ?? ""],
  criadoEm: "2026-11-05T13:00:00Z",
  atualizadoEm: "2026-11-05T13:10:00Z",
};

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: MINUTA,
    contatoId: CONTATO,
    titulo: "Contestação",
    instrucao: "",
    documentoIds: [],
    estado: "pronta",
    modo: "minuta",
    versaoAtual: 1,
    criadaEm: "2026-11-05T13:05:00Z",
    atualizadaEm: "2026-11-05T13:06:00Z",
    ...parcial,
  };
}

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
  const router = createRouter({
    routeTree: raiz.addChildren([inicio]),
    history: createMemoryHistory({ initialEntries: ["/"] }),
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

const objeto = (v: unknown): Record<string, unknown> =>
  typeof v === "object" && v !== null ? { ...v } : {};

// GET da lista e do estilo; captura o corpo do POST/PUT e o DELETE
function servirPerfis(
  perfis: PerfilEscrita[],
  extra: Parameters<typeof servidor.use> = [],
) {
  const capturado: {
    corpo: Record<string, unknown>;
    metodo: string;
    apagado: string;
  } = {
    corpo: {},
    metodo: "",
    apagado: "",
  };
  const salvar = async ({ request }: { request: Request }) => {
    capturado.metodo = request.method;
    capturado.corpo = objeto(await request.json());
    return HttpResponse.json(perfil, {
      status: request.method === "POST" ? 201 : 200,
    });
  };
  servidor.use(
    ...extra,
    http.get("*/v1/perfis-escrita", () => HttpResponse.json({ itens: perfis })),
    http.get("*/v1/estilo", () => HttpResponse.json(estilo)),
    http.post("*/v1/perfis-escrita", salvar),
    http.put("*/v1/perfis-escrita/:id", salvar),
    http.delete("*/v1/perfis-escrita/:id", ({ params }) => {
      capturado.apagado = String(params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return capturado;
}

const clicar = (nome: string) =>
  fireEvent.click(screen.getByRole("button", { name: nome }));

describe("Perfis de escrita", () => {
  it("vazio diz Nenhum perfil ainda e oferece criar", async () => {
    servirPerfis([]);
    montar(<PerfisDeEscrita />);
    expect(await screen.findByText("Nenhum perfil ainda")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Criar perfil" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Criar com IA" })).toBeTruthy();
  });

  it("criar manda campos, peças e a chave; volta à lista", async () => {
    const capturado = servirPerfis([]);
    montar(<PerfisDeEscrita />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Criar perfil" }),
    );
    const salvar = screen.getByRole("button", { name: "Salvar perfil" });
    expect(salvar).toHaveProperty("disabled", true);
    fireEvent.change(screen.getByLabelText("Nome do perfil"), {
      target: { value: " Recursos " },
    });
    fireEvent.change(screen.getByLabelText("Tom"), {
      target: { value: "técnico" },
    });
    fireEvent.click(screen.getByRole("radio", { name: /Detalhada/ }));
    fireEvent.change(screen.getByLabelText(/Expressões a evitar/), {
      target: { value: "outrossim\n\n  destarte " },
    });
    fireEvent.click(
      await screen.findByRole("checkbox", { name: /Peça de exemplo 2/ }),
    );
    fireEvent.click(salvar);
    await waitFor(() => expect(capturado.metodo).toBe("POST"));
    expect(capturado.corpo).toMatchObject({
      nome: "Recursos",
      campos: {
        tom: "técnico",
        formalidade: "formal",
        extensao: "detalhada",
        usar: [],
      },
      pecaIds: [PECAS[1]],
    });
    expect(objeto(capturado.corpo.campos).evitar).toEqual([
      "outrossim",
      "destarte",
    ]);
    expect(typeof capturado.corpo.chaveIdempotencia).toBe("string");
    expect(await screen.findByText("Perfis de escrita")).toBeTruthy();
  });

  it("409 diz que o nome já existe, perto do botão", async () => {
    servirPerfis(
      [],
      [
        http.post("*/v1/perfis-escrita", () =>
          HttpResponse.json({ status: 409 }, { status: 409 }),
        ),
      ],
    );
    montar(<PerfisDeEscrita />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Criar perfil" }),
    );
    fireEvent.change(screen.getByLabelText("Nome do perfil"), {
      target: { value: "Recursos" },
    });
    fireEvent.change(screen.getByLabelText("Tom"), {
      target: { value: "técnico" },
    });
    clicar("Salvar perfil");
    expect(
      await screen.findByText(/Já existe um perfil seu com esse nome/),
    ).toBeTruthy();
  });

  it("editar abre preenchido e troca tudo pelo PUT", async () => {
    const capturado = servirPerfis([perfil]);
    montar(<PerfisDeEscrita />);
    expect(await screen.findByText("Formal · Média · 1 peça")).toBeTruthy();
    clicar("Editar Contestação trabalhista");
    expect(screen.getByLabelText("Tom")).toHaveProperty(
      "value",
      "firme e técnico",
    );
    expect(screen.getByLabelText(/Expressões a usar/)).toHaveProperty(
      "value",
      "data venia",
    );
    expect(
      await screen.findByRole("checkbox", { name: /Peça de exemplo 1/ }),
    ).toHaveProperty("checked", true);
    fireEvent.change(screen.getByLabelText("Nome do perfil"), {
      target: { value: "Defesas" },
    });
    clicar("Salvar perfil");
    await waitFor(() => expect(capturado.metodo).toBe("PUT"));
    expect(capturado.corpo).toMatchObject({
      nome: "Defesas",
      pecaIds: [PECAS[0]],
    });
    expect(capturado.corpo.chaveIdempotencia).toBeUndefined();
  });

  it("apagar pede confirmação e diz o que fica", async () => {
    const capturado = servirPerfis([perfil]);
    montar(<PerfisDeEscrita />);
    fireEvent.click(
      await screen.findByRole("button", {
        name: "Apagar Contestação trabalhista",
      }),
    );
    expect(screen.getByText(/As minutas que o usaram ficam/)).toBeTruthy();
    expect(capturado.apagado).toBe("");
    clicar("Apagar perfil");
    await waitFor(() => expect(capturado.apagado).toBe(PERFIL));
  });
});

async function abrirCriarComIA(resposta: () => Response) {
  let pedido: Record<string, unknown> = {};
  servirPerfis(
    [],
    [
      http.post("*/v1/perfis-escrita/assistente", async ({ request }) => {
        pedido = objeto(await request.json());
        return resposta();
      }),
    ],
  );
  montar(<PerfisDeEscrita />);
  fireEvent.click(await screen.findByRole("button", { name: "Criar com IA" }));
  const propor = screen.getByRole("button", { name: "Propor perfil" });
  expect(
    await screen.findByRole("checkbox", { name: /Peça de exemplo 4/ }),
  ).toHaveProperty("disabled", true);
  for (const i of [1, 2])
    fireEvent.click(
      screen.getByRole("checkbox", { name: new RegExp(`exemplo ${i}`) }),
    );
  expect(propor).toHaveProperty("disabled", true);
  expect(screen.getByText("Marque mais 1 peça.")).toBeTruthy();
  fireEvent.click(screen.getByRole("checkbox", { name: /Peça de exemplo 3/ }));
  fireEvent.click(propor);
  return () => pedido;
}

describe("Criar com IA", () => {
  it("3 peças prontas → a proposta preenche o formulário com as peças", async () => {
    const proposta = {
      tom: "sóbrio",
      formalidade: "simples",
      extensao: "concisa",
    };
    const pedido = await abrirCriarComIA(() => HttpResponse.json(proposta));
    expect(await screen.findByLabelText("Tom")).toHaveProperty(
      "value",
      "sóbrio",
    );
    expect(pedido().pecaIds).toEqual(PECAS.slice(0, 3));
    expect(screen.getByRole("radio", { name: /Simples/ })).toHaveProperty(
      "checked",
      true,
    );
    expect(
      await screen.findByRole("checkbox", { name: /Peça de exemplo 3/ }),
    ).toHaveProperty("checked", true);
    expect(screen.getByLabelText("Nome do perfil")).toHaveProperty("value", "");
  });

  it.each([
    [422, "peça 123 está ilegível"],
    [503, "a IA não propôs um perfil válido; tente de novo"],
  ])("%i mostra o motivo do servidor", async (status, detail) => {
    await abrirCriarComIA(() =>
      HttpResponse.json({ status, detail }, { status }),
    );
    expect(await screen.findByText(detail)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Propor perfil" })).toBeTruthy();
  });
});

function capturarPedido() {
  const capturado: { corpo: Record<string, unknown> } = { corpo: {} };
  servidor.use(
    http.get("*/v1/contatos/:id/documentos-minuta", () =>
      HttpResponse.json(vazio),
    ),
    http.get("*/v1/modelos-peca", () => HttpResponse.json(vazio)),
    http.get("*/v1/perfis-escrita", () =>
      HttpResponse.json({ itens: [perfil] }),
    ),
    http.get("*/v1/minutas/:id", () =>
      HttpResponse.json(minuta({ estado: "gerando" })),
    ),
    http.post("*/v1/minutas", async ({ request }) => {
      capturado.corpo = objeto(await request.json());
      return HttpResponse.json(minuta({ estado: "gerando" }), { status: 202 });
    }),
  );
  return capturado;
}

async function irAoModelo() {
  montar(<PedirMinuta contatoId={CONTATO} aoAbrir={() => {}} />);
  fireEvent.click(
    await screen.findByRole("button", { name: "Seguir para o modelo" }),
  );
  fireEvent.change(screen.getByLabelText("Título"), {
    target: { value: "Contestação" },
  });
}

describe("seletor Perfil na caixa", () => {
  it("começa em Sem perfil e não manda perfilId", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    expect(
      await screen.findByRole("option", { name: "Sem perfil" }),
    ).toBeTruthy();
    clicar("Gerar minuta");
    clicar("Gerar sem documentos");
    await waitFor(() => expect(capturado.corpo.modo).toBe("minuta"));
    expect(capturado.corpo.perfilId).toBeUndefined();
  });

  it("na análise manda o perfil escolhido; no chat o seletor some", async () => {
    const capturado = capturarPedido();
    await irAoModelo();
    await screen.findByRole("option", { name: "Contestação trabalhista" });
    fireEvent.change(screen.getByLabelText("Perfil"), {
      target: { value: PERFIL },
    });
    fireEvent.click(screen.getByRole("radio", { name: /Chat/ }));
    expect(screen.queryByLabelText("Perfil")).toBeNull();
    fireEvent.click(screen.getByRole("radio", { name: /^Análise/ }));
    expect(screen.getByLabelText("Perfil")).toHaveProperty("value", "");
    fireEvent.change(screen.getByLabelText("Perfil"), {
      target: { value: PERFIL },
    });
    clicar("Gerar análise");
    clicar("Gerar sem documentos");
    await waitFor(() => expect(capturado.corpo.perfilId).toBe(PERFIL));
    expect(capturado.corpo.modo).toBe("analise");
  });
});

describe("Veio de: perfil", () => {
  it("a lista mostra Perfil: <nome>; perfil apagado diz que foi apagado", async () => {
    const comPerfil = minuta({
      estilo: "perfil",
      perfilId: PERFIL,
      perfilNome: "Recursos",
    });
    const semNome = minuta({
      id: PECAS[0],
      titulo: "Recurso",
      estilo: "perfil",
    });
    servidor.use(
      http.get("*/v1/minutas", () =>
        HttpResponse.json({ itens: [comPerfil, semNome] }),
      ),
    );
    montar(<ListaDeMinutas contatoId={CONTATO} aoAbrir={() => {}} />);
    expect(await screen.findByText("Perfil: Recursos")).toBeTruthy();
    expect(screen.getByText("Perfil apagado")).toBeTruthy();
  });
});
