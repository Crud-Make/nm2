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
  vi,
} from "vitest";

import type { ConversaChat } from "../../api/chat";
import type { MensagemChat } from "../../api/mensagens";
import { ConversaDoAgente } from "./conversa-do-agente";

const ID = "0193a5c0-0000-7000-8000-000000000030";
const EU = "0193a5c0-0000-7000-8000-000000000001";

const CONVERSA: ConversaChat = {
  id: ID,
  tipo: "agente",
  nome: "Agente da equipe",
  publico: false,
  prioridade: "normal",
  arquivada: false,
  silenciado: false,
  admin: true,
  naoLidas: 0,
  criadaEm: "2026-11-17T12:00:00.000Z",
  atualizadaEm: "2026-11-17T12:00:00.000Z",
};

const msg = (
  p: Partial<MensagemChat> & Pick<MensagemChat, "id" | "texto">,
): MensagemChat => ({
  conversaId: ID,
  tipo: "texto",
  mencionados: [],
  criadaEm: new Date().toISOString(),
  ...p,
});

let mensagens: MensagemChat[] = [];
const servidor = setupServer(
  http.post(
    "*/v1/chat/conversas/:id/lida",
    () => new HttpResponse(null, { status: 204 }),
  ),
  http.get("*/v1/chat/conversas/:id/mensagens", () =>
    HttpResponse.json({ itens: mensagens }),
  ),
);

const falar = vi.fn();
const parar = vi.fn();
class Tocador {
  src: string;
  onplaying: (() => void) | null = null;
  onended: (() => void) | null = null;
  onerror: (() => void) | null = null;
  constructor(src: string) {
    this.src = src;
  }
  play() {
    falar(this.src);
    return Promise.resolve();
  }
  pause() {
    parar();
  }
}

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
beforeEach(() => {
  mensagens = [msg({ id: "h1", doAgente: true, texto: "Resposta antiga." })];
  localStorage.clear();
  falar.mockReset();
  parar.mockReset();
  vi.stubGlobal("Audio", Tocador);
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
afterAll(() => servidor.close());

function montar() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <ConversaDoAgente conversa={CONVERSA} aoVoltar={() => undefined} />
    </QueryClientProvider>,
  );
  return qc;
}

async function chegaResposta(qc: QueryClient, texto: string, id = "r1") {
  mensagens = [...mensagens, msg({ id, doAgente: true, texto })];
  await qc.invalidateQueries();
  await screen.findByText(texto);
}

describe("voz na conversa do agente", () => {
  it("tem microfone e anexo de documento", async () => {
    montar();
    expect(
      await screen.findByRole("button", { name: "Gravar áudio" }),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Anexar" })).toBeTruthy();
  });

  it("o áudio da pessoa mostra o texto entendido", async () => {
    mensagens = [
      msg({
        id: "a1",
        autorId: EU,
        tipo: "audio",
        texto: "Tenho prazo hoje?",
        anexos: [
          { id: "f1", nomeArquivo: "audio", mime: "audio/mp4", tamanho: 10 },
        ],
      }),
    ];
    montar();
    expect(await screen.findByText("Tenho prazo hoje?")).toBeTruthy();
    expect(screen.getByLabelText("Mensagem de voz")).toBeTruthy();
  });

  it("desligado não fala", async () => {
    const qc = montar();
    await screen.findByText("Resposta antiga.");
    await chegaResposta(qc, "Nova resposta.");
    expect(falar).not.toHaveBeenCalled();
  });

  it("ligado toca só a resposta nova e para ao desligar", async () => {
    const qc = montar();
    await screen.findByText("Resposta antiga.");
    fireEvent.click(screen.getByRole("button", { name: "Menu do Caco" }));
    fireEvent.click(
      screen.getByRole("menuitemcheckbox", { name: "Responder em voz" }),
    );
    expect(localStorage.getItem("chat.agente.ouvirRespostas")).toBe("1");
    await chegaResposta(qc, "Nova resposta.");
    await waitFor(() => expect(falar).toHaveBeenCalledTimes(1));
    expect(falar).toHaveBeenCalledWith("/v1/chat/mensagens/r1/voz");
    fireEvent.click(screen.getByRole("button", { name: "Menu do Caco" }));
    fireEvent.click(
      screen.getByRole("menuitemcheckbox", { name: "Responder em voz" }),
    );
    expect(parar).toHaveBeenCalled();
  });

  it("a pessoa manda áudio e a resposta toca mesmo desligado", async () => {
    const qc = montar();
    await screen.findByText("Resposta antiga.");
    mensagens = [
      ...mensagens,
      msg({ id: "a1", autorId: EU, tipo: "audio", texto: "Oi" }),
    ];
    await qc.invalidateQueries();
    await screen.findByText("Oi");
    await chegaResposta(qc, "Resposta falada.", "r2");
    await waitFor(() =>
      expect(falar).toHaveBeenCalledWith("/v1/chat/mensagens/r2/voz"),
    );
  });

  it("o botão Ouvir toca a resposta e vira Parar", async () => {
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Ouvir" }));
    expect(falar).toHaveBeenCalledWith("/v1/chat/mensagens/h1/voz");
    fireEvent.click(screen.getByRole("button", { name: "Parar" }));
    expect(parar).toHaveBeenCalled();
  });

  it("avisa se o microfone falha", async () => {
    vi.stubGlobal("navigator", { ...navigator, mediaDevices: undefined });
    montar();
    fireEvent.click(
      await screen.findByRole("button", { name: "Gravar áudio" }),
    );

    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(screen.getByLabelText("Mensagem")).toBeTruthy();
  });
});
