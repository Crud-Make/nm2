import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { FiltrosDaCaixa } from "../../busca";
import { handlerDeContagem } from "../../mocks/busca";
import { handlersDeEtiquetas } from "../../mocks/etiquetas";
import { criarConversas } from "../../mocks/dados";
import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { CaixaDeEntrada } from "../caixa-de-entrada";

// as duas primeiras conversas do mock viram clientes, e só a primeira está parada
vi.mock("../../mocks/dados", async (original) => {
  const real = await original<typeof import("../../mocks/dados")>();
  return {
    ...real,
    criarConversas: (agora?: number) =>
      real.criarConversas(agora).map((c, i) => ({
        ...c,
        tipoContato: i < 2 ? "cliente" : "lead",
        parada:
          i === 0
            ? {
                faixa: "critica",
                desde: c.ultimaMensagemEm,
                vez: "escritorio",
                motivo: "silencio",
              }
            : undefined,
      })),
  };
});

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
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <CaixaDeEntrada
        filtros={filtros}
        euId="eu"
        euNome="Ana"
        admin={false}
        aoMudar={aoMudar}
      />
    </QueryClientProvider>,
  );
  return aoMudar;
}

describe("busca e contadores", () => {
  it("só envia o termo à URL após 300 ms e com 2+ letras", () => {
    vi.useFakeTimers();
    const aoMudar = montar({ aba: "todas" });
    const campo = screen.getByPlaceholderText(
      "Buscar por nome, telefone ou mensagem",
    );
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
    const campo = screen.getByPlaceholderText(
      "Buscar por nome, telefone ou mensagem",
    );
    expect((campo as HTMLInputElement).value).toBe("maria");
  });

  it("abas mostram a contagem da API", async () => {
    montar({ aba: "todas" });
    expect(
      await screen.findByRole("tab", { name: /Fila\s*\d+/ }, { timeout: 4000 }),
    ).toBeTruthy();
    expect(
      await screen.findByRole(
        "tab",
        { name: /Todas\s*\d+/ },
        { timeout: 4000 },
      ),
    ).toBeTruthy();
  });

  it("sem resultado com filtro mostra Limpar filtros, nunca a caixa vazia", async () => {
    const aoMudar = montar({ aba: "todas", busca: "zzz" });
    expect(
      await screen.findByText("Nenhuma conversa com esses filtros"),
    ).toBeTruthy();
    expect(screen.queryByText("Nenhuma conversa ainda")).toBeNull();
    const [daBarra, doVazio] = screen.getAllByRole("button", {
      name: "Limpar filtros",
    });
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

function montarComMock(filtros: FiltrosDaCaixa, aoMudar = vi.fn()) {
  servidor.use(...criarHandlersDaCaixa({ eu: { id: "eu", nome: "Ana" } }));
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const tela = (f: FiltrosDaCaixa) => (
    <QueryClientProvider client={queryClient}>
      <CaixaDeEntrada
        filtros={f}
        euId="eu"
        euNome="Ana"
        admin={false}
        aoMudar={aoMudar}
      />
    </QueryClientProvider>
  );
  const { rerender } = render(tela(filtros));
  return { aoMudar, trocar: (f: FiltrosDaCaixa) => rerender(tela(f)) };
}

const [primeira = "", segunda = ""] = criarConversas().map(
  (c) => c.contato.nome,
);

describe("lead, cliente e paradas", () => {
  it("clicar em Clientes muda a URL e a lista mostra só clientes", async () => {
    const { aoMudar, trocar } = montarComMock({ aba: "todas" });
    fireEvent.click(screen.getByRole("button", { name: "Clientes" }));
    expect(aoMudar).toHaveBeenCalledWith({
      tipo: "cliente",
      conversa: undefined,
    });
    trocar({ aba: "todas", tipo: "cliente" });
    expect(
      await screen.findByRole("tab", { name: /Todas\s*2/ }, { timeout: 4000 }),
    ).toBeTruthy();
    const lista = screen.getByRole("tabpanel");
    expect(await within(lista).findByText(segunda)).toBeTruthy();
    expect(within(lista).getByText(primeira)).toBeTruthy();
  });

  it("Paradas liga e desliga pela URL e o contador da aba acompanha", async () => {
    const { aoMudar, trocar } = montarComMock({
      aba: "todas",
      tipo: "cliente",
    });
    fireEvent.click(screen.getByRole("button", { name: "Paradas" }));
    expect(aoMudar).toHaveBeenCalledWith({ parada: 1, conversa: undefined });
    trocar({ aba: "todas", tipo: "cliente", parada: 1 });
    expect(
      await screen.findByRole("tab", { name: /Todas\s*1/ }, { timeout: 4000 }),
    ).toBeTruthy();
    expect(
      screen
        .getByRole("button", { name: "Paradas" })
        .getAttribute("aria-pressed"),
    ).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Paradas" }));
    expect(aoMudar).toHaveBeenLastCalledWith({
      parada: undefined,
      conversa: undefined,
    });
  });
});
