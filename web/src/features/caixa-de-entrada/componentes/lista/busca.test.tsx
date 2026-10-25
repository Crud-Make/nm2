import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { FiltrosDaCaixa } from "../../busca";
import { handlerDeContagem } from "../../mocks/busca";
import { handlersDeEtiquetas } from "../../mocks/etiquetas";
import { criarConversas } from "../../mocks/dados";
import { CaixaDeEntrada } from "../caixa-de-entrada";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.useRealTimers();
});
afterAll(() => servidor.close());

const vazio = () => HttpResponse.json({ itens: [] });

function montar(filtros: FiltrosDaCaixa, aoMudar = vi.fn()) {
  const conversas = criarConversas();
  servidor.use(
    http.get("*/v1/conversas", vazio),
    handlerDeContagem(conversas, 0),
    ...handlersDeEtiquetas({ conversas, latencia: 0 }),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <CaixaDeEntrada filtros={filtros} euId="eu" euNome="Ana" admin={false} aoMudar={aoMudar} />
    </QueryClientProvider>,
  );
  return aoMudar;
}

describe("busca e contadores", () => {
  it("só envia o termo à URL após 300 ms e com 2+ letras", () => {
    vi.useFakeTimers();
    const aoMudar = montar({ aba: "todas" });
    const campo = screen.getByPlaceholderText("Buscar por nome, telefone ou mensagem");
    fireEvent.change(campo, { target: { value: "m" } });
    act(() => void vi.advanceTimersByTime(400));
    expect(aoMudar).not.toHaveBeenCalled();
    fireEvent.change(campo, { target: { value: "mar" } });
    act(() => void vi.advanceTimersByTime(299));
    expect(aoMudar).not.toHaveBeenCalled();
    act(() => void vi.advanceTimersByTime(2));
    expect(aoMudar).toHaveBeenCalledWith({ busca: "mar", conversa: undefined });
  });

  it("o termo da URL volta no campo ao recarregar", () => {
    montar({ aba: "todas", busca: "maria" });
    const campo = screen.getByPlaceholderText("Buscar por nome, telefone ou mensagem");
    expect((campo as HTMLInputElement).value).toBe("maria");
  });

  it("abas mostram a contagem da API", async () => {
    montar({ aba: "todas" });
    expect(await screen.findByRole("tab", { name: /Fila\s*\d+/ }, { timeout: 4000 })).toBeTruthy();
    expect(await screen.findByRole("tab", { name: /Todas\s*\d+/ }, { timeout: 4000 })).toBeTruthy();
  });

  it("sem resultado com filtro mostra Limpar filtros, nunca a caixa vazia", async () => {
    const aoMudar = montar({ aba: "todas", busca: "zzz" });
    expect(await screen.findByText("Nenhuma conversa com esses filtros")).toBeTruthy();
    expect(screen.queryByText("Nenhuma conversa ainda")).toBeNull();
    const [daBarra, doVazio] = screen.getAllByRole("button", { name: "Limpar filtros" });
    fireEvent.click(doVazio ?? document.body);
    expect(daBarra).toBeTruthy();
    expect(aoMudar).toHaveBeenCalledWith({
      canal: undefined,
      naoLidas: undefined,
      busca: undefined,
      numero: undefined,
      etiquetas: undefined,
      modoEtiquetas: undefined,
    });
  });

  it("sem filtro e sem conversa mantém a mensagem de caixa vazia", async () => {
    montar({ aba: "todas" });
    expect(await screen.findByText("Nenhuma conversa ainda")).toBeTruthy();
  });
});
