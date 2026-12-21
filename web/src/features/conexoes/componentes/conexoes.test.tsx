import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDeConexoes } from "../mocks/handlers";
import { TelaDeConexoes } from "./tela-de-conexoes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(admin: boolean, aberto?: "outlook") {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <TelaDeConexoes
        leads={<p>fontes</p>}
        avisar={<p>destinos</p>}
        automacoes={<p>regras</p>}
        admin={admin}
        aberto={aberto}
        aoAbrir={() => undefined}
        movimentacoes={<p>lista de movimentações</p>}
        agenda={<p>tela da agenda</p>}
      />
    </QueryClientProvider>,
  );
}

describe("TelaDeConexoes", () => {
  it("mostra os 4 cartões com o selo de situação", async () => {
    servidor.use(...criarHandlersDeConexoes());
    montar(true);
    expect(
      await screen.findByRole("region", { name: "WhatsApp" }),
    ).toBeTruthy();
    expect(screen.getByText("Vence logo")).toBeTruthy();
    expect(screen.getByText("Caiu")).toBeTruthy();
    // 4 cartões + Gmail, WhatsApp (QR code), Avisar outro sistema e Automações e Canal do Claude (só admin) + Receber leads
    expect(screen.getAllByRole("region")).toHaveLength(11);
    // Gmail com o token revogado pede para conectar de novo
    expect(
      await screen.findByRole("button", { name: "Reconectar" }),
    ).toBeTruthy();
    expect(screen.getByText("escritorio@gmail.com")).toBeTruthy();
    expect(
      screen.getByRole("region", { name: "Avisar outro sistema" }),
    ).toBeTruthy();
  });

  it("quem não é admin não vê os botões", async () => {
    servidor.use(...criarHandlersDeConexoes());
    montar(false);
    await screen.findByRole("region", { name: "WhatsApp" });
    expect(screen.queryByRole("button", { name: "Trocar token" })).toBeNull();
    expect(
      screen.queryByRole("button", { name: "Conectar Outlook" }),
    ).toBeNull();
  });

  it("token recusado mostra o aviso e token bom fecha o campo", async () => {
    servidor.use(...criarHandlersDeConexoes());
    montar(true);
    fireEvent.click(
      (await screen.findAllByRole("button", { name: "Trocar token" }))[0]!,
    );
    const campo = screen.getByLabelText(/Novo token/);
    expect(campo.getAttribute("type")).toBe("password");
    fireEvent.change(campo, { target: { value: "ruim-123" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(
      await screen.findByText("Token inválido ou de outra conta."),
    ).toBeTruthy();
    fireEvent.change(campo, { target: { value: "bom-123" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    await waitFor(() =>
      expect(screen.queryByLabelText(/Novo token/)).toBeNull(),
    );
  });

  it("Conectar Outlook mostra o código e o link da Microsoft", async () => {
    servidor.use(...criarHandlersDeConexoes());
    montar(true);
    fireEvent.click(
      await screen.findByRole("button", { name: "Conectar Outlook" }),
    );
    expect(await screen.findByText("ABCD-1234")).toBeTruthy();
    const link = screen.getByRole("link", {
      name: "Abrir página da Microsoft",
    });
    expect(link.getAttribute("target")).toBe("_blank");
  });

  it("abrir o cartão do Outlook mostra as movimentações", async () => {
    servidor.use(...criarHandlersDeConexoes());
    montar(true, "outlook");
    expect(await screen.findByText("lista de movimentações")).toBeTruthy();
  });

  it("Conectar número: repetido avisa; aceito mostra o webhook uma vez", async () => {
    servidor.use(...criarHandlersDeConexoes());
    montar(true);
    fireEvent.click(
      await screen.findByRole("button", { name: "Conectar número" }),
    );
    fireEvent.change(screen.getByLabelText("ID da conta WhatsApp Business"), {
      target: { value: "102290129340398" },
    });
    fireEvent.change(screen.getByLabelText("ID do número"), {
      target: { value: "999999" },
    });
    const token = screen.getByLabelText("Token de sistema");
    expect(token.getAttribute("type")).toBe("password");
    fireEvent.change(token, { target: { value: "EAAGtokendesistema" } });
    fireEvent.click(
      within(screen.getByRole("region", { name: "WhatsApp" })).getByRole("button", { name: "Conectar" }),
    );
    expect(await screen.findByText("Este número já está conectado.")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("ID do número"), {
      target: { value: "106540352242922" },
    });
    fireEvent.click(
      within(screen.getByRole("region", { name: "WhatsApp" })).getByRole("button", { name: "Conectar" }),
    );
    expect(await screen.findByText("VERIFYSECRETO")).toBeTruthy();
    expect(
      screen.getByText(/\/webhooks\/whatsapp\/CAMINHOSECRETO$/),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Já configurei" }));
    await waitFor(() => expect(screen.queryByText("VERIFYSECRETO")).toBeNull());
  });

  it("quem não é admin não vê Conectar número", async () => {
    servidor.use(...criarHandlersDeConexoes());
    montar(false);
    await screen.findByRole("region", { name: "WhatsApp" });
    expect(
      screen.queryByRole("button", { name: "Conectar número" }),
    ).toBeNull();
  });
});

describe("WhatsApp (QR code)", () => {
  it("WhatsApp (QR code): conectar mostra o QR e vira conectado", async () => {
    servidor.use(
      ...criarHandlersDeConexoes({
        evolution: [
          { estado: "nao_conectado" },
          { estado: "pareando", qrcode: "data:image/png;base64,iVBORw0KGgo=" },
          { estado: "conectado", numero: "+55 11 98888-0000" },
        ],
      }),
    );
    montar(true);
    const linha = await screen.findByRole("region", { name: "WhatsApp (QR code)" });
    expect(screen.getByText("Conexão não oficial: a Meta pode bloquear o número.")).toBeTruthy();
    fireEvent.click(await within(linha).findByRole("button", { name: "Conectar" }));
    expect(await screen.findByAltText("QR code do WhatsApp")).toBeTruthy();
    expect(
      await screen.findByText("Conectado (+55 11 98888-0000).", {}, { timeout: 8000 }),
    ).toBeTruthy();
    expect(within(screen.getByRole("region", { name: "WhatsApp (QR code)" })).getByRole("button", { name: "Desconectar" })).toBeTruthy();
  }, 10000);
});
