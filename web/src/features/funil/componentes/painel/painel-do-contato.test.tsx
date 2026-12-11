import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { ParecerContato } from "../../api/parecer";
import { PainelDoContato } from "./painel-do-contato";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const CONVERSA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const ETAPA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c12";

const pronto: ParecerContato = {
  estado: "pronto",
  conversaId: CONVERSA,
  parecer: {
    resumo: "Exemplo de resumo.",
    emQuePe: "Exemplo de andamento.",
    oQueFalta: "Exemplo do que falta.",
    pontosDeAtencao: [],
    etapaSugerida: {
      etapaId: ETAPA,
      chave: "documentos",
      rotulo: "Documentos",
      porque: "Exemplo.",
    },
    dicas: [],
    mensagemSugerida: "Texto de exemplo",
    quandoFalar: "agora",
    limitacao: "",
  },
};

function parecer(corpo: ParecerContato, janelaAbertaAte?: string) {
  const aberta = janelaAbertaAte ?? new Date(Date.now() + 3_600_000).toISOString();
  servidor.use(
    http.get("*/v1/contatos/:id/parecer", () => HttpResponse.json(corpo)),
    http.get("*/v1/contatos/:id/reunioes-venda", () => HttpResponse.json([])),
    http.get("*/v1/conversas/:id", () =>
      HttpResponse.json({ id: CONVERSA, janelaAbertaAte: aberta }),
    ),
  );
}

function EscolherTemplate({ conversaId }: { conversaId: string }) {
  return <p>Escolher template de {conversaId}</p>;
}

function montar(aoMover = vi.fn(), aoFechar = vi.fn()) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDoContato
        contato={{
          contatoId: CONTATO,
          nome: "Contato Exemplo",
          telefone: "5500000000000",
          etapaRotulo: "Lead novo",
        }}
        template={EscolherTemplate}
        ligacoes={() => null}
        reunioes={() => null}
        aoFechar={aoFechar}
        aoMover={aoMover}
      />
    </QueryClientProvider>,
  );
  return { aoMover, aoFechar };
}

describe("PainelDoContato", () => {
  it("mostra cabeçalho e o parecer; mover usa a etapa sugerida", async () => {
    parecer(pronto);
    const { aoMover } = montar();
    expect(screen.getByText("Contato Exemplo")).toBeTruthy();
    expect(screen.getByText("Lendo a conversa")).toBeTruthy();
    expect(await screen.findByText("Exemplo de resumo.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Mover para Documentos" }));
    expect(aoMover).toHaveBeenCalledWith(ETAPA, "Documentos");
  });

  it("envia o texto editado na tela", async () => {
    parecer(pronto);
    let enviado: unknown;
    servidor.use(
      http.post("*/v1/conversas/:id/mensagens", async ({ request }) => {
        enviado = await request.json();
        return HttpResponse.json({}, { status: 201 });
      }),
    );
    montar();
    const caixa = await screen.findByLabelText("Mensagem sugerida");
    fireEvent.change(caixa, { target: { value: "Texto editado" } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar mensagem" }));
    expect(await screen.findByText("Mensagem enviada.")).toBeTruthy();
    expect(enviado).toMatchObject({ texto: "Texto editado" });
  });

  it("mostra o motivo do envio recusado", async () => {
    parecer(pronto);
    servidor.use(
      http.post("*/v1/conversas/:id/mensagens", () =>
        HttpResponse.json({ title: "a janela de 24 h está fechada" }, { status: 409 }),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Enviar mensagem" }));
    expect(
      await screen.findByText("Não foi possível enviar: a janela de 24 h está fechada"),
    ).toBeTruthy();
  });

  it("sem mensagem sugerida, a caixa pede que escreva", async () => {
    parecer({ ...pronto, parecer: { ...pronto.parecer!, mensagemSugerida: "" } });
    montar();
    const caixa = await screen.findByPlaceholderText("Sem mensagem sugerida. Escreva a sua.");
    expect(caixa).toBeTruthy();
  });

  it("sem conversa, diz que não há o que ler", async () => {
    parecer({ estado: "sem_conversa" });
    montar();
    expect(await screen.findByText("Não há conversa para ler")).toBeTruthy();
  });

  it("sem parecer, mostra o motivo e tenta de novo", async () => {
    parecer({ estado: "sem_parecer", motivo: "O limite de uso do mês foi atingido" });
    montar();
    expect(
      await screen.findByText("Não consegui montar o parecer: O limite de uso do mês foi atingido"),
    ).toBeTruthy();
    parecer(pronto);
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Exemplo de resumo.")).toBeTruthy();
  });

  it("Esc fecha o painel", () => {
    parecer(pronto);
    const { aoFechar } = montar();
    fireEvent.keyDown(window, { key: "Escape" });
    expect(aoFechar).toHaveBeenCalled();
  });
});

describe("PainelDoContato, janela de 24 h", () => {
  it("janela fechada pela conversa oferece o template sem chamar o envio", async () => {
    parecer(pronto, new Date(Date.now() - 60_000).toISOString());
    let chamou = false;
    servidor.use(
      http.post("*/v1/conversas/:id/mensagens", () => {
        chamou = true;
        return HttpResponse.json({}, { status: 201 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Enviar template" }));
    expect(screen.getByText(`Escolher template de ${CONVERSA}`)).toBeTruthy();
    const enviar = screen.getByRole("button", { name: "Enviar mensagem" });
    expect(enviar.hasAttribute("disabled")).toBe(true);
    fireEvent.click(enviar);
    expect(chamou).toBe(false);
  });

  it("409 de janela, como reserva, oferece o template da conversa", async () => {
    parecer(pronto);
    servidor.use(
      http.post("*/v1/conversas/:id/mensagens", () =>
        HttpResponse.json({ title: "janela de 24 h fechada" }, { status: 409 }),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Enviar mensagem" }));
    fireEvent.click(await screen.findByRole("button", { name: "Enviar template" }));
    expect(screen.getByText(`Escolher template de ${CONVERSA}`)).toBeTruthy();
  });
});
