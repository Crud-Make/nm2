import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarFichas } from "../mocks/dados";
import { criarHandlersDeProcessos } from "../mocks/handlers";
import { FichaDoProcesso } from "./ficha";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const [comPrazo, semCliente] = criarFichas();
const ID_COM_PRAZO = comPrazo?.id ?? "";
const ID_SEM_CLIENTE = semCliente?.id ?? "";

function montar(id: string) {
  servidor.use(...criarHandlersDeProcessos());
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <FichaDoProcesso id={id} aoVoltar={() => {}} />
    </QueryClientProvider>,
  );
}

describe("ficha do processo", () => {
  it("mostra como o cliente foi achado e a leitura da movimentação", async () => {
    montar(ID_COM_PRAZO);
    expect(await screen.findByText("Ligado pelo agente pelo CPF")).toBeTruthy();
    expect(screen.getByText("Intimação para manifestação em 15 dias úteis.")).toBeTruthy();
    expect(screen.getByText(/O juiz pediu uma manifestação/)).toBeTruthy();
    expect(screen.getByText(/Avisada ao cliente em/)).toBeTruthy();
    expect(screen.getByText("Lançada pela equipe")).toBeTruthy();
    expect(screen.getByText(/Feriado local não entra/)).toBeTruthy();
  });

  it("liga o processo sem cliente pela busca de contato", async () => {
    montar(ID_SEM_CLIENTE);
    expect(await screen.findByText("a conferir")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Ligar a um cliente" }));
    fireEvent.change(screen.getByLabelText("Buscar cliente"), { target: { value: "Dois" } });
    fireEvent.click(await screen.findByRole("button", { name: "Cliente Exemplo Dois" }));
    expect(await screen.findByText("Ligado pela equipe")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Trocar cliente" })).toBeTruthy();
  });

  it("lança movimentação manual e ela entra na linha do tempo", async () => {
    montar(ID_SEM_CLIENTE);
    fireEvent.click(await screen.findByRole("button", { name: "Lançar movimentação" }));
    fireEvent.change(screen.getByLabelText("Data da movimentação"), {
      target: { value: "2026-10-27" },
    });
    fireEvent.change(screen.getByLabelText("Texto"), { target: { value: "Audiência marcada." } });
    fireEvent.submit(screen.getByRole("form", { name: "Lançar movimentação" }));
    expect(await screen.findByText("27/10/2026")).toBeTruthy();
  });

  it("lança prazo, mostra a data limite do servidor e marca como cumprido", async () => {
    montar(ID_SEM_CLIENTE);
    fireEvent.click(await screen.findByRole("button", { name: "Lançar prazo" }));
    fireEvent.change(screen.getByLabelText("Dias"), { target: { value: "5" } });
    fireEvent.submit(screen.getByRole("form", { name: "Prazo" }));
    expect(await screen.findByText(/5 dias úteis/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Marcar prazo como cumprido" }));
    expect(await screen.findByText(/Cumprido em/)).toBeTruthy();
  });

  it("corrige a leitura e marca como corrigida pela equipe", async () => {
    montar(ID_SEM_CLIENTE);
    fireEvent.click(await screen.findByRole("button", { name: "Corrigir leitura" }));
    const form = screen.getByRole("form", { name: "Corrigir leitura" });
    fireEvent.change(within(form).getByLabelText("Tipo"), { target: { value: "despacho" } });
    fireEvent.change(within(form).getByLabelText("Resumo para a equipe"), {
      target: { value: "Despacho de exemplo." },
    });
    fireEvent.change(within(form).getByLabelText(/Resumo para o cliente/), {
      target: { value: "O juiz deu um andamento." },
    });
    fireEvent.submit(form);
    expect(await screen.findByText(/corrigida pela equipe/)).toBeTruthy();
    expect(screen.queryByText("a conferir")).toBeNull();
  });

  it("edita os dados do processo", async () => {
    montar(ID_COM_PRAZO);
    fireEvent.click(await screen.findByRole("button", { name: "Editar dados" }));
    fireEvent.change(screen.getByLabelText("Área"), { target: { value: "" } });
    fireEvent.click(screen.getByLabelText("Segredo de justiça"));
    fireEvent.submit(screen.getByRole("form", { name: "Editar dados do processo" }));
    expect(await screen.findByText("não informada")).toBeTruthy();
    expect(screen.getByText(/Sim: o andamento não é contado ao cliente/)).toBeTruthy();
  });

  it("processo de outro escritório ou apagado mostra não encontrado", async () => {
    montar("99999999-0000-4000-8000-000000000000");
    expect(await screen.findByText("Processo não encontrado")).toBeTruthy();
  });

  it("413 mostra o title do servidor perto do formulário", async () => {
    montar(ID_SEM_CLIENTE);
    servidor.use(
      http.post("*/v1/processos/:id/movimentacoes", () =>
        HttpResponse.json({ status: 413, title: "Texto grande demais" }, { status: 413 }),
      ),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Lançar movimentação" }));
    fireEvent.change(screen.getByLabelText("Texto"), { target: { value: "Texto qualquer." } });
    fireEvent.submit(screen.getByRole("form", { name: "Lançar movimentação" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Texto grande demais");
  });
});
