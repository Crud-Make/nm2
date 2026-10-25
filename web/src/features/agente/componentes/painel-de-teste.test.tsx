import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PedidoDeTeste, TesteAgente } from "../api/teste";
import { criarHandlersDoTeste } from "../mocks/teste";
import { PainelDeTeste } from "./painel-de-teste";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(temRascunho = true) {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDeTeste temRascunho={temRascunho} />
    </QueryClientProvider>,
  );
}

function testar(texto = "Quanto custa um divórcio?") {
  fireEvent.change(screen.getByLabelText("Mensagem do cliente"), { target: { value: texto } });
  fireEvent.click(screen.getByRole("button", { name: "Testar mensagem" }));
}

const base: TesteAgente = {
  respostas: [],
  vetos: [],
  ferramentas: [],
  tokensEntrada: 1500,
  tokensSaida: 90,
  custoCentavos: 12.5,
};

function falha(status: number, title: string) {
  return http.post("*/v1/agentes/:papel/testar", () =>
    HttpResponse.json({ status, title }, { status }),
  );
}

describe("PainelDeTeste", () => {
  it("avisa que o teste gasta e que nada vai ao cliente, sem pedir nada na montagem", () => {
    montar();
    expect(screen.getByText(/é cobrado como uma conversa/)).toBeTruthy();
    expect(screen.getByText(/Nada é enviado ao/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Testar mensagem" }).hasAttribute("disabled")).toBe(
      true,
    );
  });

  it("mostra as mensagens que sairiam na ordem, tokens e custo em reais", async () => {
    let pedido: PedidoDeTeste | undefined;
    servidor.use(
      http.post("*/v1/agentes/:papel/testar", async ({ request, params }) => {
        expect(params.papel).toBe("atendimento");
        pedido = (await request.json()) as PedidoDeTeste;
        await delay(20);
        return HttpResponse.json({ ...base, respostas: ["Primeira", "Segunda"] });
      }),
    );
    montar();
    testar();
    expect(await screen.findByText("Testando…")).toBeTruthy();
    const itens = await screen.findAllByRole("listitem");
    expect(itens.map((item) => item.textContent)).toEqual(["Primeira", "Segunda"]);
    expect(pedido).toEqual({ mensagem: "Quanto custa um divórcio?", versao: "rascunho" });
    expect(screen.getByText(/1\.500 tokens de entrada/).textContent).toMatch(/R\$\s0,125/);
  });

  it("sem rascunho testa a versão publicada e não oferece a escolha", async () => {
    let versao: string | undefined;
    servidor.use(
      http.post("*/v1/agentes/:papel/testar", async ({ request }) => {
        versao = ((await request.json()) as PedidoDeTeste).versao;
        return HttpResponse.json({ ...base, respostas: ["Ok"] });
      }),
    );
    montar(false);
    expect(screen.queryByRole("radio")).toBeNull();
    testar();
    await screen.findByText("Ok");
    expect(versao).toBe("publicada");
  });

  it("mostra o motivo quando passaria ao advogado", async () => {
    servidor.use(...criarHandlersDoTeste({ resultado: { ...base, passaria: "pediu advogado" } }));
    montar();
    testar();
    expect(await screen.findByText("Passaria ao advogado:")).toBeTruthy();
    expect(screen.getByText(/pediu advogado/)).toBeTruthy();
  });

  it("traduz os vetos que barraram, na ordem", async () => {
    const resultado = { ...base, respostas: ["Ok"], vetos: ["promessa_juridica", "repeticao"] };
    servidor.use(...criarHandlersDoTeste({ resultado }));
    montar();
    testar();
    expect(await screen.findByText("Barrado antes de sair")).toBeTruthy();
    expect(screen.getByText(/Prometia resultado/)).toBeTruthy();
    expect(screen.getByText(/Repetia uma mensagem/)).toBeTruthy();
    expect(document.body.textContent).not.toMatch(/promessa_juridica/);
  });
});

describe("PainelDeTeste com erro", () => {
  it("409 sem chave diz que a IA não foi configurada", async () => {
    servidor.use(falha(409, "A IA ainda não foi configurada no servidor"));
    montar();
    testar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "A IA ainda não foi configurada no servidor.",
    );
  });

  it("409 sem rascunho pede para escolher a publicada", async () => {
    servidor.use(falha(409, "Não há rascunho para testar"));
    montar();
    testar();
    expect((await screen.findByRole("alert")).textContent).toMatch(/Não há mais rascunho/);
  });

  it("503 pede para tentar de novo e libera o botão", async () => {
    servidor.use(falha(503, "A IA não respondeu; tente de novo em instantes"));
    montar();
    testar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "A IA não respondeu; tente de novo.",
    );
    expect(screen.getByRole("button", { name: "Testar mensagem" }).hasAttribute("disabled")).toBe(
      false,
    );
  });
});
