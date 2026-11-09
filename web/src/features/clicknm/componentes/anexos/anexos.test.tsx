import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { AnexoTarefa } from "../../api/anexos";
import { TAREFA } from "../../teste/dados";
import { AnexosDaTarefa } from "./anexos-da-tarefa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// exemplo com cara de exemplo, só para os testes
const ANEXO: AnexoTarefa = {
  id: "d0000000-0000-4000-8000-000000000001",
  tarefaId: TAREFA,
  nome: "procuracao-exemplo.pdf",
  mime: "application/pdf",
  tamanho: 2_621_440,
  enviadoPor: { id: "a1", nome: "Ana Exemplo" },
  criadoEm: "2026-11-05T13:00:00Z",
};

function montar(anexos: AnexoTarefa[], handlers: RequestHandler[] = []) {
  servidor.use(...handlers);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <AnexosDaTarefa tarefaId={TAREFA} anexos={anexos} />
    </QueryClientProvider>,
  );
}

function escolher(nome: string, tamanho: number) {
  const arquivo = new File(["conteudo"], nome, { type: "application/pdf" });
  Object.defineProperty(arquivo, "size", { value: tamanho });
  fireEvent.change(screen.getByLabelText("Arquivo para anexar à tarefa"), {
    target: { files: [arquivo] },
  });
}

describe("anexos da tarefa", () => {
  it("sem arquivo diz isso", () => {
    montar([]);
    expect(screen.getByText("Nenhum arquivo anexado a esta tarefa.")).toBeTruthy();
  });

  it("lista o arquivo com quem, quando, tamanho e o link da sessão", () => {
    montar([ANEXO]);
    const link = screen.getByRole("link", { name: /procuracao-exemplo\.pdf/ });
    expect(link.getAttribute("href")).toBe(`/v1/clicknm/anexos/${ANEXO.id}`);
    expect(screen.getByText("2,5 MB")).toBeTruthy();
    expect(screen.getByText("Ana Exemplo · 05/11/2026 10:00")).toBeTruthy();
  });

  it("acima de 25 MB avisa sem mandar nada", async () => {
    montar([]);
    escolher("grande.pdf", 26 * 1024 * 1024);
    expect(
      await screen.findByText("Arquivo maior que 25 MB. Envie um arquivo menor."),
    ).toBeTruthy();
  });

  it("envia em multipart com uma chave de idempotência", async () => {
    // corpo multipart cru: o formData() do undici não lê o File do jsdom (como no chat)
    const envios: { corpo: string; chave: string | null }[] = [];
    montar(
      [],
      [
        http.post("*/v1/tarefas/:id/anexos", async ({ request }) => {
          envios.push({
            corpo: await request.text(),
            chave: request.headers.get("Idempotency-Key"),
          });
          return HttpResponse.json(ANEXO, { status: 201 });
        }),
      ],
    );
    escolher("procuracao-exemplo.pdf", 1024);
    await waitFor(() => expect(envios).toHaveLength(1));
    expect(envios[0]?.corpo).toContain('name="arquivo"');
    expect(envios[0]?.chave).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("apagar sem permissão explica o 403", async () => {
    montar(
      [ANEXO],
      [http.delete("*/v1/clicknm/anexos/:id", () => HttpResponse.json({}, { status: 403 }))],
    );
    fireEvent.click(screen.getByRole("button", { name: "Apagar" }));
    fireEvent.click(screen.getByRole("button", { name: "Apagar arquivo" }));
    expect(
      await screen.findByText("Só quem enviou o arquivo, o gestor ou o admin pode apagá-lo."),
    ).toBeTruthy();
  });
});
