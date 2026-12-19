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
import type { ReactNode } from "react";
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

import type { ConversaChat } from "../api/chat";
import type { MensagemChat } from "../api/mensagens";
import { Mensagens } from "./conversa";
import { Painel } from "./painel";

const EU = "0193a5c0-0000-7000-8000-000000000001";
const ANA = "0193a5c0-0000-7000-8000-000000000002";
const CONV = "0193a5c0-0000-7000-8000-000000000011";
const M1 = "0193a5c0-0000-7000-8000-000000000020";
const ANEXO_PDF = "0193a5c0-0000-7000-8000-000000000030";
const ANEXO_AUDIO = "0193a5c0-0000-7000-8000-000000000031";

const GRUPO: ConversaChat = {
  id: CONV,
  tipo: "grupo",
  nome: "Equipe cível",
  publico: false,
  prioridade: "normal",
  arquivada: false,
  silenciado: false,
  admin: true,
  naoLidas: 0,
  temCapa: true,
  criadaEm: "2026-11-01T12:00:00.000Z",
  atualizadaEm: "2026-11-01T12:00:00.000Z",
};

let mensagens: MensagemChat[] = [];
let reacoes: { metodo: string; emoji: string }[] = [];
// corpo multipart cru: o formData() do undici não lê o File do jsdom
let envios: string[] = [];
let textos: unknown[] = [];
let capas = 0;

function restaurar() {
  const agora = new Date().toISOString();
  reacoes = [];
  envios = [];
  textos = [];
  capas = 0;
  mensagens = [
    {
      id: M1,
      conversaId: CONV,
      autorId: ANA,
      autorNome: "Ana Lima",
      texto: "Segue a petição",
      tipo: "arquivo",
      mencionados: [],
      reacoes: [{ emoji: "👍", usuarioIds: [EU, ANA] }],
      anexos: [
        {
          id: ANEXO_PDF,
          nomeArquivo: "peticao.pdf",
          mime: "application/pdf",
          tamanho: 2_097_152,
        },
      ],
      criadaEm: agora,
    },
    {
      id: crypto.randomUUID(),
      conversaId: CONV,
      autorId: ANA,
      autorNome: "Ana Lima",
      texto: "",
      tipo: "audio",
      mencionados: [],
      reacoes: [],
      anexos: [
        {
          id: ANEXO_AUDIO,
          nomeArquivo: "voz.m4a",
          mime: "audio/mp4",
          tamanho: 4000,
          duracaoSegundos: 7,
        },
      ],
      criadaEm: agora,
    },
  ];
}

function mensagemNova(texto: string, tipo: MensagemChat["tipo"]): MensagemChat {
  return {
    id: crypto.randomUUID(),
    conversaId: CONV,
    autorId: EU,
    texto,
    tipo,
    mencionados: [],
    reacoes: [],
    anexos: [],
    criadaEm: new Date().toISOString(),
  };
}

const servidor = setupServer(
  http.get("*/v1/usuarios", () =>
    HttpResponse.json({
      itens: [{ id: ANA, nome: "Ana Lima", papel: "atendente" }],
    }),
  ),
  http.get("*/v1/chat/conversas/:id/mensagens", () =>
    HttpResponse.json({ itens: mensagens }),
  ),
  http.get("*/v1/chat/conversas/:id/participantes", () =>
    HttpResponse.json({ itens: [] }),
  ),
  http.post(
    "*/v1/chat/conversas/:id/digitando",
    () => new HttpResponse(null, { status: 204 }),
  ),
  http.put("*/v1/chat/mensagens/:id/reacoes/:emoji", ({ params }) => {
    reacoes.push({ metodo: "PUT", emoji: String(params.emoji) });
    return new HttpResponse(null, { status: 204 });
  }),
  http.delete("*/v1/chat/mensagens/:id/reacoes/:emoji", ({ params }) => {
    reacoes.push({ metodo: "DELETE", emoji: String(params.emoji) });
    return new HttpResponse(null, { status: 204 });
  }),
  http.post("*/v1/chat/conversas/:id/mensagens/anexo", async ({ request }) => {
    envios.push(await request.text());
    return HttpResponse.json(mensagemNova("", "arquivo"), { status: 201 });
  }),
  http.post("*/v1/chat/conversas/:id/mensagens", async ({ request }) => {
    textos.push(await request.json());
    return HttpResponse.json(mensagemNova("ok", "texto"), { status: 201 });
  }),
  http.put("*/v1/chat/conversas/:id/capa", () => {
    capas += 1;
    return HttpResponse.json(GRUPO);
  }),
);

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
beforeEach(restaurar);
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(no: ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={qc}>{no}</QueryClientProvider>);
}

const escolher = (campo: HTMLElement, arquivo: File) =>
  fireEvent.change(campo, { target: { files: [arquivo] } });

