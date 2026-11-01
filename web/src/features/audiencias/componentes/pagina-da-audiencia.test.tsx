import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { detalheDeExemplo, handlersBasicos } from "../teste/dados";
import { PaginaDaAudiencia } from "./pagina-da-audiencia";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = detalheDeExemplo.id;

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const aoVoltar = vi.fn();
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaDaAudiencia id={ID} aoVoltar={aoVoltar} />
    </QueryClientProvider>,
  );
  return aoVoltar;
}

function comDetalhe(detalhe = detalheDeExemplo) {
  servidor.use(
    http.get(`*/v1/audiencias/${ID}`, () => HttpResponse.json(detalhe)),
    ...handlersBasicos(),
  );
}

describe("PaginaDaAudiencia", () => {
  it("cabeçalho mostra o semáforo e o % de preparo que vêm da API", async () => {
    comDetalhe();
    montar();
    expect(await screen.findByRole("heading", { name: "Cliente Exemplo" })).toBeTruthy();
    expect(screen.getByText("Atenção")).toBeTruthy();
    expect(screen.getAllByText("40%").length).toBe(2);
    expect(screen.getByText("1 de 3 itens concluídos")).toBeTruthy();
  });

  it("barema em grupos, sem selo IA, com quem marcou", async () => {
    comDetalhe();
    montar();
    expect(await screen.findByText("Geral")).toBeTruthy();
    expect(screen.getByText("Acordo / Conciliação")).toBeTruthy();
    expect(screen.getByText(/Advogada Exemplo ·/)).toBeTruthy();
    expect(screen.queryByText("IA")).toBeNull();
  });

  it("marcar item manda concluido e relê a audiência", async () => {
    let corpo: unknown;
    let leituras = 0;
    servidor.use(
      http.get(`*/v1/audiencias/${ID}`, () => {
        leituras += 1;
        return HttpResponse.json(detalheDeExemplo);
      }),
      http.patch("*/v1/itens-barema-audiencia/:id", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ ...detalheDeExemplo.barema[0], status: "concluido" });
      }),
      ...handlersBasicos(),
    );
    montar();
    fireEvent.click(await screen.findByRole("checkbox", { name: "Cliente ciente da audiência" }));
    await waitFor(() => expect(corpo).toEqual({ status: "concluido" }));
    await waitFor(() => expect(leituras).toBeGreaterThan(1));
  });

  it("adicionar e remover item chamam a API", async () => {
    let adicionado: unknown;
    let removido = "";
    comDetalhe();
    servidor.use(
      http.post(`*/v1/audiencias/${ID}/barema`, async ({ request }) => {
        adicionado = await request.json();
        return HttpResponse.json(detalheDeExemplo.barema[0], { status: 201 });
      }),
      http.delete("*/v1/itens-barema-audiencia/:id", ({ params }) => {
        removido = String(params.id);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    montar();
    fireEvent.change(await screen.findByLabelText("Novo item do barema"), {
      target: { value: "Levar CTPS" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Adicionar item" }));
    await waitFor(() => expect(adicionado).toEqual({ rotulo: "Levar CTPS" }));
    fireEvent.click(screen.getByRole("button", { name: "Remover Processo revisado" }));
    await waitFor(() => expect(removido).toBe(detalheDeExemplo.barema[1]?.id));
  });
});

describe("PaginaDaAudiencia: dados e estados", () => {
  it("status muda pelo seletor do cabeçalho", async () => {
    let corpo: unknown;
    comDetalhe();
    servidor.use(
      http.patch(`*/v1/audiencias/${ID}`, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({
          ...detalheDeExemplo,
          status: "realizada",
          semaforo: { cor: "verde", rotulo: "Realizada" },
        });
      }),
    );
    montar();
    fireEvent.change(await screen.findByLabelText("Status"), { target: { value: "realizada" } });
    await waitFor(() => expect(corpo).toEqual({ status: "realizada" }));
    expect(await screen.findAllByText("Realizada")).toBeTruthy();
  });

  it("salvar data/local/link avisa 'Dados atualizados!'", async () => {
    let corpo: unknown;
    comDetalhe();
    servidor.use(
      http.patch(`*/v1/audiencias/${ID}`, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(detalheDeExemplo);
      }),
    );
    montar();
    fireEvent.change(await screen.findByLabelText("Local"), { target: { value: "Fórum, sala 4" } });
    fireEvent.click(screen.getByRole("button", { name: "Salvar data/local/link" }));
    expect(await screen.findByText("Dados atualizados!")).toBeTruthy();
    expect(corpo).toEqual({
      dataHora: "2026-11-10T17:00:00.000Z",
      local: "Fórum, sala 4",
      link: null,
    });
  });

  it("outras abas aparecem como ainda não disponível", async () => {
    comDetalhe();
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Testemunhas" }));
    expect(screen.getByText("Ainda não disponível.")).toBeTruthy();
    expect(screen.getByRole("tab", { name: "Análise & IA" })).toBeTruthy();
  });

  it("404 mostra audiência não encontrada e volta para a lista", async () => {
    servidor.use(
      http.get(`*/v1/audiencias/${ID}`, () => new HttpResponse(null, { status: 404 })),
      ...handlersBasicos(),
    );
    const aoVoltar = montar();
    expect(await screen.findByText("Audiência não encontrada.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Voltar para Audiências/ }));
    expect(aoVoltar).toHaveBeenCalled();
  });

  it("erro ao carregar oferece tentar de novo", async () => {
    servidor.use(
      http.get(`*/v1/audiencias/${ID}`, () => new HttpResponse(null, { status: 500 })),
      ...handlersBasicos(),
    );
    montar();
    expect(await screen.findByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
