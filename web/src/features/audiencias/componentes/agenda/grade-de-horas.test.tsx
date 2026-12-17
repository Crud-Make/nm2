import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { AudienciaDaLista } from "../../rotulos";
import { audienciaDeExemplo, handlersBasicos } from "../../teste/dados";
import { dispor } from "./disposicao";
import { GradeDeHoras } from "./grade-de-horas";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// 10:00 em Brasília = 13:00Z
const dez: AudienciaDaLista = {
  ...audienciaDeExemplo,
  id: "a-10",
  titulo: "Instrução das dez",
  dataHora: "2026-12-17T13:00:00Z",
  dataHoraFim: "2026-12-17T14:00:00Z",
};
const sobreposta: AudienciaDaLista = {
  ...audienciaDeExemplo,
  id: "a-1030",
  titulo: "Conciliação das dez e meia",
  dataHora: "2026-12-17T13:30:00Z",
  dataHoraFim: "2026-12-17T14:30:00Z",
};

function montar(itens: AudienciaDaLista[], aoNovaEm = vi.fn()) {
  servidor.use(...handlersBasicos(itens));
  render(
    <QueryClientProvider client={new QueryClient()}>
      <GradeDeHoras
        segunda="2026-12-14"
        hoje="2026-12-17"
        itens={itens}
        aoAbrir={vi.fn()}
        aoNovaEm={aoNovaEm}
      />
    </QueryClientProvider>,
  );
  return aoNovaEm;
}

describe("GradeDeHoras (spec 081, item 2)", () => {
  it("cartão de 10:00–11:00 ocupa só uma hora e 11:00 continua clicável", () => {
    const aoNovaEm = montar([dez]);
    const bloco = screen.getAllByTestId("bloco-da-agenda")[0];
    expect(bloco?.style.top).toBe(`${3 * 64 + 1}px`);
    expect(bloco?.style.height).toBe(`${64 - 2}px`);
    expect(screen.getByRole("button", { name: /10:00–11:00 Instrução das dez/ })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /17 de dez.* às 11:00/ }));
    expect(aoNovaEm).toHaveBeenCalledWith("2026-12-17T11:00");
  });

  it("duas audiências que se cruzam ficam lado a lado", () => {
    montar([dez, sobreposta]);
    const [a, b] = screen.getAllByTestId("bloco-da-agenda");
    expect(a?.style.width).toBe("50%");
    expect(b?.style.width).toBe("50%");
    expect(a?.style.left).toBe("0%");
    expect(b?.style.left).toBe("50%");
  });

  it("sem término, reserva uma hora; meia hora mostra só a faixa e o título", () => {
    const meia = { ...dez, id: "m", dataHoraFim: "2026-12-17T13:30:00Z" };
    const sem = { ...dez, id: "s", dataHora: "2026-12-17T17:00:00Z", dataHoraFim: undefined };
    const d = dispor([meia, sem]);
    expect(d.every((x) => x.colunas === 1)).toBe(true);
    montar([meia, sem]);
    expect(screen.getByRole("button", { name: /10:00–10:30/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: /14:00–15:00/ })).toBeTruthy();
  });
});
