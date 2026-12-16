import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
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

import type { ConversaChat } from "../api/chat";
import { Painel } from "./painel";

const EU = "0193a5c0-0000-7000-8000-000000000001";
const ANA = "0193a5c0-0000-7000-8000-000000000002";
const BIA = "0193a5c0-0000-7000-8000-000000000009";
const ID = "0193a5c0-0000-7000-8000-000000000011";

const GRUPO: ConversaChat = {
  id: ID,
  tipo: "grupo",
  nome: "Equipe cível",
  publico: false,
  prioridade: "normal",
  arquivada: false,
  silenciado: false,
  admin: true,
  naoLidas: 0,
  encerraEm: "2026-12-20T15:00:00.000Z",
  criadaEm: "2026-11-01T12:00:00.000Z",
  atualizadaEm: "2026-11-01T12:00:00.000Z",
};

const chamadas: { metodo: string; caminho: string; corpo: unknown }[] = [];

async function anotar({ request }: { request: Request }) {
  const texto = await request.text();
  chamadas.push({
    metodo: request.method,
    caminho: new URL(request.url).pathname,
    corpo: texto === "" ? undefined : JSON.parse(texto),
  });
  return new HttpResponse(null, { status: 204 });
}

const servidor = setupServer(
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({
      itens: [
        { id: EU, nome: "Eu Mesmo", papel: "atendente" },
        { id: ANA, nome: "Ana Lima", papel: "atendente" },
        { id: BIA, nome: "Bia Souza", papel: "atendente" },
      ],
    }),
  ),
  http.get("*/v1/chat/conversas/:id/participantes", () =>
    HttpResponse.json({
      itens: [
        {
          usuarioId: EU,
          nome: "Eu Mesmo",
          admin: true,
          entrouEm: "2026-11-01T12:00:00.000Z",
        },
        {
          usuarioId: ANA,
          nome: "Ana Lima",
          admin: false,
          entrouEm: "2026-11-01T12:05:00.000Z",
        },
      ],
    }),
  ),
  http.post("*/v1/chat/conversas/:id/participantes", anotar),
  http.put("*/v1/chat/conversas/:id/silenciado", anotar),
  http.post("*/v1/chat/conversas/:id/arquivar", anotar),
  http.delete("*/v1/chat/conversas/:id/participantes/eu", anotar),
);

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
  chamadas.length = 0;
});
afterAll(() => servidor.close());

function montar(conversa: ConversaChat = GRUPO) {
  const aoFechar = vi.fn();
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <Painel conversa={conversa} euId={EU} aoFechar={aoFechar} />
    </QueryClientProvider>,
  );
  return aoFechar;
}

describe("painel da conversa (spec 041, itens 17 a 21)", () => {
  it("mostra o Encerra em e adiciona quem foi marcado", async () => {
    montar();
    expect(screen.getByText("20/12/2026")).toBeTruthy();
    fireEvent.click(await screen.findByLabelText("Bia Souza"));
    // Quem já está na conversa não aparece como candidato (041-E).
    expect(screen.queryByLabelText("Ana Lima")).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: "Adicionar participantes" }),
    );
    await screen.findByText("Participantes adicionados");
    expect(chamadas[0]).toEqual({
      metodo: "POST",
      caminho: `/v1/chat/conversas/${ID}/participantes`,
      corpo: { usuarioIds: [BIA] },
    });
  });

  it("direta não oferece adicionar", () => {
    montar({ ...GRUPO, tipo: "direta" });
    expect(screen.queryByText("Adicionar participantes")).toBeNull();
  });

  it("silencia e troca o texto do botão", async () => {
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Silenciar conversa" }));
    await screen.findByRole("button", { name: "Tirar o silêncio" });
    expect(chamadas[0]?.corpo).toEqual({ silenciado: true });
  });

  it("arquivar e sair fecham a conversa", async () => {
    const aoFechar = montar();
    fireEvent.click(screen.getByRole("button", { name: "Arquivar conversa" }));
    await waitFor(() => expect(aoFechar).toHaveBeenCalledTimes(1));
    fireEvent.click(screen.getByRole("button", { name: "Sair da conversa" }));
    await waitFor(() => expect(aoFechar).toHaveBeenCalledTimes(2));
    expect(chamadas.map((c) => c.metodo)).toEqual(["POST", "DELETE"]);
  });

  it("erro do servidor aparece perto do botão", async () => {
    servidor.use(
      http.post(
        "*/v1/chat/conversas/:id/arquivar",
        () => new HttpResponse(null, { status: 500 }),
      ),
    );
    const aoFechar = montar();
    fireEvent.click(screen.getByRole("button", { name: "Arquivar conversa" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível arquivar",
    );
    expect(aoFechar).not.toHaveBeenCalled();
  });

  it("lista os participantes com o admin marcado", async () => {
    montar();
    expect(screen.getByText("Carregando participantes")).toBeTruthy();
    const lista = await screen.findByRole("list", { name: "Participantes" });
    expect(within(lista).getByText("Eu Mesmo")).toBeTruthy();
    expect(within(lista).getByText("Ana Lima")).toBeTruthy();
    expect(within(lista).getAllByText("admin")).toHaveLength(1);
  });

  it("avisa quando não há participantes", async () => {
    servidor.use(
      http.get("*/v1/chat/conversas/:id/participantes", () =>
        HttpResponse.json({ itens: [] }),
      ),
    );
    montar();
    expect(await screen.findByText("Ninguém na conversa ainda.")).toBeTruthy();
  });

  it("mostra o erro quando a lista não carrega", async () => {
    servidor.use(
      http.get(
        "*/v1/chat/conversas/:id/participantes",
        () => new HttpResponse(null, { status: 500 }),
      ),
    );
    montar();
    expect(
      await screen.findByText("Não foi possível carregar os participantes."),
    ).toBeTruthy();
  });
});
