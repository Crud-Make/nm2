import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaAgenda, reuniaoDeExemplo } from "../mocks/handlers";
import { CardDaReuniao } from "./card-da-reuniao";
import { TelaDaAgenda } from "./tela-da-agenda";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(no: ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

describe("CardDaReuniao", () => {
  it("mostra a reunião marcada no fuso de Brasília com o link do Google", async () => {
    servidor.use(...criarHandlersDaAgenda({ reunioes: { "c-maria": [reuniaoDeExemplo] } }));
    montar(<CardDaReuniao conversaId="c-maria" />);
    expect(await screen.findByText("sex, 30/10 às 14h")).toBeTruthy();
    expect(screen.getByText("Reunião marcada:")).toBeTruthy();
    const link = screen.getByRole("link", { name: "Abrir no Google Agenda" });
    expect(link.getAttribute("href")).toBe(reuniaoDeExemplo.link);
  });

  it("desmarcada aparece riscada e sem link", async () => {
    const desmarcada = { ...reuniaoDeExemplo, status: "desmarcada" as const };
    servidor.use(...criarHandlersDaAgenda({ reunioes: { "c-maria": [desmarcada] } }));
    montar(<CardDaReuniao conversaId="c-maria" />);
    const data = await screen.findByText("sex, 30/10 às 14h");
    expect(data.closest("s")).not.toBeNull();
    expect(screen.queryByRole("link")).toBeNull();
  });

  it("sem reunião não mostra nada", async () => {
    servidor.use(...criarHandlersDaAgenda());
    const { container } = montar(<CardDaReuniao conversaId="c-joao" />);
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
    expect(container.innerHTML).toBe("");
  });
});

describe("TelaDaAgenda", () => {
  it("sem agenda mostra o botão que leva à autorização do Google", async () => {
    servidor.use(...criarHandlersDaAgenda());
    montar(<TelaDaAgenda conexao={undefined} admin />);
    const botao = await screen.findByRole("link", { name: "Conectar Google Agenda" });
    expect(botao.getAttribute("href")).toBe("/v1/agenda/google/conectar");
  });

  it("desconectada avisa o admin para conectar de novo", async () => {
    servidor.use(...criarHandlersDaAgenda({ agenda: { status: "desconectada" } }));
    montar(<TelaDaAgenda conexao={undefined} admin />);
    expect(await screen.findByText(/foi desconectada/)).toBeTruthy();
    expect(screen.getByRole("link", { name: "Conectar Google Agenda" })).toBeTruthy();
  });

  it("volta do Google com erro mostra o aviso", async () => {
    servidor.use(...criarHandlersDaAgenda());
    montar(<TelaDaAgenda conexao="erro" admin />);
    expect(screen.getByText(/Não foi possível conectar/)).toBeTruthy();
  });

  it("conectada escolhe o calendário do escritório, com o principal já marcado", async () => {
    servidor.use(...criarHandlersDaAgenda({ agenda: { status: "conectada" } }));
    montar(<TelaDaAgenda conexao="ok" admin />);
    const principal = await screen.findByRole("radio", { name: /Novaes Machado/ });
    expect((principal as HTMLInputElement).checked).toBe(true);
    fireEvent.click(screen.getByRole("radio", { name: "Atendimento" }));
    fireEvent.click(screen.getByRole("button", { name: "Usar este calendário" }));
    expect(await screen.findByText(/no calendário Atendimento/)).toBeTruthy();
  });

  it("erro ao ler a agenda oferece tentar de novo", async () => {
    servidor.use(http.get("*/v1/agenda", () => new HttpResponse(null, { status: 500 })));
    montar(<TelaDaAgenda conexao={undefined} admin />);
    expect(await screen.findByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
