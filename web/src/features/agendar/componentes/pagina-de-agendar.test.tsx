import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Horario, Link } from "../api/agendar";
import { PaginaDeAgendar } from "./pagina-de-agendar";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const URL = "*/v1/publico/agendar/:token";

function horario(hora: string, preferido: boolean, dia = "qui, 05/11"): Horario {
  return {
    inicio: `2026-11-05T${hora}:00-03:00`,
    fim: `2026-11-05T${hora}:30-03:00`,
    dia,
    hora,
    rotulo: `quinta-feira, 05/11, às ${hora}`,
    preferido,
  };
}

const livre: Link = {
  situacao: "livre",
  primeiroNome: "Maria",
  nomeEscritorio: "Escritório de exemplo",
  endereco: "Rua de exemplo, 10",
  horarios: [horario("08:00", false), horario("09:00", true), horario("10:00", true, "sex, 06/11")],
};

function problema(status: number, title: string) {
  return HttpResponse.json({ status, title }, { status });
}

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaDeAgendar token="t" />
    </QueryClientProvider>,
  );
}

describe("PaginaDeAgendar", () => {
  it("mostra os preferidos, ver todos, e marca por telefone", async () => {
    servidor.use(
      http.get(URL, () => HttpResponse.json(livre)),
      http.post(URL, async ({ request }) => {
        const corpo = (await request.json()) as { modalidade: string };
        return HttpResponse.json(
          { horario: horario("09:00", true), modalidade: corpo.modalidade },
          { status: 201 },
        );
      }),
    );
    montar();
    expect(await screen.findByText("Olá, Maria")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "08:00" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Ver todos os horários deste dia" }));
    expect(screen.getByRole("button", { name: "08:00" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "09:00" }));
    expect(screen.getByText("quinta-feira, 05/11, às 09:00")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /Prefiro por telefone/ }));
    expect(await screen.findByText("Atendimento marcado")).toBeTruthy();
    expect(screen.getByText("Vamos te ligar nesse horário.")).toBeTruthy();
  });

  it("horário ocupado avisa e recarrega a lista", async () => {
    let chamadas = 0;
    servidor.use(
      http.get(URL, () => {
        chamadas += 1;
        return HttpResponse.json(livre);
      }),
      http.post(URL, () => problema(409, "horario_ocupado")),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "09:00" }));
    fireEvent.click(screen.getByRole("button", { name: /Vou até o escritório/ }));
    expect(await screen.findByText(/acabou de ser marcado por outra pessoa/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "qui, 05/11" })).toBeTruthy();
    expect(chamadas).toBe(2);
  });

  it("link vencido (410) mostra que expirou e pede link novo", async () => {
    servidor.use(http.get(URL, () => problema(410, "expirado")));
    montar();
    expect(await screen.findByText("Este link expirou")).toBeTruthy();
    expect(screen.getByText(/envia um link novo/)).toBeTruthy();
  });

  it("link inválido (404) mostra que não é válido, sem horários", async () => {
    servidor.use(http.get(URL, () => problema(404, "link_invalido")));
    montar();
    expect(await screen.findByText("Este link não é válido")).toBeTruthy();
    expect(screen.queryByText("Escolha a hora")).toBeNull();
  });

  it("link usado mostra quando está marcado", async () => {
    servidor.use(
      http.get(URL, () =>
        HttpResponse.json({
          ...livre,
          situacao: "usado",
          horarios: [],
          marcadoPara: horario("14:00", true),
        }),
      ),
    );
    montar();
    expect(await screen.findByText("Seu atendimento já está marcado")).toBeTruthy();
    expect(screen.getByText(/Está marcado para quinta-feira, 05\/11, às 14:00/)).toBeTruthy();
  });

  it("agenda cheia diz o que fazer", async () => {
    servidor.use(http.get(URL, () => HttpResponse.json({ ...livre, horarios: [] })));
    montar();
    expect(await screen.findByText(/Nossa agenda está cheia/)).toBeTruthy();
  });
});
