import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from "vitest";

import type { ConversaChat } from "../api/chat";
import { TelaDoChat } from "./tela-do-chat";

const EU = "0193a5c0-0000-7000-8000-000000000001";
const ANA = "0193a5c0-0000-7000-8000-000000000002";
const BRUNO = "0193a5c0-0000-7000-8000-000000000003";
const ID_DIRETA = "0193a5c0-0000-7000-8000-000000000010";
const ID_GRUPO = "0193a5c0-0000-7000-8000-000000000011";
const ID_CANAL = "0193a5c0-0000-7000-8000-000000000012";

const EQUIPE = [
  { id: EU, nome: "Eu Mesmo", papel: "atendente" },
  { id: ANA, nome: "Ana Lima", papel: "atendente" },
  { id: BRUNO, nome: "Bruno Souza", papel: "gestor" },
];

function conversa(
  parcial: Pick<ConversaChat, "id" | "tipo" | "nome"> & Partial<ConversaChat>,
): ConversaChat {
  return {
    publico: false,
    prioridade: "normal",
    arquivada: false,
    silenciado: false,
    admin: true,
    naoLidas: 0,
    criadaEm: "2026-11-01T12:00:00.000Z",
    atualizadaEm: "2026-11-01T12:00:00.000Z",
    ...parcial,
  };
}

let conversas: ConversaChat[] = [];
let ultimoCorpo: unknown;

function restaurar() {
  const agora = new Date().toISOString();
  conversas = [
    conversa({
      id: ID_DIRETA,
      tipo: "direta",
      nome: "Ana Lima",
      outroUsuarioId: ANA,
      naoLidas: 2,
      ultimaMensagem: { id: "m1", texto: "Bom dia", tipo: "texto", autorId: ANA, criadaEm: agora },
    }),
    conversa({ id: ID_GRUPO, tipo: "grupo", nome: "Equipe cível", prioridade: "urgente" }),
    conversa({ id: ID_CANAL, tipo: "canal", nome: "Avisos", publico: true }),
  ];
  ultimoCorpo = undefined;
}

function textoDe(valor: unknown): string {
  return typeof valor === "string" ? valor : "";
}

function lerLista({ request }: { request: Request }) {
  const url = new URL(request.url);
  const filtro = url.searchParams.get("filtro") ?? "todas";
  const busca = (url.searchParams.get("busca") ?? "").toLowerCase();
  let itens = conversas;
  if (filtro === "nao_lidas") itens = itens.filter((c) => c.naoLidas > 0);
  if (filtro === "grupos") itens = itens.filter((c) => c.tipo === "grupo");
  if (filtro === "diretas") itens = itens.filter((c) => c.tipo === "direta");
  if (filtro === "canais") itens = itens.filter((c) => c.tipo === "canal");
  if (busca !== "") itens = itens.filter((c) => c.nome.toLowerCase().includes(busca));
  return HttpResponse.json({ itens });
}

const servidor = setupServer(
  http.get("*/v1/usuarios", () => HttpResponse.json({ itens: EQUIPE })),
  http.get("*/v1/chat/nao-lidas", () =>
    HttpResponse.json({ total: conversas.reduce((soma, c) => soma + c.naoLidas, 0) }),
  ),
  http.get("*/v1/chat/conversas", lerLista),
  http.post("*/v1/chat/diretas", async ({ request }) => {
    const body = (await request.json()) as { usuarioId?: unknown };
    const usuarioId = textoDe(body.usuarioId);
    const existente = conversas.find((c) => c.outroUsuarioId === usuarioId);
    if (existente) return HttpResponse.json(existente);
    const pessoa = EQUIPE.find((p) => p.id === usuarioId);
    const nova = conversa({
      id: crypto.randomUUID(),
      tipo: "direta",
      nome: pessoa?.nome ?? "Colaborador",
      outroUsuarioId: usuarioId,
    });
    conversas = [nova, ...conversas];
    return HttpResponse.json(nova, { status: 201 });
  }),
  http.post("*/v1/chat/conversas", async ({ request }) => {
    const body = (await request.json()) as { nome?: unknown; tipo?: unknown; publico?: unknown };
    ultimoCorpo = body;
    const nome = textoDe(body.nome);
    const nova = conversa({
      id: crypto.randomUUID(),
      tipo: body.tipo === "canal" ? "canal" : "grupo",
      nome,
      publico: body.publico === true,
    });
    conversas = [nova, ...conversas];
    return HttpResponse.json(nova, { status: 201 });
  }),
);

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
beforeEach(restaurar);
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoChat euId={EU} />
    </QueryClientProvider>,
  );
}

describe("chat da equipe", () => {
  it("lista com não lidas, filtra e busca", async () => {
    montar();
    expect(await screen.findByText("2 não lidas")).toBeTruthy();
    expect(screen.getByText("Bom dia")).toBeTruthy();
    expect(screen.getByText("Equipe cível")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Grupos" }));
    await waitFor(() => {
      expect(screen.queryByText("Ana Lima")).toBeNull();
      expect(screen.getByText("Equipe cível")).toBeTruthy();
    });
    fireEvent.click(screen.getByRole("button", { name: "Todas" }));
    fireEvent.change(screen.getByLabelText("Buscar conversas"), { target: { value: "aviso" } });
    expect(await screen.findByText("Avisos")).toBeTruthy();
    await waitFor(() => expect(screen.queryByText("Equipe cível")).toBeNull());
  });

  it("mostra o vazio e o erro", async () => {
    conversas = [];
    montar();
    expect(await screen.findByText("Comece uma nova conversa com sua equipe")).toBeTruthy();
    cleanup();
    servidor.use(http.get("*/v1/chat/conversas", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível carregar as conversas",
    );
  });

  it("abre direta com quem ainda não tem conversa", async () => {
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Nova conversa" }));
    fireEvent.click(await screen.findByRole("button", { name: /Bruno Souza/ }));
    expect(await screen.findByText("Bruno Souza")).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("cria grupo só com nome e participante, e canal público", async () => {
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Nova conversa" }));
    fireEvent.click(screen.getByRole("button", { name: "Grupo" }));
    fireEvent.click(screen.getByRole("button", { name: "Criar grupo" }));
    expect(screen.getByRole("alert").textContent).toContain("Dê um nome ao grupo");
    fireEvent.change(screen.getByLabelText("Nome do grupo *"), { target: { value: "Plantão" } });
    fireEvent.click(screen.getByRole("button", { name: "Criar grupo" }));
    expect(screen.getByRole("alert").textContent).toContain("Selecione ao menos um participante");
    fireEvent.click(await screen.findByRole("checkbox", { name: "Ana Lima" }));
    fireEvent.click(screen.getByRole("button", { name: "Criar grupo" }));
    expect(await screen.findByText("Plantão")).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Nova conversa" }));
    fireEvent.click(screen.getByRole("button", { name: "Canal" }));
    fireEvent.change(screen.getByLabelText("Nome do canal *"), {
      target: { value: "Avisos internos" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar canal" }));
    expect(await screen.findByText("Avisos internos")).toBeTruthy();
    expect(ultimoCorpo).toMatchObject({
      tipo: "canal",
      nome: "Avisos internos",
      publico: true,
      participantes: [ANA, BRUNO],
    });
  });
});
