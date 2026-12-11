import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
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

function minuta(extra: Partial<Minuta> = {}): Minuta {
  return {
    id: ID,
    contatoId: "6f0c6c1e-0000-4000-8000-000000000002",
    titulo: "Contestação (exemplo)",
    instrucao: "exemplo",
    documentoIds: [],
    estado: "pronta",
    versaoAtual: 1,
    conteudo: {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            { type: "text", text: "Texto de exemplo [CONFERIR: súmula] fim." },
          ],
        },
      ],
    },
    criadaEm: "2026-10-25T13:00:00Z",
    atualizadaEm: "2026-10-25T13:00:00Z",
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
  const area = document.querySelector(".ProseMirror");
  if (area === null) throw new Error("editor não montou");
  fireEvent.focus(area);
  const p = area.querySelector("p");
  if (p !== null) p.append(" novo");
}

describe("EditorDaMinuta", () => {
  it("abre a minuta com aviso fixo e a marcação [CONFERIR] destacada", async () => {
    servir(minuta());
    montar();
    expect(await screen.findByText("Contestação (exemplo)")).toBeTruthy();
    expect(
      screen.getByText(/Confira nomes de terceiros antes de usar/),
    ).toBeTruthy();
    await waitFor(() =>
      expect(document.querySelector(".marcacao-conferir")?.textContent).toBe(
        "[CONFERIR: súmula]",
      ),
    );
  });

  it("409 avisa que outra pessoa salvou e recarrega a base sem perder o texto", async () => {
    servir(minuta());
    let bases: number[] = [];
    servidor.use(
      http.put("*/v1/minutas/:id/conteudo", async ({ request }) => {
        const corpo = (await request.json()) as { versaoBase: number };
        bases = [...bases, corpo.versaoBase];
        if (corpo.versaoBase === 1)
          return HttpResponse.json({ title: "conflito" }, { status: 409 });
        return HttpResponse.json(minuta({ versaoAtual: 3 }));
      }),
    );
    montar();
    await screen.findByText("Contestação (exemplo)");
    digitar();
    const salvar = await screen.findByRole("button", { name: "Salvar minuta" });
    await waitFor(() =>
      expect((salvar as HTMLButtonElement).disabled).toBe(false),
    );
    fireEvent.click(salvar);
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Outra pessoa salvou antes",
    );
    servir(minuta({ versaoAtual: 2 }));
    fireEvent.click(
      screen.getByRole("button", { name: "Recarregar e manter meu texto" }),
    );
    await waitFor(() =>
      expect(screen.queryByText(/Outra pessoa salvou antes/)).toBeNull(),
    );
    expect(document.querySelector(".ProseMirror")?.textContent).toContain(
      "novo",
    );
    fireEvent.click(screen.getByRole("button", { name: "Salvar minuta" }));
    expect(await screen.findByText(/Salvo às/)).toBeTruthy();
    expect(bases).toEqual([1, 2]);
  });

  it("minuta descartada abre só leitura", async () => {
    servir(minuta({ estado: "descartada" }));
    montar();
    expect(await screen.findByText(/aberta só para leitura/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Salvar minuta" })).toBeNull();
    expect(
      document.querySelector(".ProseMirror")?.getAttribute("contenteditable"),
    ).toBe("false");
  });

  it("histórico vazio e erro de leitura têm texto próprio", async () => {
    servir(minuta());
    servidor.use(
      http.get("*/v1/minutas/:id/versoes", () =>
        HttpResponse.json({ itens: [] }),
      ),
    );
    montar();
    fireEvent.click(
      await screen.findByRole("button", { name: "Ver histórico" }),
    );
    expect(await screen.findByText("Nenhuma versão salva ainda")).toBeTruthy();
    servidor.use(
      http.get(
        "*/v1/minutas/:id",
        () => new HttpResponse(null, { status: 503 }),
      ),
    );
    montar();
    expect((await screen.findAllByRole("alert"))[0]?.textContent).toContain(
      "abrir a minuta",
    );
  });

  it("histórico abre uma versão só para leitura", async () => {
    servir(minuta());
    servidor.use(
      http.get("*/v1/minutas/:id/versoes", () =>
        HttpResponse.json({
          itens: [{ numero: 1, criadaEm: "2026-10-25T13:00:00Z" }],
        }),
      ),
      http.get("*/v1/minutas/:id/versoes/:numero", () =>
        HttpResponse.json({
          numero: 1,
          criadaEm: "2026-10-25T13:00:00Z",
          conteudo: minuta().conteudo,
        }),
      ),
    );
    montar();
    fireEvent.click(
      await screen.findByRole("button", { name: "Ver histórico" }),
    );
    fireEvent.click(await screen.findByRole("button", { name: /Versão 1/ }));
    expect(await screen.findByLabelText("Versão 1, só leitura")).toBeTruthy();
    expect(screen.getByText("25/10/2026 10:00")).toBeTruthy();
  });
});
