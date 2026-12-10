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
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import { criarConversas } from "../../mocks/dados";
import { criarHandlersDaAgenda } from "@/features/agenda/mocks";
import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { PainelDaConversa } from "../conversa/painel-da-conversa";

// c-beatriz: WhatsApp, assumida pela Ana, janela aberta no mock
const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.unstubAllGlobals();
});
afterAll(() => servidor.close());

function montar(
  conversa = "c-beatriz",
  ...extras: Parameters<typeof servidor.use>
) {
  servidor.use(...criarHandlersDaCaixa({ eu }));
  servidor.use(...criarHandlersDaAgenda());
  servidor.use(...extras);
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDaConversa
        conversaId={conversa}
        euId={eu.id}
        euNome={eu.nome}
        admin={false}
        aoVoltar={() => {}}
      />
    </QueryClientProvider>,
  );
}

async function abrir(
  conversa = "c-beatriz",
  ...extras: Parameters<typeof servidor.use>
) {
  montar(conversa, ...extras);
  return screen.findByRole("textbox", { name: "Mensagem" });
}

// guarda a chave de cada envio de texto e deixa o mock responder (ou derruba a rede na primeira)
function espiarTexto(chaves: string[], derrubarPrimeira = false) {
  return http.post("*/v1/conversas/:id/mensagens", async ({ request }) => {
    const corpo: unknown = await request.clone().json();
    if (
      typeof corpo === "object" &&
      corpo !== null &&
      "chaveIdempotencia" in corpo
    ) {
      chaves.push(String(corpo.chaveIdempotencia));
    }
    if (derrubarPrimeira && chaves.length === 1) return HttpResponse.error();
    return undefined;
  });
}

function digitar(campo: HTMLElement, texto: string) {
  fireEvent.change(campo, { target: { value: texto } });
}

describe("caixa de mensagem", () => {
  it("Enter envia com uma chave por envio; a mensagem aparece no fim", async () => {
    const chaves: string[] = [];
    const campo = await abrir("c-beatriz", espiarTexto(chaves));
    digitar(campo, "Bom dia, Beatriz 😊");
    fireEvent.keyDown(campo, { key: "Enter" });
    const lista = within(
      await screen.findByRole("list", { name: "Mensagens" }),
    );
    expect(await lista.findByText("Bom dia, Beatriz 😊")).toBeTruthy();
    expect(chaves).toHaveLength(1);
    expect(chaves[0]).toMatch(UUID);
    expect((campo as HTMLTextAreaElement).value).toBe("");
  });

  it("Shift+Enter quebra a linha e não envia", async () => {
    const chaves: string[] = [];
    const campo = await abrir("c-beatriz", espiarTexto(chaves));
    digitar(campo, "linha um");
    fireEvent.keyDown(campo, { key: "Enter", shiftKey: true });
    expect(chaves).toHaveLength(0);
    expect(screen.getByRole("button", { name: "Enviar" })).toBeTruthy();
  });

  it("falhou: não reenvia sozinha; tentar de novo usa a mesma chave", async () => {
    const chaves: string[] = [];
    const campo = await abrir("c-beatriz", espiarTexto(chaves, true));
    digitar(campo, "Segue o contrato");
    fireEvent.keyDown(campo, { key: "Enter" });
    fireEvent.click(
      await screen.findByRole("button", { name: "Tentar de novo" }),
    );
    await waitFor(() => expect(chaves).toHaveLength(2));
    expect(chaves[1]).toBe(chaves[0]);
    await waitFor(() =>
      expect(
        screen.queryByRole("button", { name: "Tentar de novo" }),
      ).toBeNull(),
    );
    expect(screen.getAllByText("Segue o contrato")).toHaveLength(1);
  });

  it("o emoji entra onde estava o cursor", async () => {
    const campo = await abrir();
    digitar(campo, "ola mundo");
    (campo as HTMLTextAreaElement).setSelectionRange(3, 3);
    fireEvent.select(campo);
    fireEvent.click(screen.getByRole("button", { name: "Emoji" }));
    fireEvent.click(screen.getByRole("button", { name: "😀" }));
    expect((campo as HTMLTextAreaElement).value).toBe("ola😀 mundo");
  });

  it("Instagram passou de 1000 bytes: o enviar desativa e mostra quanto passou", async () => {
    montar("c-rafael");
    const [assumir] = await screen.findAllByRole("button", { name: "Assumir" });
    fireEvent.click(assumir ?? document.body);
    digitar(
      await screen.findByRole("textbox", { name: "Mensagem" }),
      "é".repeat(501),
    );
    expect(
      screen.getByRole("button", { name: "Enviar" }).hasAttribute("disabled"),
    ).toBe(true);
    expect(
      screen.getByRole("status", { name: "2 acima do limite" }),
    ).toBeTruthy();
  });

  it("janela de 24 h fechada troca a caixa pelo aviso", async () => {
    const fechada = {
      ...criarConversas().find((c) => c.id === "c-beatriz"),
      janelaAbertaAte: "2026-01-01T00:00:00Z",
    };
    montar(
      "c-beatriz",
      http.get("*/v1/conversas/c-beatriz", () => HttpResponse.json(fechada)),
    );
    expect(await screen.findByText(/Janela de 24 h fechada/)).toBeTruthy();
    expect(screen.queryByRole("textbox", { name: "Mensagem" })).toBeNull();
  });
});
