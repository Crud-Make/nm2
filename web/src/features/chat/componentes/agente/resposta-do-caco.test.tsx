import { createRootRoute, createRouter, RouterContextProvider } from "@tanstack/react-router";
import { fireEvent, render as renderizar, screen } from "@testing-library/react";
import type { ReactElement, ReactNode } from "react";
import { expect, test } from "vitest";

import { Markdown } from "./markdown";
import { RespostaDoCaco } from "./resposta-do-caco";

const router = createRouter({ routeTree: createRootRoute() });
const ComRouter = ({ children }: { children: ReactNode }) => (
  <RouterContextProvider router={router}>{children}</RouterContextProvider>
);
const render = (tela: ReactElement) => renderizar(tela, { wrapper: ComRouter });

const CORPO = "O prazo é de **15 dias**.";
const FONTES =
  "\n\n**Fontes consultadas**" +
  "\n- espacos/a_b_c.md · tarefa 86adx58y4 ([abrir no NM](/tarefas?aberto=abc)) ([abrir no ClickUp](https://app.clickup.com/t/86adx58y4)) — https://drive.google.com/file/d/x_y_z/view" +
  "\n- b.pdf";

test("as fontes do fim vêm recolhidas e abrem com os links", () => {
  const { container } = render(<RespostaDoCaco texto={CORPO + FONTES} />);
  const caixa = container.querySelector("details");
  expect(caixa?.open).toBe(false);
  expect(caixa?.contains(screen.getByText("15 dias"))).toBe(false);

  fireEvent.click(screen.getByText("Fontes (2)"));
  expect(caixa?.open).toBe(true);
  expect(caixa?.textContent).toContain("espacos/a_b_c.md · tarefa 86adx58y4");
  expect(screen.getAllByRole("link").map((a) => a.getAttribute("href"))).toEqual([
    "/tarefas?aberto=abc",
    "https://app.clickup.com/t/86adx58y4",
    "https://drive.google.com/file/d/x_y_z/view",
  ]);
  expect(screen.getAllByRole("link").map((a) => a.getAttribute("target"))).toEqual([null, "_blank", "_blank"]);
});

test.each([
  ["sem fontes", CORPO],
  ["bloco que não está no fim", `${CORPO}${FONTES}\n\nMais texto.`],
])("%s: igual ao markdown de antes", (_, texto) => {
  const { container } = render(<RespostaDoCaco texto={texto} />);
  const antes = render(<Markdown texto={texto} />);
  expect(container.innerHTML).toBe(antes.container.innerHTML);
});

test("texto chegando aos pedaços: nenhum corte quebra nem perde o corpo", () => {
  const { container, rerender } = render(<RespostaDoCaco texto="" />);
  const inteiro = CORPO + FONTES;
  for (let n = CORPO.length; n <= inteiro.length; n++) {
    rerender(<RespostaDoCaco texto={inteiro.slice(0, n)} />);
    expect(container.textContent).toContain("O prazo é de 15 dias.");
  }
  rerender(<RespostaDoCaco texto={`${CORPO}${FONTES}\n-`} />);
  screen.getByText("Fontes (2)");
});
