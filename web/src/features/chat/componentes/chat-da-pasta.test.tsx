import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
} from "vitest";

import type { ConversaChat } from "../api/chat";
import type { MensagemChat } from "../api/mensagens";
import { ChatDaPasta } from "./chat-da-pasta";

const EU = "0193a5c0-0000-7000-8000-000000000001";
const ANA = "0193a5c0-0000-7000-8000-000000000002";
const CLIENTE = "0193a5c0-0000-7000-8000-000000000030";
const ID = "0193a5c0-0000-7000-8000-000000000031";

const CONVERSA: ConversaChat = {
  id: ID,
  tipo: "grupo",
  nome: "Maria Souza",
  publico: false,
  prioridade: "normal",
  arquivada: false,
  silenciado: false,
  admin: false,
  naoLidas: 1,
  criadaEm: "2026-11-01T12:00:00.000Z",
  atualizadaEm: "2026-11-01T12:00:00.000Z",
};

let abertas = 0;
let falhar = false;
let lidas: string[] = [];
let mensagens: MensagemChat[] = [];

const servidor = setupServer(
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({
      itens: [
        { id: EU, nome: "Eu Mesmo", papel: "atendente" },
        { id: ANA, nome: "Ana Lima", papel: "atendente" },
      ],
    }),
  ),
  http.post("*/v1/clientes/:id/chat", ({ params }) => {
    abertas += 1;
    if (falhar || params.id !== CLIENTE)
      return HttpResponse.json({}, { status: 500 });
    return HttpResponse.json(CONVERSA, { status: abertas === 1 ? 201 : 200 });
  }),
  http.get("*/v1/chat/conversas/:id/mensagens", () =>
    HttpResponse.json({ itens: mensagens }),
  ),
  http.post("*/v1/chat/conversas/:id/lida", ({ params }) => {
    lidas.push(String(params.id));
    return new HttpResponse(null, { status: 204 });
  }),
);

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
beforeEach(() => {
  abertas = 0;
  falhar = false;
  lidas = [];
  mensagens = [];
});
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <ChatDaPasta clienteId={CLIENTE} euId={EU} />
    </QueryClientProvider>,
  );
}

describe("ChatDaPasta", () => {
  it("abre a conversa da pasta, marca como lida e mostra o vazio", async () => {
    montar();
    expect(await screen.findByText("Nenhuma mensagem ainda")).toBeTruthy();
    expect(
      screen.getByText(/criada em 1 de novembro de 2026 · 2 pessoas/),
    ).toBeTruthy();
    await waitFor(() => expect(lidas).toEqual([ID]));
    expect(abertas).toBe(1);
    expect(screen.getByRole("combobox", { name: "Mensagem" })).toBeTruthy();
  });

  it("mostra as mensagens da pasta", async () => {
    mensagens = [
      {
        id: "0193a5c0-0000-7000-8000-000000000040",
        conversaId: ID,
        autorId: ANA,
        autorNome: "Ana Lima",
        texto: "Contrato assinado chegou",
        tipo: "texto",
        mencionados: [],
        criadaEm: new Date().toISOString(),
      },
    ];
    montar();
    expect(await screen.findByText("Contrato assinado chegou")).toBeTruthy();
  });

  it("mostra o erro e tenta de novo", async () => {
    falhar = true;
    montar();
    const botao = await screen.findByRole("button", { name: "Tentar de novo" });
    falhar = false;
    fireEvent.click(botao);
    expect(await screen.findByText("Nenhuma mensagem ainda")).toBeTruthy();
  });
});
