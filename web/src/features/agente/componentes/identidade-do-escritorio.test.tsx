import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { IdentidadeEscritorio } from "../api/identidade";
import { IdentidadeDoEscritorio } from "./identidade-do-escritorio";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

const ROTA = "*/v1/identidade-escritorio";
const V1 = { versao: 1, texto: "Somos um escritório.", criadoEm: "2026-11-01T12:00:00Z" };
const V2 = { ...V1, versao: 2, texto: "Somos um escritório de família.", criadoPor: "Ana" };
const COM_DUAS: IdentidadeEscritorio = { publicada: V2, versoes: [V2, V1] };

function montar(admin: boolean, resposta: IdentidadeEscritorio | number) {
  servidor.use(
    http.get(ROTA, () =>
      typeof resposta === "number"
        ? HttpResponse.json({ title: "falhou" }, { status: resposta })
        : HttpResponse.json(resposta),
    ),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <IdentidadeDoEscritorio admin={admin} />
    </QueryClientProvider>,
  );
}

describe("Identidade do escritório", () => {
  it("mostra o erro com tentar de novo", async () => {
    montar(true, 500);
    expect(await screen.findByText(/Não foi possível ler a identidade/)).toBeTruthy();
  });

  it("atendente sem identidade vê o vazio e nenhum campo", async () => {
    montar(false, { versoes: [] });
    expect(await screen.findByText(/ainda não escreveu a identidade/)).toBeTruthy();
    expect(screen.queryByRole("textbox")).toBeNull();
  });

  it("atendente lê o texto publicado sem Publicar nem Restaurar", async () => {
    montar(false, COM_DUAS);
    expect(await screen.findByText(V2.texto)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Publicar" })).toBeNull();
    expect(screen.queryByRole("button", { name: /Restaurar/ })).toBeNull();
    expect(screen.getByText(/por Ana/)).toBeTruthy();
  });

  it("Publicar só liga com 10 a 20.000 caracteres e texto mudado", async () => {
    montar(true, { versoes: [] });
    const campo = await screen.findByRole("textbox");
    const publicar = screen.getByRole("button", { name: "Publicar" });
    expect(publicar).toHaveProperty("disabled", true);
    fireEvent.change(campo, { target: { value: "curto" } });
    expect(screen.getByText(/pelo menos 10/)).toBeTruthy();
    expect(publicar).toHaveProperty("disabled", true);
    fireEvent.change(campo, { target: { value: "x".repeat(20001) } });
    expect(screen.getByText(/Passou do limite/)).toBeTruthy();
    expect(publicar).toHaveProperty("disabled", true);
    fireEvent.change(campo, { target: { value: "Somos um escritório." } });
    expect(publicar).toHaveProperty("disabled", false);
  });

  it("publica e avisa", async () => {
    servidor.use(http.put(ROTA, () => HttpResponse.json({ publicada: V1, versoes: [V1] })));
    montar(true, { versoes: [] });
    fireEvent.change(await screen.findByRole("textbox"), { target: { value: V1.texto } });
    fireEvent.click(screen.getByRole("button", { name: "Publicar" }));
    expect(await screen.findByText(/Publicada\./)).toBeTruthy();
    expect(screen.getByText("Atende agora")).toBeTruthy();
  });

  it("restaura uma versão antiga", async () => {
    const V3 = { ...V1, versao: 3 };
    servidor.use(
      http.post(`${ROTA}/versoes/1/restaurar`, () =>
        HttpResponse.json({ publicada: V3, versoes: [V3, V2, V1] }),
      ),
    );
    montar(true, COM_DUAS);
    fireEvent.click(await screen.findByRole("button", { name: "Restaurar versão 1" }));
    expect(await screen.findByText("Versão 3")).toBeTruthy();
    expect(screen.getByRole("textbox")).toHaveProperty("value", V1.texto);
  });
});
