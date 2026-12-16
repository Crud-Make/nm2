import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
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
import {
  chaveDigitando,
  quemDigita,
  useAvisarDigitando,
} from "../api/presenca";
import { Subtitulo } from "./subtitulo";

const EU = "0193a5c0-0000-7000-8000-000000000001";
const ANA = "0193a5c0-0000-7000-8000-000000000002";
const BRUNO = "0193a5c0-0000-7000-8000-000000000003";
const ID = "0193a5c0-0000-7000-8000-000000000010";

let online: string[] = [];
let avisos = 0;
const servidor = setupServer(
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({
      itens: [
        { id: ANA, nome: "Ana Lima", papel: "atendente" },
        { id: BRUNO, nome: "Bruno Souza", papel: "gestor" },
      ],
    }),
  ),
  http.get("*/v1/chat/online", () => HttpResponse.json({ usuarioIds: online })),
  http.post("*/v1/chat/conversas/:id/digitando", () => {
    avisos += 1;
    return new HttpResponse(null, { status: 204 });
  }),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  online = [];
  avisos = 0;
  vi.useRealTimers();
});
afterAll(() => servidor.close());

function direta(tipo: ConversaChat["tipo"] = "direta"): ConversaChat {
  return {
    id: ID,
    tipo,
    nome: "Ana Lima",
    outroUsuarioId: tipo === "direta" ? ANA : undefined,
    publico: false,
    prioridade: "normal",
    arquivada: false,
    silenciado: false,
    admin: true,
    naoLidas: 0,
    criadaEm: "2026-11-01T12:00:00.000Z",
    atualizadaEm: "2026-11-01T12:00:00.000Z",
  };
}

function montar(c: ConversaChat) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <Subtitulo conversa={c} euId={EU} />
    </QueryClientProvider>,
  );
  return qc;
}

describe("Subtitulo", () => {
  it("mostra Online na direta quando o outro está com o SSE aberto", async () => {
    online = [ANA];
    montar(direta());
    expect(await screen.findByText("Online")).toBeTruthy();
  });

  it("mostra Offline na direta quando o outro não está", async () => {
    montar(direta());
    expect(await screen.findByText("Offline")).toBeTruthy();
  });

  it("grupo sem ninguém digitando não mostra presença", async () => {
    online = [ANA];
    montar(direta("grupo"));
    await act(() => new Promise((fim) => setTimeout(fim, 30)));
    expect(screen.queryByText("Online")).toBeNull();
  });

  it("o aviso do SSE mostra quem digita no lugar do online", async () => {
    online = [ANA];
    const qc = montar(direta("grupo"));
    act(() => {
      qc.setQueryData(chaveDigitando(ID), {
        [ANA]: Date.now(),
        [EU]: Date.now(),
      });
    });
    expect(await screen.findByText("Ana Lima está digitando…")).toBeTruthy();
  });
});

describe("quemDigita", () => {
  it("some depois de 3,5 s e nunca mostra a própria pessoa", () => {
    const mapa = { [ANA]: 1_000, [BRUNO]: 4_000, [EU]: 4_000 };
    expect(quemDigita(mapa, EU, 4_500)).toEqual([BRUNO]);
    expect(quemDigita(mapa, EU, 4_499)).toEqual([ANA, BRUNO]);
    expect(quemDigita(undefined, EU, 0)).toEqual([]);
  });
});

function Campo() {
  const avisar = useAvisarDigitando(ID);
  return <textarea aria-label="Mensagem" onChange={avisar} />;
}

describe("useAvisarDigitando", () => {
  it("manda no máximo um aviso a cada 3 s", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(10_000);
    render(<Campo />);
    const campo = screen.getByLabelText("Mensagem");
    fireEvent.change(campo, { target: { value: "a" } });
    fireEvent.change(campo, { target: { value: "ab" } });
    vi.setSystemTime(13_000);
    fireEvent.change(campo, { target: { value: "abc" } });
    await vi.waitFor(() => expect(avisos).toBe(2));
  });
});
