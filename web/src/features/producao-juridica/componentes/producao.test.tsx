import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaProducao, documentoDeExemplo, modeloDeExemplo } from "../mocks/handlers";
import { TelaDeProducao } from "./tela-de-producao";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeProducao />
    </QueryClientProvider>,
  );
}

// os modelos ficam numa linha discreta sob o cartão do Caco
const abrirModelos = async () =>
  fireEvent.click(await screen.findByRole("button", { name: "Modelos prontos" }));

describe("TelaDeProducao", () => {
  it("lista os modelos da aba com área, categoria e autor", async () => {
    servidor.use(...criarHandlersDaProducao());
    montar();
    await abrirModelos();
    expect(await screen.findByText("Modelo de exemplo")).toBeTruthy();
    expect(screen.getByText("Petições iniciais")).toBeTruthy();
    expect(screen.getByText(/Pessoa de exemplo · 30\/10\/2026/)).toBeTruthy();
  });

  it("vazio e erro têm texto próprio", async () => {
    servidor.use(...criarHandlersDaProducao({ modelos: [] }));
    montar();
    await abrirModelos();
    expect(await screen.findByText("Nenhum modelo encontrado")).toBeTruthy();
    servidor.use(http.get("*/v1/modelos-producao", () => new HttpResponse(null, { status: 503 })));
    fireEvent.click(screen.getByRole("tab", { name: "Documentos Jurídicos" }));
    await abrirModelos();
    expect((await screen.findByRole("alert")).textContent).toContain("ler os modelos");
  });

  it("favoritar acende a estrela", async () => {
    servidor.use(...criarHandlersDaProducao());
    montar();
    await abrirModelos();
    fireEvent.click(await screen.findByRole("button", { name: "Favoritar" }));
    expect(await screen.findByRole("button", { name: "Tirar dos favoritos" })).toBeTruthy();
  });

  it("o 403 ao apagar diz quem pode", async () => {
    servidor.use(
      ...criarHandlersDaProducao(),
      http.delete("*/v1/modelos-producao/:id", () => new HttpResponse(null, { status: 403 })),
    );
    montar();
    await abrirModelos();
    fireEvent.click(await screen.findByRole("button", { name: "Mais ações de Modelo de exemplo" }));
    fireEvent.click(screen.getByRole("button", { name: "Excluir modelo" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Só quem criou o modelo ou um admin pode apagar.",
    );
  });

  it("novo modelo sem nome avisa perto do botão", async () => {
    servidor.use(...criarHandlersDaProducao());
    montar();
    await abrirModelos();
    fireEvent.click(screen.getByRole("button", { name: "Novo modelo de petição" }));
    fireEvent.click(screen.getByRole("button", { name: "Criar modelo" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Dê um nome ao modelo.");
  });
});

describe("documento gerado e editor", () => {
  it("usar modelo manda a chave e abre o editor com o aviso dos campos faltando", async () => {
    const gerado = documentoDeExemplo({ marcadoresFaltando: 2 });
    const chaves: (string | null)[] = [];
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [gerado] }),
      http.post("*/v1/documentos-producao", ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        return HttpResponse.json(gerado, { status: 201 });
      }),
    );
    montar();
    await abrirModelos();
    fireEvent.click(await screen.findByRole("button", { name: "Usar modelo" }));
    fireEvent.click(await screen.findByRole("button", { name: "Criar documento" }));
    expect(await screen.findByText(/2 campos ficaram sem dado/)).toBeTruthy();
    expect((screen.getByLabelText("Conteúdo do documento") as HTMLTextAreaElement).value).toBe(
      "Eu, [cliente_nome], ...",
    );
    expect(chaves[0]).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("no 409 o editor pede para recarregar e recarrega", async () => {
    const doc = documentoDeExemplo();
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [doc] }),
      http.put("*/v1/documentos-producao/:id", () =>
        HttpResponse.json({ status: 409, title: "O documento mudou, recarregue" }, { status: 409 }),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Documento de exemplo" }));
    fireEvent.click(await screen.findByRole("button", { name: "Salvar" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "O documento mudou em outra tela, recarregue",
    );
    fireEvent.click(screen.getByRole("button", { name: "Recarregar documento" }));
    await waitFor(() => expect(screen.queryByText(/O documento mudou/)).toBeNull());
  });

  it("finalizar salva com a versão e continua no editor", async () => {
    const doc = documentoDeExemplo({ versao: 3 });
    let corpo: unknown;
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [doc] }),
      http.put("*/v1/documentos-producao/:id", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ ...doc, status: "finalizado", versao: 4 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Documento de exemplo" }));
    fireEvent.click(await screen.findByRole("button", { name: "Marcar como finalizado" }));
    expect(await screen.findByRole("button", { name: "Voltar para rascunho" })).toBeTruthy();
    expect(corpo).toMatchObject({ status: "finalizado", versao: 3 });
    expect(screen.getByText(/Salvo às \d\d:\d\d/)).toBeTruthy();
  });

  it("modelo de outro escritório não aparece: a aba mostra só o que a API devolve", async () => {
    servidor.use(...criarHandlersDaProducao({ modelos: [modeloDeExemplo({ tipo: "documento" })] }));
    montar();
    await abrirModelos();
    expect(await screen.findByText("Nenhum modelo encontrado")).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Documentos Jurídicos" }));
    await abrirModelos();
    expect(await screen.findByText("Modelo de exemplo")).toBeTruthy();
  });
});
