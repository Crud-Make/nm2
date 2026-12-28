import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { setupServer } from "msw/node";
import { useState } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaAgenda } from "@/features/agenda/mocks";

import type { FiltrosDaCaixa } from "../busca";
import { criarHandlersDaCaixa } from "../mocks/handlers";
import { CaixaDeEntrada } from "./caixa-de-entrada";

const ana = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// a rota de verdade guarda os filtros na URL; aqui, no estado
function Rota({ euId }: { euId: string }) {
  const [filtros, setFiltros] = useState<FiltrosDaCaixa>({ aba: "minhas" });
  return (
    <>
      {["c-beatriz", "c-maria"].map((conversa) => (
        <button
          key={conversa}
          type="button"
          onClick={() => setFiltros({ aba: "minhas", conversa })}
        >
          abrir {conversa}
        </button>
      ))}
      <CaixaDeEntrada
        filtros={filtros}
        euId={euId}
        euNome={ana.nome}
        admin={false}
        aoMudar={(m) => setFiltros((f) => ({ ...f, ...m }))}
      />
    </>
  );
}

function montar(euId = ana.id) {
  servidor.use(...criarHandlersDaCaixa({ eu: { ...ana, id: euId } }), ...criarHandlersDaAgenda());
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const tela = render(
    <QueryClientProvider client={queryClient}>
      <Rota euId={euId} />
    </QueryClientProvider>,
  );
  return { queryClient, tela };
}

async function abrir(conversa: string) {
  fireEvent.click(screen.getByRole("button", { name: `abrir ${conversa}` }));
  return screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Mensagem" });
}

// a conversa da Maria espera alguém: assumir abre a caixa de mensagem
async function assumirMaria() {
  fireEvent.click(screen.getByRole("button", { name: "abrir c-maria" }));
  const [assumir] = await screen.findAllByRole("button", { name: "Assumir" });
  fireEvent.click(assumir ?? document.body);
  return screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Mensagem" });
}

const escrever = (campo: HTMLElement, value: string) =>
  fireEvent.change(campo, { target: { value } });

describe("rascunho da resposta", () => {
  it("buscar outro cliente fecha a conversa e o texto volta quando ela reabre", async () => {
    montar();
    escrever(await abrir("c-beatriz"), "Beatriz, sobre o contrato");
    escrever(screen.getByRole("searchbox", { name: "Buscar conversas" }), "Maria");
    expect(await screen.findByText("Escolha uma conversa")).toBeTruthy();
    expect((await abrir("c-beatriz")).value).toBe("Beatriz, sobre o contrato");
  });

  it("cada conversa tem o seu, e o enviado não volta", async () => {
    montar();
    escrever(await abrir("c-beatriz"), "Só para a Beatriz");
    expect((await assumirMaria()).value).toBe("");
    const campo = await abrir("c-beatriz");
    expect(campo.value).toBe("Só para a Beatriz");
    fireEvent.keyDown(campo, { key: "Enter" });
    expect(campo.value).toBe("");
    await abrir("c-maria");
    expect((await abrir("c-beatriz")).value).toBe("");
  });

  it("outra pessoa no mesmo navegador não vê", async () => {
    const { tela } = montar();
    escrever(await assumirMaria(), "Texto da Ana");
    tela.unmount();
    montar("0199a1f0-0000-7000-8000-000000000009");
    expect((await assumirMaria()).value).toBe("");
  });

  it("a sessão acabou: o rascunho some da memória", async () => {
    const { queryClient, tela } = montar();
    escrever(await abrir("c-beatriz"), "Texto antes de sair");
    act(() => {
      queryClient.setQueryData(["sessao"], null);
    });
    tela.unmount();
    montar();
    const campo = await abrir("c-beatriz");
    await waitFor(() => expect(campo.value).toBe(""));
  });
});
