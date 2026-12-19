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
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Minuta } from "../api/minuta";
import { EditorDaMinuta } from "./editor-da-minuta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "6f0c6c1e-0000-4000-8000-000000000001";
const AVISO = "Salvar no editor tira a formatação do modelo do .docx.";
const VERSAO_SALVA = /A lista do que mudou vale para a versão gerada/;

function minuta(extra: Partial<Minuta> = {}): Minuta {
  return {
    id: ID,
    contatoId: "6f0c6c1e-0000-4000-8000-000000000002",
    modeloId: "6f0c6c1e-0000-4000-8000-000000000003",
    titulo: "Inicial (exemplo)",
    instrucao: "exemplo",
    documentoIds: [],
    estado: "pronta",
    modo: "minuta",
    aderencia: "molde",
    versaoAtual: 1,
    conteudo: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [{ type: "text", text: "Autor: Fulano (exemplo)." }],
        },
      ],
    },
    alteracoesMolde: [
      {
        paragrafo: 2,
        antes: "Autor: [NOME]",
        depois: "Autor: Fulano (exemplo)",
        conferir: false,
      },
      {
        paragrafo: 7,
        antes: "Valor da tabela",
        depois: "R$ 1.000,00",
        conferir: true,
      },
    ],
    criadaEm: "2026-11-05T13:00:00Z",
    atualizadaEm: "2026-11-05T13:00:00Z",
    ...extra,
  };
}

function servir(m: Minuta) {
  servidor.use(
    http.get("*/v1/minutas/:id", () => HttpResponse.json(m)),
    http.get("*/v1/timbrado", () => new HttpResponse(null, { status: 404 })),
    http.get("*/v1/minutas/:id/conversa", () =>
      HttpResponse.json({ minutaId: m.id, mensagens: [], respondendo: false }),
    ),
    http.get("*/v1/minutas/:id/alteracoes", () =>
      HttpResponse.json({ itens: [] }),
    ),
    http.put("*/v1/minutas/:id/conteudo", () =>
      HttpResponse.json(minuta({ versaoAtual: 2 })),
    ),
  );
}

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <EditorDaMinuta minutaId={ID} />
    </QueryClientProvider>,
  );
}

function digitar() {
  const p = document.querySelector(".ProseMirror p");
  if (p === null) throw new Error("editor não montou");
  p.append(" novo");
}

describe("minuta Molde no editor", () => {
  it("o painel O que mudou mostra parágrafo, antes e depois, e o conferir em destaque", async () => {
    servir(minuta());
    montar();
    const painel = await screen.findByRole("region", { name: "O que mudou" });
    expect(
      within(painel).getByText("2 trechos · 1 para conferir"),
    ).toBeTruthy();
    expect(within(painel).getByText("Autor: [NOME]")).toBeTruthy();
    expect(within(painel).getByText("Autor: Fulano (exemplo)")).toBeTruthy();
    expect(within(painel).getByText("Parágrafo 7")).toBeTruthy();
    expect(within(painel).getByText("Conferir")).toBeTruthy();
    expect(
      within(painel).getByText(
        /Não deu para trocar com segurança.*R\$ 1.000,00/,
      ),
    ).toBeTruthy();
    expect(screen.getByText("Aderência: Molde")).toBeTruthy();
  });

  it("sem trocas diz que nenhum trecho foi trocado", async () => {
    servir(minuta({ alteracoesMolde: undefined }));
    montar();
    expect(
      await screen.findByText("Nenhum trecho do modelo foi trocado."),
    ).toBeTruthy();
  });

  it("Rigoroso não mostra o painel nem o aviso", async () => {
    servir(minuta({ aderencia: "rigoroso", alteracoesMolde: undefined }));
    montar();
    expect(await screen.findByText("Aderência: Rigoroso")).toBeTruthy();
    expect(screen.queryByRole("region", { name: "O que mudou" })).toBeNull();
    digitar();
    await screen.findByText("Alterações não salvas");
    expect(screen.queryByText(AVISO)).toBeNull();
  });

  it("ao editar avisa que salvar tira a formatação; depois de salvar o aviso some", async () => {
    servir(minuta());
    montar();
    await screen.findByText("Inicial (exemplo)");
    expect(screen.queryByText(AVISO)).toBeNull();
    digitar();
    expect(await screen.findByText(AVISO)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Salvar minuta" }));
    await waitFor(() => expect(screen.queryByText(AVISO)).toBeNull());
    expect(screen.getByText(VERSAO_SALVA)).toBeTruthy();
    expect(screen.queryByText("Autor: [NOME]")).toBeNull();
  });

  it("aberta já na versão 2 mostra só o aviso, sem a lista nem o aviso de salvar", async () => {
    servir(minuta({ versaoAtual: 2 }));
    montar();
    expect(await screen.findByText(VERSAO_SALVA)).toBeTruthy();
    expect(screen.queryByText("Autor: [NOME]")).toBeNull();
    digitar();
    await screen.findByText("Alterações não salvas");
    expect(screen.queryByText(AVISO)).toBeNull();
  });
});
