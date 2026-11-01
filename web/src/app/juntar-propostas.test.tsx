import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaAgenda } from "@/features/agenda/mocks";
import { CentralDeAvisos, type Aviso } from "@/features/avisos";
import { avisosDeExemplo, criarHandlersDeAvisos } from "@/features/avisos/mocks";
import { CaixaDeEntrada } from "@/features/caixa-de-entrada";
import { criarHandlersDaCaixa } from "@/features/caixa-de-entrada/mocks";
import { criarHandlersDePropostas, propostaDeExemplo } from "@/features/propostas/mocks";

import { decisaoDaProposta, faixaDaConversa } from "./juntar-propostas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

function avisoDaProposta(): Aviso {
  return {
    id: "0199a1f0-0000-7000-8000-0000000000b1",
    tipo: "proposta_do_agente",
    gravidade: "atencao",
    titulo: "Proposta do agente",
    corpo: propostaDeExemplo.motivo,
    status: "aberto",
    criadoEm: propostaDeExemplo.criadaEm,
    destino: {
      rota: `/caixa?proposta=${propostaDeExemplo.id}`,
      rotulo: "Ver proposta",
      semPermissao: false,
    },
  };
}

describe("a rota junta a proposta às telas", () => {
  it("na Central, o aviso mostra o motivo e aprova ali", async () => {
    servidor.use(
      ...criarHandlersDeAvisos({ avisos: [avisoDaProposta()] }),
      ...criarHandlersDePropostas([propostaDeExemplo]),
    );
    montar(<CentralDeAvisos aoAbrir={() => undefined} decisaoDaProposta={decisaoDaProposta} />);
    expect(await screen.findByText(propostaDeExemplo.motivo)).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar" }));
    expect(await screen.findByText("Aprovada — pergunta enviada ao cliente")).toBeTruthy();
  });

  it("outro aviso não ganha os botões da proposta", async () => {
    servidor.use(...criarHandlersDeAvisos({ avisos: avisosDeExemplo }));
    montar(<CentralDeAvisos aoAbrir={() => undefined} decisaoDaProposta={decisaoDaProposta} />);
    expect(await screen.findByText("Conexão do WhatsApp caiu")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Aprovar" })).toBeNull();
  });

  it("no topo da conversa, a faixa traz a proposta aberta", async () => {
    servidor.use(
      ...criarHandlersDaCaixa({ eu }),
      ...criarHandlersDaAgenda(),
      ...criarHandlersDePropostas([propostaDeExemplo]),
    );
    montar(
      <CaixaDeEntrada
        filtros={{ aba: "todas", conversa: "c-maria" }}
        euId={eu.id}
        euNome={eu.nome}
        admin={false}
        aoMudar={() => undefined}
        faixa={faixaDaConversa}
      />,
    );
    const conversa = within(
      await screen.findByRole("region", { name: "Conversa com Maria Souza" }),
    );
    expect(await conversa.findByText(propostaDeExemplo.motivo)).toBeTruthy();
    expect(conversa.getByRole("button", { name: "Aprovar" })).toBeTruthy();
    expect(conversa.getByRole("button", { name: "Recusar" })).toBeTruthy();
  });
});
