import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { AudienciaDaLista } from "../../rotulos";
import { audienciaDeExemplo, handlersBasicos, testemunhaDeExemplo } from "../../teste/dados";
import { AgendaDeAudiencias } from "./agenda-de-audiencias";

const servidor = setupServer();
beforeAll(() => {
  // terça, 10/11/2026: a semana vai de 09 a 15/11 e a audiência de exemplo cai nela
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date("2026-11-10T12:00:00Z"));
  servidor.listen({ onUnhandledRequest: "error" });
});
afterEach(() => servidor.resetHandlers());
afterAll(() => {
  servidor.close();
  vi.useRealTimers();
});

const comSala: AudienciaDaLista = {
  ...audienciaDeExemplo,
  link: "https://sala.exemplo.com/123",
};
const preparoDeExemplo = {
  modo: "livre",
  titulo: "Contradições entre inicial e contestação",
  paragrafos: ["Parágrafo de exemplo."],
  blocos: [{ titulo: "Pontos", itens: ["Item de exemplo"] }],
  aviso: "Confira nos autos.",
  geradoEm: "2026-11-10T12:00:00Z",
};

function montar(itens: AudienciaDaLista[] = [comSala]) {
  servidor.use(
    ...handlersBasicos(itens),
    http.get("*/v1/audiencias/:id/testemunhas", () =>
      HttpResponse.json({ itens: [testemunhaDeExemplo] }),
    ),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  const aoAbrirPagina = vi.fn();
  render(
    <QueryClientProvider client={queryClient}>
      <AgendaDeAudiencias aoAbrirPagina={aoAbrirPagina} aoNovaEm={vi.fn()} />
    </QueryClientProvider>,
  );
  return aoAbrirPagina;
}

async function abrirGaveta() {
  // a semana tem a lista do celular e a grade do computador; o primeiro cartão basta
  const [cartao] = await screen.findAllByRole("button", {
    name: "14:00–15:00 Conciliação · Cliente Exemplo",
  });
  if (cartao === undefined) throw new Error("cartão não achado");
  fireEvent.click(cartao);
  return screen.getByRole("dialog");
}

describe("AgendaDeAudiencias", () => {
  it("mostra a semana com o cartão, o dia de hoje e o link da sala em outra aba", async () => {
    montar();
    expect((await screen.findAllByText("Conciliação · Cliente Exemplo")).length).toBeGreaterThan(0);
    expect(screen.getByText(/09 a 15 de novembro de 2026/)).toBeTruthy();
    expect(document.querySelector('[aria-current="date"]')?.textContent).toMatch(/10/);
    const [sala] = screen.getAllByRole("link", { name: "Entrar na sala" });
    if (sala === undefined) throw new Error("sala não achada");
    expect(sala.getAttribute("href")).toBe(comSala.link);
    expect(sala.getAttribute("target")).toBe("_blank");
    expect(sala.getAttribute("rel")).toMatch(/noopener/);
  });

  it("clique no cartão abre a gaveta com testemunhas e Abrir audiência", async () => {
    const aoAbrirPagina = montar();
    const gaveta = await abrirGaveta();
    expect(await within(gaveta).findByText("Testemunha Exemplo")).toBeTruthy();
    expect(within(gaveta).getByText("Ex-colega de trabalho")).toBeTruthy();
    fireEvent.click(within(gaveta).getByRole("button", { name: "Abrir audiência" }));
    expect(aoAbrirPagina).toHaveBeenCalledWith(comSala.id);
  });

  it("sem processo ligado o campo Processo já aparece; Pedir ao Caco manda modo livre com texto e comando", async () => {
    let corpo: unknown;
    montar();
    servidor.use(
      http.post("*/v1/audiencias/:id/preparo-ia", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(preparoDeExemplo);
      }),
    );
    const gaveta = await abrirGaveta();
    fireEvent.change(within(gaveta).getByLabelText("Processo"), {
      target: { value: "Texto colado" },
    });
    fireEvent.change(within(gaveta).getByLabelText("O que o Caco deve fazer"), {
      target: { value: "Liste as contradições" },
    });
    fireEvent.click(within(gaveta).getByRole("button", { name: "Pedir ao Caco" }));
    expect(await within(gaveta).findByText(preparoDeExemplo.titulo)).toBeTruthy();
    expect(corpo).toEqual({
      modo: "livre",
      textoDoProcesso: "Texto colado",
      comando: "Liste as contradições",
    });
    expect(within(gaveta).getByRole("button", { name: "Baixar PDF" })).toBeTruthy();
    expect(within(gaveta).getByRole("button", { name: "Baixar Word" })).toBeTruthy();
  });

  it("com processo ligado o campo fica atrás de Anexar o processo e o Caco manda resumo", async () => {
    let corpo: unknown;
    montar([{ ...comSala, processoId: "0192b6a0-0000-7000-8000-0000000000f1" }]);
    servidor.use(
      http.post("*/v1/audiencias/:id/preparo-ia", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ ...preparoDeExemplo, modo: "resumo" });
      }),
    );
    const gaveta = await abrirGaveta();
    expect(within(gaveta).queryByLabelText("Processo")).toBeNull();
    fireEvent.click(within(gaveta).getByRole("button", { name: "Pedir ao Caco" }));
    await waitFor(() => expect(corpo).toEqual({ modo: "resumo" }));
    fireEvent.click(within(gaveta).getByRole("button", { name: "Anexar o processo" }));
    expect(within(gaveta).getByLabelText("Processo")).toBeTruthy();
  });

  it("503 da IA mostra o motivo e Tentar de novo", async () => {
    montar();
    servidor.use(
      http.post("*/v1/audiencias/:id/preparo-ia", () =>
        HttpResponse.json({ status: 503, title: "x", motivo: "sem_chave" }, { status: 503 }),
      ),
    );
    const gaveta = await abrirGaveta();
    fireEvent.click(within(gaveta).getByRole("button", { name: "Perguntas para as testemunhas" }));
    fireEvent.click(within(gaveta).getByRole("button", { name: "Pedir ao Caco" }));
    expect(await within(gaveta).findByText(/ainda não foi conectada/)).toBeTruthy();
    expect(within(gaveta).getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});

describe("Semana vazia e título", () => {
  it("semana vazia mostra a frase", async () => {
    montar([]);
    expect(await screen.findByText("Nenhuma audiência nesta semana.")).toBeTruthy();
  });

  it("título livre aparece no cartão e na gaveta, com o cliente embaixo", async () => {
    montar([{ ...comSala, titulo: "Instrução com duas testemunhas" }]);
    const [cartao] = await screen.findAllByRole("button", {
      name: "14:00–15:00 Instrução com duas testemunhas",
    });
    if (cartao === undefined) throw new Error("cartão não achado");
    fireEvent.click(cartao);
    const gaveta = screen.getByRole("dialog");
    expect(
      within(gaveta).getByRole("heading", { name: "Instrução com duas testemunhas" }),
    ).toBeTruthy();
    expect(within(gaveta).getByText("Cliente Exemplo")).toBeTruthy();
  });
});
