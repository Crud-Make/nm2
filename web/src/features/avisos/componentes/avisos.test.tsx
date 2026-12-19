import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Aviso } from "../api/avisos";
import { numeroDoSino } from "../formatacao";
import { avisosDeExemplo, criarHandlersDeAvisos } from "../mocks/handlers";
import { CentralDeAvisos } from "./central-de-avisos";
import { Sino } from "./sino";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  localStorage.clear();
});
afterAll(() => servidor.close());

function montar(ui: React.ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
  return queryClient;
}

const [critico, conversa] = avisosDeExemplo as [Aviso, Aviso];

describe("Sino", () => {
  it("com topo, soma o extra e abre o painel com a seção em cima (spec 074, cenário 10)", async () => {
    servidor.use(...criarHandlersDeAvisos());
    const aoAbrir = vi.fn();
    montar(<Sino aoAbrir={aoAbrir} extra={3} topo={() => <p>Marcações para você</p>} />);
    expect(await screen.findByText("5")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Avisos: 5 abertos" }));
    expect(screen.getByText("Marcações para você")).toBeTruthy();
    expect(aoAbrir).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Abrir a Central de avisos" }));
    expect(aoAbrir).toHaveBeenCalledOnce();
    expect(screen.queryByText("Marcações para você")).toBeNull();
  });

  it("abrir o painel zera o número; aviso novo depois volta a contar", async () => {
    localStorage.clear();
    const novo: Aviso = {
      ...conversa,
      id: "9b1c2d3e-0000-4000-8000-000000000001",
      tipo: "conexao_caiu",
      criadoEm: new Date(Date.now() + 60_000).toISOString(),
    };
    servidor.use(...criarHandlersDeAvisos());
    const queryClient = montar(
      <Sino aoAbrir={() => undefined} topo={() => <p>Marcações para você</p>} />,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Avisos: 2 abertos" }));
    expect(await screen.findByText("Conexão do WhatsApp caiu")).toBeTruthy();
    await waitFor(() => expect(screen.getByRole("button", { name: "Avisos" })).toBeTruthy());
    servidor.use(...criarHandlersDeAvisos({ avisos: [...avisosDeExemplo, novo] }));
    await queryClient.refetchQueries();
    expect(await screen.findByRole("button", { name: "Avisos: 1 abertos" })).toBeTruthy();
  });

  it("número do sino: vazio no zero, 99+ acima de 99", () => {
    expect(numeroDoSino(0)).toBeUndefined();
    expect(numeroDoSino(7)).toBe("7");
    expect(numeroDoSino(100)).toBe("99+");
  });

  it("mostra a contagem e mantém o último número quando a API cai", async () => {
    servidor.use(...criarHandlersDeAvisos());
    const queryClient = montar(<Sino aoAbrir={() => undefined} />);
    expect(await screen.findByText("2")).toBeTruthy();
    servidor.use(http.get("*/v1/avisos/contagem", () => new HttpResponse(null, { status: 503 })));
    await queryClient.refetchQueries();
    expect(screen.getByText("2")).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

describe("CentralDeAvisos", () => {
  it("lista com gravidade, tipo e destino; atendente vê sem permissão", async () => {
    const semPermissao = { ...critico, destino: { rotulo: "Abrir Conexões", semPermissao: true } };
    servidor.use(...criarHandlersDeAvisos({ avisos: [semPermissao, conversa] }));
    const aoAbrir = vi.fn();
    montar(<CentralDeAvisos aoAbrir={aoAbrir} />);
    expect(await screen.findByText("Conexão do WhatsApp caiu")).toBeTruthy();
    expect(screen.getByText("Crítico")).toBeTruthy();
    expect(screen.getByText("Conversa aguardando")).toBeTruthy();
    expect(screen.getByText("sem permissão")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Abrir Conexões" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Abrir a conversa" }));
    expect(aoAbrir).toHaveBeenCalledWith("/caixa?aba=fila");
  });

  it("falha do atendimento automático aparece como crítico e abre a conversa", async () => {
    const rota = "/caixa?conversa=0199a1f0-0000-7000-8000-0000000000aa";
    const falhou: Aviso = {
      ...critico,
      tipo: "agente_falhou",
      titulo: "Chave do provedor recusada",
      destino: { rota, rotulo: "Abrir a conversa", semPermissao: false },
    };
    servidor.use(...criarHandlersDeAvisos({ avisos: [falhou] }));
    const aoAbrir = vi.fn();
    montar(<CentralDeAvisos aoAbrir={aoAbrir} />);
    expect(await screen.findByText("Atendimento automático falhou")).toBeTruthy();
    expect(screen.getByText("Crítico")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Abrir a conversa" }));
    expect(aoAbrir).toHaveBeenCalledWith(rota);
  });

  it("vazio e erro têm texto próprio", async () => {
    servidor.use(...criarHandlersDeAvisos({ avisos: [] }));
    montar(<CentralDeAvisos aoAbrir={() => undefined} />);
    expect(await screen.findByText("Nenhum aviso aberto")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Resolver todos" })).toBeNull();
    servidor.use(http.get("*/v1/avisos", () => new HttpResponse(null, { status: 503 })));
    montar(<CentralDeAvisos aoAbrir={() => undefined} />);
    expect((await screen.findByRole("alert")).textContent).toContain("Não foi possível carregar");
  });

  it("marcar resolvido leva o aviso para a aba Resolvidos", async () => {
    servidor.use(...criarHandlersDeAvisos({ avisos: [conversa] }));
    montar(<CentralDeAvisos aoAbrir={() => undefined} />);
    fireEvent.click(await screen.findByRole("button", { name: "Marcar resolvido" }));
    expect(await screen.findByText("Nenhum aviso aberto")).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Resolvidos" }));
    expect(await screen.findByRole("button", { name: "Reabrir" })).toBeTruthy();
  });

  it("reabrir com outro igual aberto mostra o 409", async () => {
    const resolvido = {
      ...conversa,
      id: "9b8a7c6d-1e2f-4a3b-8c9d-0e1f2a3b4c5d",
      status: "resolvido" as const,
    };
    servidor.use(...criarHandlersDeAvisos({ avisos: [conversa, resolvido] }));
    montar(<CentralDeAvisos aoAbrir={() => undefined} />);
    fireEvent.click(await screen.findByRole("tab", { name: "Resolvidos" }));
    fireEvent.click(await screen.findByRole("button", { name: "Reabrir" }));
    expect(await screen.findByText("Já existe um aviso igual aberto")).toBeTruthy();
  });

  it("resolver todos esvazia; a falha avisa para conferir", async () => {
    servidor.use(...criarHandlersDeAvisos());
    montar(<CentralDeAvisos aoAbrir={() => undefined} />);
    fireEvent.click(await screen.findByRole("button", { name: "Resolver todos" }));
    expect(await screen.findByText("Nenhum aviso aberto")).toBeTruthy();
    servidor.use(
      http.post("*/v1/avisos/resolver-todos", () => new HttpResponse(null, { status: 500 })),
      ...criarHandlersDeAvisos(),
    );
    montar(<CentralDeAvisos aoAbrir={() => undefined} />);
    const botoes = await screen.findAllByRole("button", { name: "Resolver todos" });
    fireEvent.click(botoes[0] as HTMLElement);
    await waitFor(() =>
      expect(screen.getByText(/Alguns avisos podem não ter sido resolvidos/)).toBeTruthy(),
    );
  });
});

// spec 027, cenário 7: OCR e chave do conhecimento quem resolve é a plataforma
describe("CentralDeAvisos, aviso que só a plataforma resolve", () => {
  it("diz que o suporte foi avisado, sem botão nem 'sem permissão'", async () => {
    const ocr: Aviso = {
      ...critico,
      tipo: "ocr_indisponivel",
      titulo: "Leitor de PDF fora do ar",
      destino: { rotulo: "O suporte da plataforma já foi avisado", semPermissao: false },
    };
    servidor.use(...criarHandlersDeAvisos({ avisos: [ocr] }));
    montar(<CentralDeAvisos aoAbrir={() => undefined} />);
    expect(await screen.findByText("O suporte da plataforma já foi avisado")).toBeTruthy();
    expect(screen.queryByText("sem permissão")).toBeNull();
    expect(screen.queryByRole("button", { name: /suporte/ })).toBeNull();
  });
});

describe("CentralDeAvisos, decisão da proposta", () => {
  it("mostra no aviso o que a rota passou", async () => {
    const proposta: Aviso = {
      ...conversa,
      tipo: "proposta_do_agente",
      titulo: "Proposta do agente",
      corpo: "Confirmar a audiência de 12/11 com o cliente",
      destino: { rota: "/caixa?proposta=1", rotulo: "Ver proposta", semPermissao: false },
    };
    servidor.use(...criarHandlersDeAvisos({ avisos: [proposta] }));
    montar(
      <CentralDeAvisos
        aoAbrir={() => undefined}
        decisaoDaProposta={() => <button type="button">Aprovar</button>}
      />,
    );
    expect(await screen.findByText("Confirmar a audiência de 12/11 com o cliente")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Aprovar" })).toBeTruthy();
  });
});
