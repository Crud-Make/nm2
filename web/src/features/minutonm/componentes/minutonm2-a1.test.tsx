import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Minuta } from "../api/minutas";
import type { Roteiro } from "../api/roteiro";
import { PassoGeracao } from "./passo-geracao";
import { PedirMinuta } from "./pedir-minuta";
import { TelaDoRoteiro } from "./tela-do-roteiro";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  window.localStorage.clear();
});
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const ID = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const vazio = { itens: [] };

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: ID,
    contatoId: CONTATO,
    titulo: "Inicial de exemplo",
    instrucao: "",
    documentoIds: [],
    estado: "gerando",
    versaoAtual: 1,
    criadaEm: "2026-11-05T13:05:00Z",
    atualizadaEm: "2026-11-05T13:06:00Z",
    ...parcial,
  };
}

function roteiro(versao: number, titulos: string[]): Roteiro {
  const itens = titulos.map((titulo, i) => ({
    id: `i${i}`,
    tipo: "secao" as const,
    titulo,
  }));
  return { minutaId: ID, versao, itens };
}

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

function pedirSemDocumentos(): { corpo: Record<string, unknown> } {
  const capturado: { corpo: Record<string, unknown> } = { corpo: {} };
  servidor.use(
    http.get("*/v1/contatos/:id/documentos-minuta", () =>
      HttpResponse.json(vazio),
    ),
    http.get("*/v1/modelos-peca", () => HttpResponse.json(vazio)),
    http.get("*/v1/perfis-escrita", () => HttpResponse.json(vazio)),
    http.get("*/v1/minutas/:id", () => HttpResponse.json(minuta({}))),
    http.post("*/v1/minutas", async ({ request }) => {
      const recebido = await request.json();
      if (typeof recebido === "object" && recebido !== null)
        capturado.corpo = { ...recebido };
      return HttpResponse.json(minuta({}), { status: 202 });
    }),
  );
  return capturado;
}

async function irAoModelo() {
  montar(<PedirMinuta contatoId={CONTATO} aoAbrir={() => {}} />);
  expect(await screen.findByText("Nenhum documento do processo")).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "Seguir para o modelo" }));
  fireEvent.change(screen.getByLabelText("Título"), {
    target: { value: "Inicial" },
  });
}

describe("PedirMinuta (056-A1)", () => {
  it("padrão Equilibrado, Longo e Instantânea; os seletores vão no corpo", async () => {
    const capturado = pedirSemDocumentos();
    await irAoModelo();
    expect(screen.getByRole("radio", { name: /Equilibrado/ })).toHaveProperty(
      "checked",
      true,
    );
    expect(screen.getByRole("radio", { name: /Longo/ })).toHaveProperty(
      "checked",
      true,
    );
    fireEvent.click(screen.getByRole("radio", { name: /Profundo/ }));
    fireEvent.click(screen.getByRole("radio", { name: /Curto/ }));
    fireEvent.click(screen.getByRole("radio", { name: /Planejada/ }));
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    fireEvent.click(
      screen.getByRole("button", { name: "Gerar sem documentos" }),
    );
    await waitFor(() => expect(capturado.corpo.esforco).toBe("profundo"));
    expect(capturado.corpo.tamanho).toBe("curto");
    expect(capturado.corpo.planejamento).toBe("planejada");
  });

  it("sem documento confirma; 'não avisar de novo hoje' pula a confirmação", async () => {
    const capturado = pedirSemDocumentos();
    await irAoModelo();
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    expect(
      screen.getByText("A minuta sai genérica sem documentos. Continuar?"),
    ).toBeTruthy();
    expect(capturado.corpo.titulo).toBeUndefined();
    fireEvent.click(
      screen.getByRole("button", { name: "Escolher documentos" }),
    );
    expect(
      await screen.findByText("Nenhum documento do processo"),
    ).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Seguir para o modelo" }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    fireEvent.click(
      screen.getByRole("checkbox", { name: "Não avisar de novo hoje" }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: "Gerar sem documentos" }),
    );
    await waitFor(() => expect(capturado.corpo.esforco).toBe("equilibrado"));
    expect(window.localStorage.length).toBe(1);
  });
});

