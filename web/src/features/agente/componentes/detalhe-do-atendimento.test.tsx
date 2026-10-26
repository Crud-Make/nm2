import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { AtendimentoDetalhe } from "../api/atendimentos";
import type { BuscaDoAgente } from "../busca";
import { ATENDIMENTOS_DE_EXEMPLO, criarHandlersDosAtendimentos } from "../mocks/atendimentos";
import { criarHandlersDoAgente } from "../mocks/handlers";
import { TelaDoAgente } from "./tela-do-agente";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function ComBusca({ inicial }: { inicial: BuscaDoAgente }) {
  const [busca, setBusca] = useState(inicial);
  return (
    <TelaDoAgente
      admin
      busca={busca}
      aoMudar={(mudanca) => setBusca((atual) => ({ ...atual, ...mudanca }))}
    />
  );
}

function montar(inicial: BuscaDoAgente) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <ComBusca inicial={inicial} />
    </QueryClientProvider>,
  );
}

const [passou, removido] = ATENDIMENTOS_DE_EXEMPLO as [AtendimentoDetalhe, AtendimentoDetalhe];

describe("Detalhe do atendimento", () => {
  it("abre pela lista e mostra mensagens, ferramentas, vetos e o motivo em destaque", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar({ aba: "atendimentos" });
    fireEvent.click(await screen.findByRole("button", { name: /Cliente de exemplo/ }));
    expect(await screen.findByText(/Passou ao advogado porque:/)).toBeTruthy();
    expect(screen.getByText(/Quero falar com o doutor/)).toBeTruthy();
    expect(screen.getByText("Nenhuma mensagem saiu ao cliente neste atendimento.")).toBeTruthy();
    expect(screen.getByText("Passar ao advogado")).toBeTruthy();
    expect(screen.getByText("prometia resultado")).toBeTruthy();
    const link = screen.getByRole("link", { name: "Abrir a conversa" });
    expect(link.getAttribute("href")).toBe(`/caixa?conversa=${passou.conversaId}`);
    fireEvent.click(screen.getByRole("button", { name: "Voltar à lista" }));
    expect(await screen.findByText("Últimos 30 dias")).toBeTruthy();
  });

  it("clicar na versão abre o texto daquela versão", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar({ aba: "atendimentos", atendimento: passou.id });
    fireEvent.click(await screen.findByRole("button", { name: "Versão 1 das instruções" }));
    expect(await screen.findByText(/Instruções de exemplo do atendimento/)).toBeTruthy();
  });

  it("sem versão gravada, contato removido e sem dado pessoal", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar({ aba: "atendimentos", atendimento: removido.id });
    expect(await screen.findByRole("heading", { name: "contato removido" })).toBeTruthy();
    expect(screen.getByText(/versão não registrada/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /das instruções/ })).toBeNull();
  });

  it("mensagem sem texto aparece pelo tipo", async () => {
    const audio: AtendimentoDetalhe = {
      ...removido,
      mensagensDoCliente: [{ texto: "", tipo: "audio", em: "2026-10-23T10:00:00Z" }],
    };
    servidor.use(
      ...criarHandlersDosAtendimentos({ atendimentos: [audio] }),
      ...criarHandlersDoAgente(),
    );
    montar({ aba: "atendimentos", atendimento: audio.id });
    expect(await screen.findByText("Áudio")).toBeTruthy();
  });

  it("atendimento de outro escritório: 404 com texto próprio; falha de rede pede para tentar de novo", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar({ aba: "atendimentos", atendimento: "a0000000-0000-4000-8000-0000000000ff" });
    expect(await screen.findByText("Atendimento não encontrado neste escritório")).toBeTruthy();
    cleanup();
    servidor.use(http.get("*/v1/atendimentos/:id", () => new HttpResponse(null, { status: 503 })));
    montar({ aba: "atendimentos", atendimento: passou.id });
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível ler o atendimento.",
    );
  });

  it("falha do resumo e da lista mostram o erro de cada um", async () => {
    servidor.use(
      http.get("*/v1/atendimentos/resumo", () => new HttpResponse(null, { status: 503 })),
      http.get("*/v1/atendimentos", () => new HttpResponse(null, { status: 503 })),
      ...criarHandlersDoAgente(),
    );
    montar({ aba: "atendimentos" });
    expect(await screen.findByText("Não foi possível ler o resumo dos atendimentos.")).toBeTruthy();
    expect(await screen.findByText("Não foi possível ler os atendimentos.")).toBeTruthy();
  });
});
