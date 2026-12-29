import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { NumerosDoMes } from "../api/numeros-do-mes";
import { audienciaDeExemplo, handlersBasicos } from "../teste/dados";
import { TelaDeAudiencias } from "./tela-de-audiencias";

const servidor = setupServer();
beforeAll(() => {
  // quinta, 17/12/2026
  vi.useFakeTimers({ toFake: ["Date"] });
  vi.setSystemTime(new Date("2026-12-17T12:00:00Z"));
  servidor.listen({ onUnhandledRequest: "error" });
});
afterEach(() => servidor.resetHandlers());
afterAll(() => {
  servidor.close();
  vi.useRealTimers();
});

const numeros: NumerosDoMes = {
  mes: "2026-12",
  total: 12,
  faltam: 7,
  realizadas: 4,
  canceladas: 1,
  comLink: 3,
  soLocal: 2,
  semLocalNemLink: 2,
  clienteCiente: 5,
  clienteNaoCiente: 2,
  testemunhasPendentes: 3,
  preparoMedio: 64,
  preparoCompleto: 1,
  porTipo: [{ tipo: "conciliacao", quantas: 8 }],
  porDia: [{ dia: "2026-12-01", quantas: 2 }],
};

function servir(pedidos: string[] = [], itens = [audienciaDeExemplo]) {
  servidor.use(
    http.get("*/v1/audiencias/numeros-do-mes", ({ request }) => {
      const mes = new URL(request.url).searchParams.get("mes") ?? "";
      pedidos.push(mes);
      return HttpResponse.json({ ...numeros, mes });
    }),
    ...handlersBasicos(itens),
  );
  return pedidos;
}

function montar(aoAbrir = vi.fn()) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeAudiencias aoAbrir={aoAbrir} />
    </QueryClientProvider>,
  );
  return aoAbrir;
}

function cartao(rotulo: string) {
  return within(screen.getByText(rotulo).closest("li") ?? document.body);
}

