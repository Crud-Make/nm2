import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { audienciaDeExemplo, handlersBasicos } from "../teste/dados";
import { TelaDeAudiencias } from "./tela-de-audiencias";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// a Agenda é a vista padrão (spec 079); estes testes são da lista
async function abrirLista() {
  fireEvent.click(await screen.findByRole("tab", { name: "Lista" }));
}

function montar(aoAbrir = vi.fn()) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeAudiencias aoAbrir={aoAbrir} />
    </QueryClientProvider>,
  );
  return aoAbrir;
}

describe("TelaDeAudiencias", () => {
  it("mostra os números do topo da API e as testemunhas como ainda não disponível", async () => {
    servidor.use(...handlersBasicos());
    montar();
    expect(await screen.findByText("sem cliente confirmado")).toBeTruthy();
    expect(screen.getByText("com pendências").previousElementSibling?.textContent).toBe("2");
    expect(screen.getByText("testemunhas pendentes: ainda não disponível")).toBeTruthy();
  });

  it("lista a audiência com o % de preparo e abre a preparação ao clicar", async () => {
    servidor.use(...handlersBasicos());
    const aoAbrir = montar();
    await abrirLista();
    const linha = await screen.findByText("Adv. Advogada Exemplo");
    expect(screen.getAllByText("40%").length).toBeGreaterThan(0);
    fireEvent.click(linha);
    expect(aoAbrir).toHaveBeenCalledWith(audienciaDeExemplo.id);
  });

  it("sem audiência mostra o vazio com o que fazer", async () => {
    servidor.use(...handlersBasicos([]));
    montar();
    await abrirLista();
    expect(await screen.findByText("Nenhuma audiência encontrada")).toBeTruthy();
    expect(screen.getByText("Ajuste os filtros ou cadastre uma nova audiência")).toBeTruthy();
  });

  it("erro ao listar oferece tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/audiencias", () => new HttpResponse(null, { status: 500 })),
      ...handlersBasicos(),
    );
    montar();
    await abrirLista();
    expect(await screen.findByRole("button", { name: "Tentar de novo" })).toBeTruthy();
    expect(screen.getByText(/Não foi possível carregar as audiências/)).toBeTruthy();
  });

  it("filtros vão para a API: tipo e só com pendências", async () => {
    const pedidos: URLSearchParams[] = [];
    servidor.use(
      http.get("*/v1/audiencias", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams);
        return HttpResponse.json({ itens: [], total: 0, pagina: 1, porPagina: 50 });
      }),
      ...handlersBasicos(),
    );
    montar();
    await abrirLista();
    await screen.findByText("Nenhuma audiência encontrada");
    fireEvent.change(screen.getByLabelText("Tipo"), { target: { value: "una" } });
    fireEvent.click(screen.getByRole("button", { name: "Com pendências" }));
    await waitFor(() =>
      expect(pedidos.some((q) => q.get("tipo") === "una" && q.get("pendencias") === "true")).toBe(
        true,
      ),
    );
  });

  it("vista de mês pede o mês inteiro e mostra a grade", async () => {
    const pedidos: URLSearchParams[] = [];
    servidor.use(
      http.get("*/v1/audiencias", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams);
        return HttpResponse.json({ itens: [], total: 0, pagina: 1, porPagina: 50 });
      }),
      ...handlersBasicos(),
    );
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Mês" }));
    expect(await screen.findByRole("button", { name: "Próximo mês" })).toBeTruthy();
    await waitFor(() =>
      expect(pedidos.some((q) => q.get("de") !== null && q.get("ate") !== null)).toBe(true),
    );
  });
});

describe("Nova audiência", () => {
  async function abrir() {
    servidor.use(...handlersBasicos());
    montar();
    fireEvent.click(await screen.findByRole("button", { name: /Nova Audiência/ }));
    return screen.getByRole("dialog");
  }

  it("sem cliente avisa perto do campo e não envia", async () => {
    const dialogo = await abrir();
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar Audiência" }));
    expect(within(dialogo).getByText("Selecione o cliente")).toBeTruthy();
  });

  it("cadastra com Idempotency-Key e mostra o aviso do barema", async () => {
    let chave: string | null = null;
    let corpo: unknown;
    const dialogo = await abrir();
    servidor.use(
      http.post("*/v1/audiencias", async ({ request }) => {
        chave = request.headers.get("Idempotency-Key");
        corpo = await request.json();
        return HttpResponse.json({ ...audienciaDeExemplo, barema: [] }, { status: 201 });
      }),
    );
    fireEvent.click(await within(dialogo).findByRole("button", { name: "Cliente Exemplo" }));
    fireEvent.change(within(dialogo).getByLabelText("Tipo de audiência *"), {
      target: { value: "conciliacao" },
    });
    fireEvent.change(within(dialogo).getByLabelText("Data *"), { target: { value: "2026-11-10" } });
    fireEvent.change(within(dialogo).getByLabelText("Hora *"), { target: { value: "14:00" } });
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar Audiência" }));
    expect(await screen.findByText(/Audiência cadastrada! Barema de preparação/)).toBeTruthy();
    expect(chave).toMatch(/^[0-9a-f-]{36}$/);
    expect(corpo).toMatchObject({ tipo: "conciliacao", dataHora: "2026-11-10T17:00:00.000Z" });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("422 da API aparece perto do campo do processo", async () => {
    const dialogo = await abrir();
    servidor.use(
      http.post("*/v1/audiencias", () =>
        HttpResponse.json({ status: 422, title: "Processo não é do escritório" }, { status: 422 }),
      ),
    );
    fireEvent.click(await within(dialogo).findByRole("button", { name: "Cliente Exemplo" }));
    fireEvent.change(within(dialogo).getByLabelText("Tipo de audiência *"), {
      target: { value: "una" },
    });
    fireEvent.change(within(dialogo).getByLabelText("Data *"), { target: { value: "2026-11-10" } });
    fireEvent.change(within(dialogo).getByLabelText("Hora *"), { target: { value: "09:30" } });
    fireEvent.change(within(dialogo).getByLabelText(/Número do processo/), {
      target: { value: "123" },
    });
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar Audiência" }));
    expect(await within(dialogo).findByText("Processo não é do escritório")).toBeTruthy();
    expect((within(dialogo).getByLabelText(/Número do processo/) as HTMLInputElement).value).toBe(
      "123",
    );
  });
});
