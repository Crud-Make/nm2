import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { SeloDeCliente, SeloDeParada } from "./selo-de-parada";

const AGORA = new Date("2026-10-25T12:00:00Z");

describe("SeloDeParada", () => {
  it("em risco fica âmbar com o tempo parado", () => {
    render(
      <SeloDeParada
        agora={AGORA}
        parada={{
          faixa: "em_risco",
          desde: "2026-10-24T06:00:00Z",
          vez: "escritorio",
          motivo: "silencio",
        }}
      />,
    );
    const selo = screen.getByText("Sem resposta há 30 h");
    expect(selo.className).toContain("text-atencao");
    expect(selo.getAttribute("datetime")).toBe("2026-10-24T06:00:00Z");
  });

  it("crítica fica vermelha", () => {
    render(
      <SeloDeParada
        agora={AGORA}
        parada={{
          faixa: "critica",
          desde: "2026-10-20T12:00:00Z",
          vez: "cliente",
          motivo: "silencio",
        }}
      />,
    );
    expect(screen.getByText("Cliente parado há 5 dias").className).toContain(
      "text-destructive",
    );
  });
});

describe("SeloDeCliente", () => {
  it("mostra Cliente", () => {
    render(<SeloDeCliente />);
    expect(screen.getByText("Cliente").tagName).toBe("SPAN");
  });
});
