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

// as duas são da OpenAI: só o uso separa uma da outra, no título da linha e no rótulo do campo
const AGENTES = "OpenAI — agentes, voz e base de conhecimento";
const MINUTONM = "OpenAI — MinutoNM (minutas)";

const campo = (chave: string) =>
  screen.getByLabelText(`Nova chave da ${chave}`) as HTMLInputElement;
const linhaDa = (chave: string) => {
  const linha = screen.getByRole("heading", { name: chave }).closest("li");
  if (!linha) throw new Error(`sem linha da ${chave}`);
  return within(linha);
};

describe("TelaDeChaves", () => {
  it("só as duas chaves da OpenAI, com estado, final, origem e quem trocou (spec 101, cenário 11)", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    const titulos = screen.getAllByRole("heading", { level: 2 }).map((t) => t.textContent);
    expect(titulos).toEqual([AGENTES, MINUTONM]);
    expect(document.body.textContent).not.toMatch(/anthropic/i);
    const agentes = linhaDa(AGENTES);
    expect(agentes.getByText(/termina em ••••AB12/)).toBeTruthy();
    expect(agentes.getByText(/pela tela/)).toBeTruthy();
    expect(agentes.getByText(/dono@exemplo\.local em 28\/10\/2026 14:05/)).toBeTruthy();
    expect(linhaDa(MINUTONM).getByText("Faltando")).toBeTruthy();
    for (const chave of [AGENTES, MINUTONM]) {
      expect(linhaDa(chave).getByLabelText(`Nova chave da ${chave}`)).toBe(campo(chave));
      expect(campo(chave).type).toBe("password");
      expect(campo(chave).autocomplete).toBe("off");
    }
  });

  it("422 aparece perto do botão e o campo continua com o que foi digitado", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo(MINUTONM), { target: { value: "recusada-1234" } });
    fireEvent.click(linhaDa(MINUTONM).getByRole("button", { name: "Testar e salvar" }));
    expect((await linhaDa(MINUTONM).findByRole("alert")).textContent).toContain("recusou a chave");
    expect(campo(MINUTONM).value).toBe("recusada-1234");
  });

  it("503 diz que não deu para testar", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo(MINUTONM), { target: { value: "fora-1234" } });
    fireEvent.click(linhaDa(MINUTONM).getByRole("button", { name: "Testar e salvar" }));
    expect((await screen.findByRole("alert")).textContent).toContain("Não deu para testar agora");
  });

  it("salvar limpa o campo e troca só o final daquela chave", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo(MINUTONM), { target: { value: "sk-nova-9XYZ" } });
    fireEvent.click(linhaDa(MINUTONM).getByRole("button", { name: "Testar e salvar" }));
    expect(await screen.findByText("Chave aceita pelo provedor e salva.")).toBeTruthy();
    expect(campo(MINUTONM).value).toBe("");
    expect(await linhaDa(MINUTONM).findByText(/••••9XYZ/)).toBeTruthy();
    expect(linhaDa(AGENTES).getByText(/••••AB12/)).toBeTruthy();
  });

  it("remover pede confirmação explicando a volta ao arquivo do servidor", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.click(screen.getByRole("button", { name: "Remover chave da tela" }));
    expect(screen.getByText(/volta a valer a do arquivo do servidor/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Remover chave" }));
    expect(await linhaDa(AGENTES).findByText("Faltando")).toBeTruthy();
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

describe("Conta sem crédito e chave sem permissão (spec 025, cenários 11 e 12)", () => {
  it("conta sem crédito aparece na linha com o destaque de erro", async () => {
    servidor.use(
      ...criarHandlersDasChaves({
        chaves: [{ provedor: "openai", estado: "sem_credito", origem: "tela", final: "AB12" }],
      }),
    );
    montar();
    expect((await screen.findByText("Sem crédito no provedor")).className).toContain(
      "text-destructive",
    );
  });

  it("422 de conta sem crédito não diz que a chave foi recusada", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo(MINUTONM), { target: { value: "sem-credito-1234" } });
    fireEvent.click(linhaDa(MINUTONM).getByRole("button", { name: "Testar e salvar" }));
    expect((await linhaDa(MINUTONM).findByRole("alert")).textContent).toBe(
      "A conta do provedor está sem crédito. A chave anterior segue valendo.",
    );
  });

  it("422 de chave sem permissão diz qual permissão falta", async () => {
    servidor.use(...criarHandlersDasChaves());
    montar();
    await screen.findByText("Configurada");
    fireEvent.change(campo(MINUTONM), { target: { value: "sem-permissao-1234" } });
    fireEvent.click(linhaDa(MINUTONM).getByRole("button", { name: "Testar e salvar" }));
    expect((await linhaDa(MINUTONM).findByRole("alert")).textContent).toBe(
      "A chave não tem permissão para conversar (Responses). A chave anterior segue valendo.",
    );
  });
});
