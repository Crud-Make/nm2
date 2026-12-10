import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { CaixaDeEntrada } from "../caixa-de-entrada";

const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

async function abrir(conversa: string, nome: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <CaixaDeEntrada
        filtros={{ aba: "todas", conversa }}
        euId={eu.id}
        euNome={eu.nome}
        admin={false}
        aoMudar={() => {}}
      />
    </QueryClientProvider>,
  );
  return within(
    await screen.findByRole("region", { name: `Conversa com ${nome}` }),
  );
}

function digitar(tela: Awaited<ReturnType<typeof abrir>>, cpf: string) {
  fireEvent.change(tela.getByRole("textbox", { name: "CPF do contato" }), {
    target: { value: cpf },
  });
  fireEvent.click(tela.getByRole("button", { name: "Gravar CPF" }));
}

describe("CPF do contato (spec 026, cenário 11)", () => {
  it("contato sem CPF: grava e passa a mostrar só o final", async () => {
    servidor.use(...criarHandlersDaCaixa({ eu }));
    const tela = await abrir("c-maria", "Maria Souza");
    expect(tela.getByText("sem cadastro")).toBeTruthy();
    fireEvent.click(tela.getByRole("button", { name: "Cadastrar CPF" }));
    digitar(tela, "529.982.247-25");
    expect(await tela.findByText("•••.•••.•••-25")).toBeTruthy();
    expect(tela.queryByRole("textbox", { name: "CPF do contato" })).toBeNull();
    expect(document.body.textContent).not.toContain("529.982");
  });

  it("dígito verificador errado é barrado na tela, sem chamar o servidor", async () => {
    let chamou = false;
    servidor.use(
      http.put("*/v1/contatos/:id/cpf", () => {
        chamou = true;
        return HttpResponse.json({ cpfFinal: "00" });
      }),
      ...criarHandlersDaCaixa({ eu }),
    );
    const tela = await abrir("c-joao", "João Pereira");
    expect(tela.getByText("•••.•••.•••-25")).toBeTruthy();
    fireEvent.click(tela.getByRole("button", { name: "Trocar CPF" }));
    digitar(tela, "529.982.247-24");
    expect(
      await tela.findByText("CPF inválido. Confira os 11 dígitos."),
    ).toBeTruthy();
    expect(chamou).toBe(false);
  });

  it("400 do servidor fica perto do campo e o CPF antigo continua", async () => {
    servidor.use(
      http.put("*/v1/contatos/:id/cpf", () =>
        HttpResponse.json(
          { status: 400, title: "cpf: invalido" },
          { status: 400 },
        ),
      ),
      ...criarHandlersDaCaixa({ eu }),
    );
    const tela = await abrir("c-joao", "João Pereira");
    fireEvent.click(tela.getByRole("button", { name: "Trocar CPF" }));
    digitar(tela, "111.444.777-35");
    expect(await tela.findByText(/O servidor recusou este CPF/)).toBeTruthy();
    fireEvent.click(tela.getByRole("button", { name: "Cancelar" }));
    expect(tela.getByText("•••.•••.•••-25")).toBeTruthy();
  });
});