describe("TelaDeAudiencias", () => {
  it("a lista traz todas as páginas, não só as 50 primeiras", async () => {
    const todas = Array.from({ length: 51 }, (_, i) => ({
      ...audienciaDeExemplo,
      id: `0192b6a0-0000-7000-8000-${String(i).padStart(12, "0")}`,
      cliente: { ...audienciaDeExemplo.cliente, nome: `Cliente ${i + 1}` },
    }));
    servir();
    servidor.use(
      http.get("*/v1/audiencias", ({ request }) => {
        const pagina = Number(new URL(request.url).searchParams.get("pagina") ?? 1);
        const itens = todas.slice((pagina - 1) * 50, pagina * 50);
        return HttpResponse.json({ itens, total: 51, pagina, porPagina: 50 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Lista" }));
    expect(await screen.findByText("Cliente 51")).toBeTruthy();
  });

  it("o painel mostra os números do mês com a frase de contexto", async () => {
    servir();
    montar();
    expect(await screen.findByText("Faltam no mês")).toBeTruthy();
    expect(cartao("Faltam no mês").getByText("7")).toBeTruthy();
    expect(cartao("Faltam no mês").getByText("de 12 no mês")).toBeTruthy();
    expect(cartao("Cliente não ciente").getByText("5 já sabem da audiência")).toBeTruthy();
    expect(cartao("Preparo médio").getByText("64%")).toBeTruthy();
    expect(screen.getByRole("img", { name: "Audiências por dia do mês" })).toBeTruthy();
  });

  it("trocar o mês do painel pede ?mes= do mês seguinte", async () => {
    const pedidos = servir();
    montar();
    await screen.findByText("Faltam no mês");
    fireEvent.click(screen.getByRole("button", { name: "Próximo mês do painel" }));
    await waitFor(() => expect(pedidos).toContain("2027-01"));
    expect(pedidos[0]).toBe("2026-12");
  });

  it("a tela não tem mais a barra de filtros nem a busca", async () => {
    servir();
    montar();
    await screen.findByText("Faltam no mês");
    expect(screen.queryByRole("searchbox")).toBeNull();
    expect(screen.queryByRole("button", { name: "Com pendências" })).toBeNull();
    expect(screen.queryByLabelText("Tipo")).toBeNull();
  });

  it("clicar num horário vazio da semana abre Nova audiência com data e hora", async () => {
    servir();
    montar();
    fireEvent.click(
      await screen.findByRole("button", {
        name: /Nova audiência em 17 de dez.* às 14:00/,
      }),
    );
    const dialogo = screen.getByRole("dialog");
    expect((within(dialogo).getByLabelText("Data *") as HTMLInputElement).value).toMatch(
      /^2026-12-1[4-9]|^2026-12-20/,
    );
    expect((within(dialogo).getByLabelText("Início *") as HTMLInputElement).value).toBe("14:00");
  });

  it("no mês, clicar num dia abre Nova audiência às 09:00", async () => {
    servir();
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Mês" }));
    fireEvent.click(await screen.findByRole("button", { name: "Nova audiência no dia 22" }));
    const dialogo = screen.getByRole("dialog");
    expect((within(dialogo).getByLabelText("Data *") as HTMLInputElement).value).toBe("2026-12-22");
    expect((within(dialogo).getByLabelText("Início *") as HTMLInputElement).value).toBe("09:00");
  });

  it("a lista mostra o título de reserva e abre a audiência", async () => {
    servir();
    const aoAbrir = montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Lista" }));
    const linha = await screen.findByText("Conciliação · Cliente Exemplo");
    fireEvent.click(linha);
    expect(aoAbrir).toHaveBeenCalledWith(audienciaDeExemplo.id);
  });

  it("lista vazia diz isso e erro oferece tentar de novo", async () => {
    servir([], []);
    montar();
    fireEvent.click(await screen.findByRole("tab", { name: "Lista" }));
    expect(await screen.findByText("Nenhuma audiência marcada daqui para frente")).toBeTruthy();
  });

  it("erro do painel oferece tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/audiencias/numeros-do-mes", () => new HttpResponse(null, { status: 500 })),
      ...handlersBasicos(),
    );
    montar();
    expect(await screen.findByText(/Não foi possível carregar os números do mês/)).toBeTruthy();
    expect(screen.getAllByRole("button", { name: "Tentar de novo" }).length).toBeGreaterThan(0);
  });
});

async function abrir() {
  servir();
  montar();
  fireEvent.click(await screen.findByRole("button", { name: /^Nova audiência$/ }));
  return screen.getByRole("dialog");
}

function preencher(dialogo: HTMLElement, tipo: string, hora: string) {
  fireEvent.change(within(dialogo).getByLabelText("Tipo de audiência *"), {
    target: { value: tipo },
  });
  fireEvent.change(within(dialogo).getByLabelText("Data *"), {
    target: { value: "2026-11-10" },
  });
  fireEvent.change(within(dialogo).getByLabelText("Início *"), {
    target: { value: hora },
  });
}

describe("Nova audiência", () => {
  it("sem cliente avisa perto do campo e não envia", async () => {
    const dialogo = await abrir();
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar audiência" }));
    expect(within(dialogo).getByText("Selecione o cliente")).toBeTruthy();
  });

  it("cadastra com título e Idempotency-Key e mostra o aviso do barema", async () => {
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
    fireEvent.change(within(dialogo).getByLabelText("Título (opcional)"), {
      target: { value: "Instrução com duas testemunhas" },
    });
    fireEvent.click(await within(dialogo).findByRole("button", { name: "Cliente Exemplo" }));
    preencher(dialogo, "conciliacao", "14:00");
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar audiência" }));
    expect(await screen.findByText(/Audiência cadastrada! Barema de preparação/)).toBeTruthy();
    expect(chave).toMatch(/^[0-9a-f-]{36}$/);
    expect(corpo).toMatchObject({
      titulo: "Instrução com duas testemunhas",
      tipo: "conciliacao",
      dataHora: "2026-11-10T17:00:00.000Z",
      dataHoraFim: "2026-11-10T18:00:00.000Z",
    });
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
    preencher(dialogo, "una", "09:30");
    fireEvent.change(within(dialogo).getByLabelText(/Número do processo/), {
      target: { value: "123" },
    });
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar audiência" }));
    expect(await within(dialogo).findByText("Processo não é do escritório")).toBeTruthy();
  });
});

describe("Nova audiência: término previsto (spec 081)", () => {
  it("término acompanha o início até ser editado e vai como dataHoraFim (spec 081)", async () => {
    let corpo: unknown;
    const dialogo = await abrir();
    servidor.use(
      http.post("*/v1/audiencias", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ ...audienciaDeExemplo, barema: [] }, { status: 201 });
      }),
    );
    fireEvent.click(await within(dialogo).findByRole("button", { name: "Cliente Exemplo" }));
    preencher(dialogo, "conciliacao", "10:00");
    const termino = within(dialogo).getByLabelText("Término previsto") as HTMLInputElement;
    expect(termino.value).toBe("11:00");
    fireEvent.change(termino, { target: { value: "11:30" } });
    fireEvent.change(within(dialogo).getByLabelText("Início *"), { target: { value: "10:15" } });
    expect(termino.value).toBe("11:30");
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar audiência" }));
    await waitFor(() =>
      expect(corpo).toMatchObject({
        dataHora: "2026-11-10T13:15:00.000Z",
        dataHoraFim: "2026-11-10T14:30:00.000Z",
      }),
    );
  });

  it("422 do término aparece perto do campo Término previsto", async () => {
    const dialogo = await abrir();
    const titulo = "Término previsto deve ser depois do início e em até 12 horas";
    servidor.use(
      http.post("*/v1/audiencias", () =>
        HttpResponse.json({ status: 422, title: titulo }, { status: 422 }),
      ),
    );
    fireEvent.click(await within(dialogo).findByRole("button", { name: "Cliente Exemplo" }));
    preencher(dialogo, "una", "09:30");
    fireEvent.click(within(dialogo).getByRole("button", { name: "Cadastrar audiência" }));
    const campo = within(dialogo).getByLabelText("Término previsto").closest("div");
    expect(await within(campo as HTMLElement).findByText(titulo)).toBeTruthy();
  });
});
