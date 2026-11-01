import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaProducao, documentoDeExemplo } from "../mocks/handlers";
import { validarOrigemDaPeca } from "../origem";
import { TelaDeProducao } from "./tela-de-producao";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CLIENTE = "00000000-0000-4000-8000-0000000000c1";
const ORIGEM = validarOrigemDaPeca({
  movimentacao: "00000000-0000-4000-8000-0000000000e1",
  processo: "00000000-0000-4000-8000-0000000000b1",
  cliente: CLIENTE,
  assunto: "Intimação para contestar",
  numero: "0001234-56.2026.8.26.0100",
});

function pasta() {
  return { id: CLIENTE, nome: "Cliente de exemplo", cpfCnpj: "12345678900", rg: "", contatos: [] };
}

function montar(aoLimpar = () => {}) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeProducao origem={ORIGEM} aoLimparOrigem={aoLimpar} />
    </QueryClientProvider>,
  );
}

function corpos() {
  const lista: unknown[] = [];
  servidor.use(
    ...criarHandlersDaProducao({ documentos: [documentoDeExemplo()] }),
    http.get("*/v1/clientes/:id", () => HttpResponse.json(pasta())),
    http.post("*/v1/documentos-producao", async ({ request }) => {
      lista.push(await request.json());
      return HttpResponse.json(documentoDeExemplo(), { status: 201 });
    }),
  );
  return lista;
}

describe("peça a partir de uma movimentação", () => {
  it("mostra a faixa e manda cliente, processo e movimentação", async () => {
    const enviados = corpos();
    let limpou = false;
    montar(() => (limpou = true));
    expect(screen.getByText("peça a partir de uma movimentação")).toBeTruthy();
    expect(screen.getByText("Intimação para contestar")).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Usar modelo" }));
    fireEvent.click(await screen.findByRole("button", { name: "Criar documento" }));
    await waitFor(() => expect(limpou).toBe(true));
    expect(enviados[0]).toMatchObject({
      clienteId: CLIENTE,
      processoId: ORIGEM.processo,
      movimentacaoId: ORIGEM.movimentacao,
      preencherQualificacao: true,
    });
  });

  it("o aviso mostra o que a pasta tem e o interruptor desligado manda false", async () => {
    const enviados = corpos();
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Usar modelo" }));
    expect(await screen.findByText("CPF/CNPJ")).toBeTruthy();
    expect(screen.getByText("RG — em branco")).toBeTruthy();
    fireEvent.click(screen.getByRole("switch", { name: "Preencher a qualificação" }));
    expect(screen.getByText(/Desligado: os campos saem como/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Criar documento" }));
    await waitFor(() => expect(enviados).toHaveLength(1));
    expect(enviados[0]).toMatchObject({ preencherQualificacao: false });
  });

  it("no 404 da movimentação a faixa some e aparece o aviso da API", async () => {
    servidor.use(
      ...criarHandlersDaProducao(),
      http.get("*/v1/clientes/:id", () => HttpResponse.json(pasta())),
      http.post("*/v1/documentos-producao", () =>
        HttpResponse.json({ status: 404, title: "Movimentação não encontrada" }, { status: 404 }),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Usar modelo" }));
    fireEvent.click(await screen.findByRole("button", { name: "Criar documento" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Movimentação não encontrada.");
    expect(screen.queryByText("peça a partir de uma movimentação")).toBeNull();
  });
});
