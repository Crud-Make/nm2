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
import { ConversaPorVoz } from "./conversa-por-voz";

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

// canal de eventos do Realtime: guarda o que o navegador mandou e entrega o que o servidor mandaria
class Canal {
  readyState = "open";
  enviados: { type: string; item?: { call_id: string } }[] = [];
  onmessage: ((m: { data: string }) => void) | null = null;
  send(dado: string) {
    if (this.readyState !== "open") throw new Error("canal fechado");
    this.enviados.push(JSON.parse(dado));
  }
  chega(...eventos: object[]) {
    for (const ev of eventos) this.onmessage?.({ data: JSON.stringify(ev) });
  }
  tipos() {
    return this.enviados.map((e) => e.type);
  }
}

const CRIADA = { type: "response.created" };
const FIM = { type: "response.done", response: {} };
const FALOU = { type: "input_audio_buffer.speech_started" };
const RECUSADA = {
  type: "error",
  error: { code: "conversation_already_has_active_response" },
};
const chama = (nome: string) => ({
  type: "response.function_call_arguments.done",
  name: nome,
  call_id: nome,
  arguments: "{}",
});
const fala = (item: string) => ({
  type: "response.output_audio_transcript.delta",
  item_id: item,
  delta: "Uma resposta comprida que ainda está tocando.",
});
const RESULTADO = "conversation.item.create";
const PEDIDO = "response.create";

function fingirNavegador(c: Canal) {
  // o jsdom não tem nenhum dos dois
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
  Element.prototype.scrollIntoView = () => undefined;
  vi.stubGlobal(
    "RTCPeerConnection",
    class {
      createDataChannel = () => c;
      createOffer = () => Promise.resolve({ sdp: "oferta" });
      setLocalDescription = () => Promise.resolve();
      setRemoteDescription = () => Promise.resolve();
      close = () => (c.readyState = "closed");
    },
  );
  vi.stubGlobal(
    "AudioContext",
    class {
      close = () => Promise.resolve();
    },
  );
  vi.stubGlobal("navigator", {
    ...navigator,
    onLine: true,
    mediaDevices: {
      getUserMedia: () =>
        Promise.resolve({ getAudioTracks: () => [], getTracks: () => [] }),
    },
  });
}

// cada ferramenta só responde quando o teste chama volta[nome]()
function fingirServidor(volta: Record<string, () => void>) {
  servidor.use(
    http.post("*/v1/caco/voz/sessao", () =>
      HttpResponse.json(
        {
          clientSecret: "x",
          expiraEm: "2026-12-28T12:00:00Z",
          modelo: "m",
          conversaId: ID,
        },
        { status: 201 },
      ),
    ),
    http.post(
      "https://api.openai.com/v1/realtime/calls",
      () => new HttpResponse("resposta"),
    ),
    http.post("*/v1/caco/voz/ferramenta", async ({ request }) => {
      const { nome } = (await request.json()) as { nome: string };
      await new Promise<void>((ok) => (volta[nome] = ok));
      return HttpResponse.json({ resultado: nome });
    }),
    http.post(
      "*/v1/caco/voz/falas",
      () => new HttpResponse(null, { status: 204 }),
    ),
    http.post(
      "*/v1/erros-front",
      () => new HttpResponse(null, { status: 204 }),
    ),
  );
}

describe("conversa por voz ao vivo", () => {
  let canal: Canal;
  let volta: Record<string, () => void>;

  beforeEach(async () => {
    canal = new Canal();
    volta = {};
    fingirNavegador(canal);
    fingirServidor(volta);
    render(
      <QueryClientProvider client={new QueryClient()}>
        <ConversaPorVoz id={ID} aoFechar={() => undefined} />
      </QueryClientProvider>,
    );
    await waitFor(() => expect(canal.onmessage).toBeTruthy());
  });
  afterEach(() => servidor.resetHandlers());

  async function termina(nome: string) {
    await waitFor(() => expect(volta[nome]).toBeTruthy());
    volta[nome]?.();
    await waitFor(() =>
      expect(canal.enviados.some((e) => e.item?.call_id === nome)).toBe(true),
    );
  }

  it("ferramenta que volta antes do response.done só pede a resposta depois dele", async () => {
    canal.chega(CRIADA, chama("a"));
    await termina("a");
    expect(canal.tipos()).toEqual([RESULTADO]);
    canal.chega(FIM);
    expect(canal.tipos()).toEqual([RESULTADO, PEDIDO]);
    canal.chega(CRIADA, FIM);
    expect(canal.tipos()).toEqual([RESULTADO, PEDIDO]);
  });

  it("duas ferramentas na mesma resposta pedem uma resposta só, quando a última volta", async () => {
    canal.chega(CRIADA, chama("a"), chama("b"), FIM);
    await termina("b");
    expect(canal.tipos()).toEqual([RESULTADO]);
    await termina("a");
    expect(canal.tipos()).toEqual([RESULTADO, RESULTADO, PEDIDO]);
  });

  it("a fala nova da pessoa já cobre o resultado: não pede outra resposta", async () => {
    canal.chega(CRIADA, chama("a"), FIM, FALOU);
    await termina("a");
    canal.chega(CRIADA, FIM);
    expect(canal.tipos()).toEqual([RESULTADO]);
  });

  it("pedido recusado por outra resposta ativa sai de novo quando ela acaba", async () => {
    canal.chega(CRIADA, chama("a"), FIM);
    await termina("a");
    canal.chega(CRIADA, RECUSADA);
    expect(canal.tipos()).toEqual([RESULTADO, PEDIDO]);
    canal.chega(FIM);
    expect(canal.tipos()).toEqual([RESULTADO, PEDIDO, PEDIDO]);
  });

  it("interromper cancela só a resposta ativa; com ela já terminada, só limpa o áudio", () => {
    canal.chega(CRIADA, fala("1"), FIM, FALOU);
    expect(canal.tipos()).toEqual(["output_audio_buffer.clear"]);
    canal.enviados = [];
    canal.chega(CRIADA, fala("2"), FALOU);
    expect(canal.tipos()).toEqual([
      "response.cancel",
      "output_audio_buffer.clear",
    ]);
  });

  it("ferramenta que volta depois de encerrar não manda nada no canal fechado", async () => {
    const solto = vi.fn();
    process.on("unhandledRejection", solto);
    canal.chega(CRIADA, chama("a"), FIM);
    await waitFor(() => expect(volta["a"]).toBeTruthy());
    cleanup();
    expect(canal.readyState).toBe("closed");
    volta["a"]?.();
    await new Promise((ok) => setTimeout(ok, 50));
    process.off("unhandledRejection", solto);
    expect(solto).not.toHaveBeenCalled();
    expect(canal.enviados).toEqual([]);
  });
});
