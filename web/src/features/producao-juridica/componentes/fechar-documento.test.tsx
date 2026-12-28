import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaProducao, documentoDeExemplo } from "../mocks/handlers";
import { TelaDeProducao } from "./tela-de-producao";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const URL = "*/v1/documentos-producao/:id";
interface Gravado {
  conteudo: string;
  versao: number;
}

// guarda cada gravação; o servidor recusa versão velha, como o de verdade
async function abrir({ espera = 0, fora = false, antes = () => {} } = {}) {
  const doc = documentoDeExemplo({ versao: 1 });
  const gravados: Gravado[] = [];
  const estado = { fora };
  servidor.use(
    ...criarHandlersDaProducao({ documentos: [doc] }),
    http.put(URL, async ({ request }) => {
      const corpo = (await request.json()) as Gravado;
      if (estado.fora) return new HttpResponse(null, { status: 503 });
      if (corpo.versao !== gravados.length + 1) return new HttpResponse(null, { status: 409 });
      gravados.push(corpo);
      await delay(espera);
      return HttpResponse.json({ ...doc, ...corpo, versao: corpo.versao + 1 });
    }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeProducao />
    </QueryClientProvider>,
  );
  const abrirPeca = await screen.findByRole("button", { name: "Documento de exemplo" });
  antes();
  fireEvent.click(abrirPeca);
  const campo = await screen.findByLabelText<HTMLTextAreaElement>("Conteúdo do documento");
  return { gravados, campo, estado };
}

const escrever = (campo: HTMLElement, value: string) =>
  fireEvent.change(campo, { target: { value } });
const esc = () => fireEvent.keyDown(window, { key: "Escape" });
const fundo = () => {
  const alvo = screen.getByRole("dialog").previousElementSibling;
  if (alvo === null) throw new Error("janela sem fundo");
  fireEvent.click(alvo);
};
const fechou = () => waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());

describe("fechar a peça", () => {
  it.each([
    ["Esc", esc],
    ["o clique fora", fundo],
  ])("%s grava o que falta antes de fechar", async (_nome, sair) => {
    const { gravados, campo } = await abrir();
    escrever(campo, "Texto corrigido");
    sair();
    await fechou();
    expect(gravados.map((g) => g.conteudo)).toEqual(["Texto corrigido"]);
  });

  it("sem alteração, fecha na hora e não grava", async () => {
    const { gravados } = await abrir();
    esc();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(gravados).toEqual([]);
  });

  it("não gravou: fica aberta com o texto e avisa; quando grava, fecha", async () => {
    const { gravados, campo, estado } = await abrir({ fora: true });
    escrever(campo, "Texto corrigido");
    esc();
    expect((await screen.findByRole("alert")).textContent).toContain("Não foi possível salvar");
    expect(campo.value).toBe("Texto corrigido");
    estado.fora = false;
    esc();
    await fechou();
    expect(gravados.map((g) => g.conteudo)).toEqual(["Texto corrigido"]);
  });

  it("quem quiser sai sem salvar, mas só pelo botão que diz isso", async () => {
    const { campo } = await abrir({ fora: true });
    escrever(campo, "Texto corrigido");
    esc();
    fireEvent.click(await screen.findByRole("button", { name: "Fechar sem salvar" }));
    await fechou();
  });

  it("com um salvamento no meio, espera e grava o resto sem brigar com ele", async () => {
    const { gravados, campo } = await abrir({ espera: 60 });
    escrever(campo, "Primeira parte");
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    await screen.findByText("Salvando…");
    escrever(campo, "Primeira parte e o resto");
    esc();
    await fechou();
    expect(gravados.map((g) => g.conteudo)).toEqual(["Primeira parte", "Primeira parte e o resto"]);
  });
});

describe("o texto que só existe na tela", () => {
  it("recarregar sem internet não joga fora o que foi escrito", async () => {
    const { campo } = await abrir();
    servidor.use(
      http.put(URL, () => new HttpResponse(null, { status: 409 })),
      http.get(URL, () => HttpResponse.error()),
    );
    escrever(campo, "Só existe nesta tela");
    esc();
    fireEvent.click(await screen.findByRole("button", { name: "Recarregar documento" }));
    await screen.findByText(/Não foi possível atualizar/);
    expect(screen.getByLabelText<HTMLTextAreaElement>("Conteúdo do documento").value).toBe(
      "Só existe nesta tela",
    );
  });

  it("a peça que o Caco termina não toma o lugar da que está sendo escrita", async () => {
    const nova = documentoDeExemplo({ id: "doc-novo", nome: "Réplica", conteudo: "Do Caco" });
    let pronta = false;
    const { campo } = await abrir({
      antes: () => {
        servidor.use(
          http.post("*/v1/documentos-producao/redigir", async () => {
            await delay(60);
            pronta = true;
            return HttpResponse.json(nova, { status: 201 });
          }),
        );
        fireEvent.change(screen.getByLabelText("Pedido ao Caco"), { target: { value: "Réplica" } });
        fireEvent.click(screen.getByRole("button", { name: /Gerar Petição/ }));
      },
    });
    escrever(campo, "Texto da peça aberta");
    await waitFor(() => expect(pronta).toBe(true));
    await delay(30);
    expect(screen.getByLabelText<HTMLInputElement>("Nome do documento").value).toBe(
      "Documento de exemplo",
    );
    expect(campo.value).toBe("Texto da peça aberta");
  });
});