describe("TelaDoRoteiro", () => {
  it("edita, corta, reordena e salva com a versão vista", async () => {
    let corpo: unknown = null;
    servidor.use(
      http.get("*/v1/minutas/:id/roteiro", () =>
        HttpResponse.json(roteiro(1, ["Fatos", "Mérito"])),
      ),
      http.put("*/v1/minutas/:id/roteiro", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(
          roteiro(2, ["Mérito", "Fatos do caso", "Pedidos"]),
        );
      }),
    );
    montar(<TelaDoRoteiro minutaId={ID} />);
    fireEvent.change(await screen.findByLabelText("Título do item 1"), {
      target: { value: "Fatos do caso" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Descer item 1" }));
    fireEvent.click(screen.getByRole("button", { name: "Acrescentar item" }));
    fireEvent.change(screen.getByLabelText("Título do item 3"), {
      target: { value: "Pedidos" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar roteiro" }));
    await waitFor(() => expect(corpo).not.toBeNull());
    expect(corpo).toMatchObject({
      versao: 1,
      itens: [
        { titulo: "Mérito" },
        { titulo: "Fatos do caso" },
        { titulo: "Pedidos" },
      ],
    });
    fireEvent.click(screen.getByRole("button", { name: "Cortar item 3" }));
    expect(screen.queryByLabelText("Título do item 3")).toBeNull();
  });

  it("409 ao salvar recarrega o roteiro e avisa", async () => {
    let leituras = 0;
    servidor.use(
      http.get("*/v1/minutas/:id/roteiro", () => {
        leituras += 1;
        return HttpResponse.json(
          leituras === 1 ? roteiro(1, ["Fatos"]) : roteiro(3, ["Novo"]),
        );
      }),
      http.put("*/v1/minutas/:id/roteiro", () =>
        HttpResponse.json(
          { status: 409, title: "versão mudou" },
          { status: 409 },
        ),
      ),
    );
    montar(<TelaDoRoteiro minutaId={ID} />);
    fireEvent.change(await screen.findByLabelText("Título do item 1"), {
      target: { value: "Fatos editados" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar roteiro" }));
    expect(
      await screen.findByText(/O roteiro mudou, recarregamos/),
    ).toBeTruthy();
    await waitFor(() =>
      expect(screen.getByLabelText("Título do item 1")).toHaveProperty(
        "value",
        "Novo",
      ),
    );
  });

  it("Aprovar e escrever manda a versão vista", async () => {
    let corpo: unknown = null;
    servidor.use(
      http.get("*/v1/minutas/:id/roteiro", () =>
        HttpResponse.json(roteiro(4, ["Fatos"])),
      ),
      http.post("*/v1/minutas/:id/roteiro/aprovar", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(
          minuta({ estado: "gerando", etapa: "redacao" }),
        );
      }),
    );
    montar(<TelaDoRoteiro minutaId={ID} />);
    fireEvent.click(
      await screen.findByRole("button", { name: "Aprovar e escrever" }),
    );
    await waitFor(() => expect(corpo).toEqual({ versao: 4 }));
  });
});

describe("roteiro aprovado em outra aba", () => {
  it("409 de roteiro já aprovado em outra aba relê a minuta e volta à geração", async () => {
    let leituras = 0;
    servidor.use(
      http.get("*/v1/minutas/:id", () => {
        leituras += 1;
        const estado =
          leituras === 1
            ? ("aguardando_roteiro" as const)
            : ("gerando" as const);
        return HttpResponse.json(minuta({ estado, etapa: "redacao" }));
      }),
      http.get("*/v1/minutas/:id/roteiro", () =>
        HttpResponse.json(roteiro(2, ["Fatos"])),
      ),
      http.post("*/v1/minutas/:id/roteiro/aprovar", () =>
        HttpResponse.json({ status: 409, title: "estado" }, { status: 409 }),
      ),
    );
    montar(
      <PassoGeracao minutaId={ID} aoAbrir={() => {}} aoPedirOutra={() => {}} />,
    );
    fireEvent.click(
      await screen.findByRole("button", { name: "Aprovar e escrever" }),
    );
    expect(await screen.findByText(/Redigindo a peça/)).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Aprovar e escrever" }),
    ).toBeNull();
  });
});
