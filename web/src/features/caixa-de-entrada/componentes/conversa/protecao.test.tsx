import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaAgenda } from "@/features/agenda/mocks";

import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { aprovadosDeExemplo } from "../../mocks/templates";
import { PainelDaConversa } from "./painel-da-conversa";

// c-helena: assumida pela Ana, cliente bloqueado, janela fechada no mock
const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const listaDeTemplates = http.get("*/v1/templates", () =>
  HttpResponse.json({ itens: aprovadosDeExemplo }),
);

function montar(conversa: string, admin = false) {
  servidor.use(
    ...criarHandlersDaCaixa({ eu }),
    ...criarHandlersDaAgenda(),
    listaDeTemplates,
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDaConversa
        conversaId={conversa}
        euId={eu.id}
        euNome={eu.nome}
        admin={admin}
        aoVoltar={() => {}}
      />
    </QueryClientProvider>,
  );
}

describe("cliente bloqueado", () => {
  it("mostra o aviso e só desbloqueia quem é admin, com confirmação", async () => {
    montar("c-helena", true);
    expect(
      await screen.findByText("Este cliente pediu para não receber mensagens"),
    ).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Desbloquear cliente" }),
    );
    fireEvent.click(
      screen.getByRole("button", { name: "Confirmar desbloqueio" }),
    );
    await waitFor(() =>
      expect(
        screen.queryByText("Este cliente pediu para não receber mensagens"),
      ).toBeNull(),
    );
  });

  it("atendente não vê Desbloquear cliente", async () => {
    montar("c-helena");
    await screen.findByText("Este cliente pediu para não receber mensagens");
    expect(
      screen.queryByRole("button", { name: "Desbloquear cliente" }),
    ).toBeNull();
  });
});

describe("janela fechada: enviar template", () => {
  it("vem só dos aprovados, com formulário das variáveis, prévia e envio", async () => {
    montar("c-helena");
    fireEvent.click(
      await screen.findByRole("button", { name: "Enviar template" }),
    );
    const lista = within(
      await screen.findByRole("list", { name: "Templates aprovados" }),
    );
    fireEvent.click(
      lista.getByRole("button", { name: /lembrete_de_audiencia/ }),
    );
    const enviar = screen.getByRole("button", { name: "Enviar mesmo assim" });
    expect(enviar.hasAttribute("disabled")).toBe(true);
    fireEvent.change(screen.getByLabelText("Valor de {{1}}"), {
      target: { value: "Maria" },
    });
    fireEvent.change(screen.getByLabelText("Valor de {{2}}"), {
      target: { value: "12/11" },
    });
    expect(screen.getByLabelText("Prévia").textContent).toBe(
      "Maria, sua audiência é em 12/11. Responda para confirmar.",
    );
    fireEvent.click(enviar);
    const mensagens = within(
      await screen.findByRole("list", { name: "Mensagens" }),
    );
    expect(
      await mensagens.findByText(/Maria, sua audiência é em 12\/11/),
    ).toBeTruthy();
  });

  it("sem aprovado, diz o que fazer", async () => {
    montar("c-helena");
    servidor.use(
      http.get("*/v1/templates", () => HttpResponse.json({ itens: [] })),
    );
    fireEvent.click(
      await screen.findByRole("button", { name: "Enviar template" }),
    );
    expect(await screen.findByText(/Nenhum template aprovado/)).toBeTruthy();
  });
});