describe("bolha: anexos, reações e ações (spec 041, itens 12 a 15)", () => {
  it("mostra o arquivo para baixar e o áudio para tocar", async () => {
    montar(<Mensagens id={CONV} euId={EU} />);
    const link = await screen.findByRole("link", { name: /peticao\.pdf/ });
    expect(link.getAttribute("href")).toBe(`/v1/chat/anexos/${ANEXO_PDF}`);
    expect(link.textContent).toContain("2,0 MB");
    const audio = screen.getByLabelText("Mensagem de voz");
    expect(audio.getAttribute("src")).toBe(`/v1/chat/anexos/${ANEXO_AUDIO}`);
  });

  it("a mesma reação de novo tira; outra põe", async () => {
    montar(<Mensagens id={CONV} euId={EU} />);
    fireEvent.click(
      await screen.findByRole("button", { name: /👍/, pressed: true }),
    );
    await waitFor(() =>
      expect(reacoes).toEqual([{ metodo: "DELETE", emoji: "👍" }]),
    );
    fireEvent.click(screen.getAllByRole("button", { name: "Reagir" })[0]!);
    fireEvent.click(screen.getByRole("button", { name: "Reagir com 👀" }));
    await waitFor(() =>
      expect(reacoes.at(-1)).toEqual({ metodo: "PUT", emoji: "👀" }),
    );
  });

  it("copia o texto e deixa criar tarefa desligado", async () => {
    const writeText = vi.fn(() => Promise.resolve());
    Object.assign(navigator, { clipboard: { writeText } });
    montar(<Mensagens id={CONV} euId={EU} />);
    fireEvent.click(await screen.findByRole("button", { name: "Copiar" }));
    expect(await screen.findByRole("button", { name: "Copiado" })).toBeTruthy();
    expect(writeText).toHaveBeenCalledWith("Segue a petição");
    const tarefa = screen.getAllByRole("button", { name: "Criar tarefa" })[0]!;
    expect(tarefa.hasAttribute("disabled")).toBe(true);
  });

  it("responder leva respostaAId no envio do texto", async () => {
    montar(<Mensagens id={CONV} euId={EU} />);
    fireEvent.click(
      (await screen.findAllByRole("button", { name: "Responder" }))[0]!,
    );
    expect(screen.getByText("Respondendo Ana Lima")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Mensagem"), {
      target: { value: "Vi, obrigado" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Enviar mensagem" }));
    await waitFor(() => expect(textos).toHaveLength(1));
    expect(textos[0]).toMatchObject({ texto: "Vi, obrigado", respostaAId: M1 });
    await waitFor(() =>
      expect(screen.queryByText("Respondendo Ana Lima")).toBeNull(),
    );
  });
});

describe("composer: anexo (spec 041, item 12)", () => {
  it("envia o arquivo em multipart com idCliente", async () => {
    montar(<Mensagens id={CONV} euId={EU} />);
    await screen.findByText("Segue a petição");
    escolher(
      screen.getByLabelText("Arquivo para anexar"),
      new File(["%PDF"], "laudo.pdf"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Enviar mensagem" }));
    await waitFor(() => expect(envios).toHaveLength(1));
    const enviado = envios[0]!;
    // o nome do arquivo não sobrevive à ponte jsdom → undici; o navegador manda
    expect(enviado).toContain('name="arquivo"');
    expect(enviado).toMatch(/name="idCliente"\r\n\r\n[0-9a-f-]{36}/);
    expect(enviado).not.toContain("duracaoSegundos");
  });

  it("recusa arquivo acima de 25 MB sem chamar o servidor", async () => {
    montar(<Mensagens id={CONV} euId={EU} />);
    await screen.findByText("Segue a petição");
    const grande = new File(["x"], "video.mp4");
    Object.defineProperty(grande, "size", { value: 26 * 1024 * 1024 });
    escolher(screen.getByLabelText("Arquivo para anexar"), grande);
    expect((await screen.findByRole("alert")).textContent).toContain("25 MB");
    expect(envios).toHaveLength(0);
  });

  it("mostra o erro do servidor quando o anexo falha", async () => {
    servidor.use(
      http.post("*/v1/chat/conversas/:id/mensagens/anexo", () =>
        HttpResponse.json({ title: "Arquivo grande demais" }, { status: 413 }),
      ),
    );
    montar(<Mensagens id={CONV} euId={EU} />);
    await screen.findByText("Segue a petição");
    escolher(
      screen.getByLabelText("Arquivo para anexar"),
      new File(["a"], "a.txt"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Enviar mensagem" }));
    expect((await screen.findByRole("alert")).textContent).toBeTruthy();
  });
});

describe("painel: arquivos enviados e capa (spec 041, itens 9 e 17)", () => {
  it("lista só os arquivos, sem o áudio", async () => {
    montar(<Painel conversa={GRUPO} euId={EU} aoFechar={() => undefined} />);
    const lista = await screen.findByRole("list", {
      name: "Arquivos enviados",
    });
    expect(within(lista).getAllByRole("link")).toHaveLength(1);
    expect(within(lista).getByText("peticao.pdf")).toBeTruthy();
  });

  it("troca a capa e recusa o que não é imagem", async () => {
    montar(<Painel conversa={GRUPO} euId={EU} aoFechar={() => undefined} />);
    expect(
      screen.getByAltText("Capa de Equipe cível").getAttribute("src"),
    ).toContain(`/v1/chat/conversas/${CONV}/capa`);
    const campo = screen.getByLabelText("Imagem da capa");
    escolher(campo, new File(["x"], "nota.txt", { type: "text/plain" }));
    expect((await screen.findByRole("alert")).textContent).toContain("imagem");
    escolher(campo, new File(["x"], "capa.png", { type: "image/png" }));
    await waitFor(() => expect(capas).toBe(1));
  });
});
