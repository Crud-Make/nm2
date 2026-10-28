import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDasChaves } from "../mocks/handlers";
import { TelaDeChaves } from "./tela-de-chaves";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeChaves />
    </QueryClientProvider>,
  );
}

const campo = (nome: string) => screen.getByLabelText(`Nova chave da ${nome}`) as HTMLInputElement;
const linhaDa = (nome: string) => {
  const linha = screen.getByRole("heading", { name: new RegExp(nome) }).closest("li");
  if (!linha) throw new Error(`sem linha da ${nome}`);
  return within(linha);
};

describe("TelaDeChaves", () => {
  it("uma linha por provedor com estado, final, origem e quem trocou", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    const anthropic = linhaDa("Anthropic");
    expect(anthropic.getByText(/termina em ••••AB12/)).toBeTruthy();
    expect(anthropic.getByText(/pela tela/)).toBeTruthy();
    expect(anthropic.getByText(/dono@exemplo\.local em 28\/10\/2026 14:05/)).toBeTruthy();
    expect(linhaDa("OpenAI").getByText("Faltando")).toBeTruthy();
    expect(campo("Anthropic").type).toBe("password");
    expect(campo("Anthropic").autocomplete).toBe("off");
  });

  it("422 aparece perto do botão e o campo continua com o que foi digitado", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo("OpenAI"), { target: { value: "recusada-1234" } });
    fireEvent.click(linhaDa("OpenAI").getByRole("button", { name: "Testar e salvar" }));
    expect((await linhaDa("OpenAI").findByRole("alert")).textContent).toContain("recusou a chave");
    expect(campo("OpenAI").value).toBe("recusada-1234");
  });

  it("503 diz que não deu para testar", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo("OpenAI"), { target: { value: "fora-1234" } });
    fireEvent.click(linhaDa("OpenAI").getByRole("button", { name: "Testar e salvar" }));
    expect((await screen.findByRole("alert")).textContent).toContain("Não deu para testar agora");
  });

  it("salvar limpa o campo e mostra o final novo", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo("OpenAI"), { target: { value: "sk-nova-9XYZ" } });
    fireEvent.click(linhaDa("OpenAI").getByRole("button", { name: "Testar e salvar" }));
    expect(await screen.findByText("Chave aceita pelo provedor e salva.")).toBeTruthy();
    expect(campo("OpenAI").value).toBe("");
    expect(await linhaDa("OpenAI").findByText(/••••9XYZ/)).toBeTruthy();
  });

  it("remover pede confirmação explicando a volta ao arquivo do servidor", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.click(screen.getByRole("button", { name: "Remover chave da tela" }));
    expect(screen.getByText(/volta a valer a do arquivo do servidor/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Remover chave" }));
    expect(await linhaDa("Anthropic").findByText("Faltando")).toBeTruthy();
  });

  it("404 mostra página não encontrada; outro erro, a mensagem com tentar de novo", async () => {
    servidor.use(http.get("*/v1/plataforma/chaves", () => new HttpResponse(null, { status: 404 })));
    montar();
    expect(await screen.findByText("Página não encontrada")).toBeTruthy();
    cleanup();
    servidor.use(http.get("*/v1/plataforma/chaves", () => new HttpResponse(null, { status: 500 })));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("ler as chaves");
  });
});
