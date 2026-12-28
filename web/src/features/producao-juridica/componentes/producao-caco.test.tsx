import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { criarHandlersDaProducao, documentoDeExemplo } from "../mocks/handlers";
import { EditorDoDocumento } from "./editor-do-documento";
import { TelaDeProducao } from "./tela-de-producao";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.useRealTimers();
});
afterAll(() => servidor.close());

function montar(no = <TelaDeProducao />) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

const opcoes = (rotulo: string) =>
  Array.from((screen.getByLabelText(rotulo) as HTMLSelectElement).options).map((o) => o.value);

describe("Produção Jurídica com o Caco (spec 090)", () => {
  it("trocar de aba muda o título, o botão e os tipos", async () => {
    servidor.use(...criarHandlersDaProducao());
    montar();
    expect(await screen.findByRole("heading", { name: "Crie sua petição com IA" })).toBeTruthy();
    expect(opcoes("Tipo de documento")).toContain("Contestação");
    fireEvent.click(screen.getByRole("tab", { name: "Contratos" }));
    expect(screen.getByRole("heading", { name: "Crie seu contrato com IA" })).toBeTruthy();
    expect(screen.getByRole("button", { name: /Gerar Contrato/ })).toBeTruthy();
    expect(opcoes("Tipo de documento")).toEqual([
      "Contrato de honorários",
      "Prestação de serviços",
      "Acordo",
      "Outro contrato",
    ]);
  });

  it("gerar manda categoria, tipo, área e pedido ao redigir e abre o editor", async () => {
    let corpo: unknown;
    const redigido = documentoDeExemplo({ nome: "Ofício — redigido", origem: "caco" });
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [redigido] }),
      http.post("*/v1/documentos-producao/redigir", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(redigido, { status: 201 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Ofícios e Comunicações" }));
    fireEvent.change(screen.getByLabelText("Área"), { target: { value: "Previdenciário" } });
    fireEvent.change(screen.getByLabelText("Tipo de documento"), {
      target: { value: "Notificação extrajudicial" },
    });
    fireEvent.change(screen.getByLabelText("Pedido ao Caco"), {
      target: { value: "Notifique o banco sobre o desconto indevido" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Gerar Ofício/ }));
    expect(await screen.findByDisplayValue("Ofício — redigido")).toBeTruthy();
    expect(corpo).toEqual({
      categoria: "oficio",
      tipoDocumento: "Notificação extrajudicial",
      area: "Previdenciário",
      pedido: "Notifique o banco sobre o desconto indevido",
    });
  });

  it("sem pedido avisa perto do botão e o 503 diz o motivo", async () => {
    servidor.use(
      ...criarHandlersDaProducao(),
      http.post("*/v1/documentos-producao/redigir", () =>
        HttpResponse.json({ status: 503, title: "x", motivo: "sem_chave" }, { status: 503 }),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: /Gerar Petição/ }));
    expect(screen.getByRole("alert").textContent).toBe("Descreva o que o Caco deve redigir.");
    fireEvent.change(screen.getByLabelText("Pedido ao Caco"), { target: { value: "Réplica" } });
    fireEvent.click(screen.getByRole("button", { name: /Gerar Petição/ }));
    expect((await screen.findByRole("alert")).textContent).toContain("Central de chaves");
  });
});

describe("atalhos e salvamento automático (spec 090)", () => {
  it("o atalho abre a aba com o tipo escolhido e foca o pedido", async () => {
    servidor.use(...criarHandlersDaProducao());
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Procuração" }));
    expect(
      screen.getByRole("tab", { name: "Documentos Jurídicos" }).getAttribute("aria-selected"),
    ).toBe("true");
    expect((screen.getByLabelText("Tipo de documento") as HTMLSelectElement).value).toBe(
      "Procuração",
    );
    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByLabelText("Pedido ao Caco")),
    );
  });

  it("?documento=<id> abre o documento direto no editor", async () => {
    const doc = documentoDeExemplo({ nome: "Redigido pelo Caco" });
    servidor.use(...criarHandlersDaProducao({ documentos: [doc] }));
    montar(<TelaDeProducao origem={{ documento: doc.id }} />);
    expect(await screen.findByDisplayValue("Redigido pelo Caco")).toBeTruthy();
  });

  it("documento que a IA não terminou avisa até a pessoa apagar a marca", async () => {
    const doc = documentoDeExemplo({ conteudo: "DOS FATOS\n\n[TEXTO INCOMPLETO: a IA parou aqui.]" });
    servidor.use(...criarHandlersDaProducao({ documentos: [doc] }));
    montar(<EditorDoDocumento id={doc.id} aoFechar={() => undefined} />);
    const texto = await screen.findByLabelText("Conteúdo do documento");
    expect(screen.getByText(/A IA parou antes do fim deste documento/)).toBeTruthy();
    fireEvent.change(texto, { target: { value: "DOS FATOS\n\nCompleto." } });
    expect(screen.queryByText(/A IA parou antes do fim deste documento/)).toBeNull();
  });

  it("o editor salva sozinho 2 s depois da última tecla, com a versão", async () => {
    const doc = documentoDeExemplo({ versao: 7 });
    const corpos: unknown[] = [];
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [doc] }),
      http.put("*/v1/documentos-producao/:id", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ ...doc, versao: 8 });
      }),
    );
    montar(<EditorDoDocumento id={doc.id} aoFechar={() => undefined} />);
    const texto = await screen.findByLabelText("Conteúdo do documento");
    vi.useFakeTimers({ shouldAdvanceTime: true });
    fireEvent.change(texto, { target: { value: "Texto novo" } });
    await act(() => vi.advanceTimersByTimeAsync(1500));
    expect(corpos).toHaveLength(0);
    await act(() => vi.advanceTimersByTimeAsync(600));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({ conteudo: "Texto novo", versao: 7 });
    expect(await screen.findByText(/Salvo às \d\d:\d\d/)).toBeTruthy();
  });
});
