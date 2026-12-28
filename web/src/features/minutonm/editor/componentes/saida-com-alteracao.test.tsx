import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Minuta } from "../api/minuta";
import { EditorDaMinuta } from "./editor-da-minuta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "6f0c6c1e-0000-4000-8000-000000000001";
const AVISO = "Salve a minuta antes de baixar ou enviar ao Drive.";

function minuta(versaoAtual: number): Minuta {
  return {
    id: ID,
    contatoId: "6f0c6c1e-0000-4000-8000-000000000002",
    titulo: "Contestação (exemplo)",
    instrucao: "exemplo",
    documentoIds: [],
    estado: "pronta",
    versaoAtual,
    conteudo: {
      type: "doc",
      content: [{ type: "paragraph", content: [{ type: "text", text: "Texto de exemplo." }] }],
    },
    criadaEm: "2026-10-25T13:00:00Z",
    atualizadaEm: "2026-10-25T13:00:00Z",
  };
}

async function abrir() {
  servidor.use(
    http.get("*/v1/minutas/:id", () => HttpResponse.json(minuta(1))),
    http.get("*/v1/timbrado", () => new HttpResponse(null, { status: 404 })),
    http.get("*/v1/minutas/:id/conversa", () =>
      HttpResponse.json({ minutaId: ID, mensagens: [], respondendo: false }),
    ),
    http.get("*/v1/minutas/:id/alteracoes", () => HttpResponse.json({ itens: [] })),
    http.put("*/v1/minutas/:id/conteudo", async () => {
      await delay(80);
      return HttpResponse.json(minuta(2));
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <EditorDaMinuta minutaId={ID} />
    </QueryClientProvider>,
  );
  await screen.findByText("Contestação (exemplo)");
}

function digitar(texto: string) {
  document.querySelector(".ProseMirror p")?.append(texto);
}

const travados = () =>
  ["Baixar .docx", "Baixar PDF", "Enviar ao Drive"].map(
    (name) => screen.getByRole<HTMLButtonElement>("button", { name }).disabled,
  );

describe("sair com a minuta alterada", () => {
  it("baixar e enviar ao Drive esperam salvar e dizem por quê", async () => {
    await abrir();
    expect(travados()).toEqual([false, false, false]);
    expect(screen.queryByText(AVISO)).toBeNull();
    digitar(" novo");
    await waitFor(() => expect(travados()).toEqual([true, true, true]));
    expect(screen.getByText(AVISO)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Salvar minuta" }));
    await waitFor(() => expect(travados()).toEqual([false, false, false]));
    expect(screen.queryByText(AVISO)).toBeNull();
  });

  it("o que foi escrito durante o salvamento continua sem salvar", async () => {
    await abrir();
    digitar(" novo");
    await waitFor(() => expect(travados()).toEqual([true, true, true]));
    fireEvent.click(screen.getByRole("button", { name: "Salvar minuta" }));
    await screen.findByRole("button", { name: "Salvando" });
    digitar(" e mais");
    await screen.findByText(/versão 2/);
    await screen.findByRole("button", { name: "Salvar minuta" });
    expect(travados()).toEqual([true, true, true]);
    expect(screen.getByText("Alterações não salvas")).toBeTruthy();
  });

  it("recarregar sem internet mantém o texto e o aviso de conflito", async () => {
    await abrir();
    servidor.use(
      http.put("*/v1/minutas/:id/conteudo", () => new HttpResponse(null, { status: 409 })),
      http.get("*/v1/minutas/:id", () => HttpResponse.error()),
    );
    digitar(" novo");
    await waitFor(() => expect(travados()).toEqual([true, true, true]));
    fireEvent.click(screen.getByRole("button", { name: "Salvar minuta" }));
    const recarregar = { name: "Recarregar e manter meu texto" };
    fireEvent.click(await screen.findByRole("button", recarregar));
    await screen.findByText(/Não foi possível atualizar/);
    expect(screen.getByRole("button", recarregar)).toBeTruthy();
    expect(document.querySelector(".ProseMirror")?.textContent).toContain("novo");
  });
});
