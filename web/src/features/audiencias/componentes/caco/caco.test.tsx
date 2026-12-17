import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { AudienciaDaLista } from "../../rotulos";
import { audienciaDeExemplo } from "../../teste/dados";
import { BlocoDoCaco } from "./bloco-do-caco";

const servidor = setupServer();
beforeAll(() => {
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date("2026-11-01T12:00:00Z"));
  servidor.listen({ onUnhandledRequest: "error" });
});
afterEach(() => {
  servidor.resetHandlers();
  vi.unstubAllGlobals();
});
afterAll(() => {
  servidor.close();
  vi.useRealTimers();
});

const comProcesso: AudienciaDaLista = {
  ...audienciaDeExemplo,
  processoId: "0192b6a0-0000-7000-8000-0000000000f1",
};
const segunda: AudienciaDaLista = {
  ...audienciaDeExemplo,
  id: "0192b6a0-0000-7000-8000-000000000002",
  titulo: "Instrução do caso Exemplo",
  dataHora: "2026-11-20T13:00:00Z",
};
const preparo = {
  modo: "resumo",
  titulo: "Resumo do processo de exemplo",
  paragrafos: ["Primeiro parágrafo inteiro do resumo de exemplo."],
  blocos: [{ titulo: "Pontos de atenção", itens: ["Item de exemplo"] }],
  aviso: null,
  geradoEm: "2026-11-01T12:00:00Z",
};

function montar(itens: AudienciaDaLista[], resposta?: () => Response, segurar = false) {
  const corpos: { id: string; corpo: unknown }[] = [];
  servidor.use(
    http.post("*/v1/audiencias/:id/preparo-ia", async ({ request, params }) => {
      corpos.push({ id: String(params.id), corpo: await request.json() });
      if (segurar) await delay("infinite");
      return resposta?.() ?? HttpResponse.json(preparo);
    }),
  );
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <BlocoDoCaco audiencias={itens} />
    </QueryClientProvider>,
  );
  return corpos;
}

function menosMovimento(ligado: boolean) {
  vi.stubGlobal("matchMedia", (q: string) => ({
    matches: ligado && q.includes("reduce"),
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
}

describe("BlocoDoCaco", () => {
  it("escolhe a audiência pelo título e manda o resumo com o processo ligado", async () => {
    const corpos = montar([comProcesso, { ...segunda, processoId: comProcesso.processoId }]);
    expect(screen.getByRole("heading", { name: "Caco prepara a audiência" })).toBeTruthy();
    expect(screen.queryByLabelText("Processo")).toBeNull();
    fireEvent.change(screen.getByLabelText("Audiência"), {
      target: { value: segunda.id },
    });
    expect(screen.getByRole("option", { name: /Instrução do caso Exemplo/ })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Pedir ao Caco" }));
    expect(await screen.findByText(preparo.titulo)).toBeTruthy();
    expect(corpos).toEqual([{ id: segunda.id, corpo: { modo: "resumo" } }]);
    expect(screen.getByText("Preparado pelo Caco — revisar antes de usar")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Baixar PDF" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Baixar Word" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Baixar PDF (fim do resultado)" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Baixar Word (fim do resultado)" })).toBeTruthy();
  });

  it("pedido escrito manda modo livre com o comando e o texto do processo", async () => {
    const corpos = montar([audienciaDeExemplo]);
    fireEvent.change(screen.getByLabelText("Processo"), {
      target: { value: "Texto colado" },
    });
    fireEvent.change(screen.getByLabelText("O que o Caco deve fazer"), {
      target: { value: "Liste as contradições" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Pedir ao Caco" }));
    await waitFor(() =>
      expect(corpos[0]?.corpo).toEqual({
        modo: "livre",
        comando: "Liste as contradições",
        textoDoProcesso: "Texto colado",
      }),
    );
  });

  it("com menos movimento o resultado aparece inteiro, sem animação", async () => {
    menosMovimento(true);
    montar([comProcesso]);
    fireEvent.click(screen.getByRole("button", { name: "Perguntas para as testemunhas" }));
    fireEvent.click(screen.getByRole("button", { name: "Pedir ao Caco" }));
    const paragrafo = await screen.findByText(preparo.paragrafos[0] ?? "");
    expect(paragrafo.className).not.toContain("caco-linha");
    expect(paragrafo.getAttribute("style")).toBeNull();
  });

  it("com movimento as linhas entram em sequência", async () => {
    menosMovimento(false);
    montar([comProcesso]);
    fireEvent.click(screen.getByRole("button", { name: "Pedir ao Caco" }));
    const item = await screen.findByText("Item de exemplo");
    expect(item.className).toContain("caco-linha");
    expect(item.getAttribute("style")).toContain("animation-delay");
  });

  it("erro 503 mostra o motivo e Tentar de novo pede outra vez", async () => {
    const corpos = montar([comProcesso], () =>
      HttpResponse.json({ status: 503, title: "x", motivo: "sem_chave" }, { status: 503 }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Pedir ao Caco" }));
    expect(await screen.findByText(/ainda não foi conectada/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    await waitFor(() => expect(corpos).toHaveLength(2));
  });
});

describe("Logo do Caco", () => {
  it("sem audiências mostra o vazio", () => {
    montar([]);
    expect(screen.getByText("Nenhuma audiência para preparar")).toBeTruthy();
  });

  it("mostra a logo do Caco, parada e sem selo redondo, enquanto ninguém pediu", () => {
    montar([comProcesso]);
    const logo = screen.getByAltText("Caco");
    expect(logo.getAttribute("src")).toBe("/caco.webp");
    expect(logo.closest(".caco-logo")?.getAttribute("data-animado")).toBe("nao");
    expect(document.querySelector("circle")).toBeNull();
  });

  it("durante o pedido a logo maior fica animada com o brilho", async () => {
    menosMovimento(false);
    montar([comProcesso], undefined, true);
    fireEvent.click(screen.getByRole("button", { name: "Pedir ao Caco" }));
    const status = await screen.findByRole("status", {
      name: "Caco preparando a audiência",
    });
    const logo = status.querySelector(".caco-logo");
    expect(logo?.getAttribute("data-animado")).toBe("sim");
    expect(status.querySelector(".caco-logo-brilho")).toBeTruthy();
    expect(status.textContent).toContain("Lendo o processo");
  });

  it("com menos movimento a logo fica parada durante o pedido", async () => {
    menosMovimento(true);
    montar([comProcesso], undefined, true);
    fireEvent.click(screen.getByRole("button", { name: "Pedir ao Caco" }));
    const status = await screen.findByRole("status", {
      name: "Caco preparando a audiência",
    });
    expect(status.querySelector(".caco-logo")?.getAttribute("data-animado")).toBe("nao");
    expect(status.querySelector(".caco-logo-brilho")).toBeNull();
  });

  it("sem título mostra Tipo · Cliente e, sem processo, o campo de anexar já aparece", () => {
    montar([audienciaDeExemplo]);
    expect(screen.getByRole("option", { name: /Conciliação · Cliente Exemplo/ })).toBeTruthy();
    expect(screen.getByLabelText("Processo")).toBeTruthy();
    expect(screen.getByText(/Sem processo ligado/)).toBeTruthy();
  });
});
