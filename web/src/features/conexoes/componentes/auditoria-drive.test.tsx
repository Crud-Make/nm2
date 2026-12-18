import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDoAcervo } from "../mocks/acervo";
import { AuditoriaDePasta } from "./auditoria-drive";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function auditar() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <AuditoriaDePasta />
    </QueryClientProvider>,
  );
  fireEvent.change(screen.getByLabelText("Link da pasta do Drive"), {
    target: { value: "https://drive.google.com/drive/folders/pasta-exemplo" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Auditar" }));
}

describe("AuditoriaDePasta", () => {
  it("mostra os números, as subpastas e os problemas com o link do Drive", async () => {
    servidor.use(...criarHandlersDoAcervo());
    auditar();
    expect(await screen.findByText("Pasta de exemplo")).toBeTruthy();
    const indexados = screen.getByText("Indexados", { selector: "dt" }).parentElement;
    expect(indexados?.textContent).toContain("9");
    expect(screen.getByRole("table", { name: "Contagem por subpasta" })).toBeTruthy();
    const falha = screen.getByText("Subpasta B/exemplo-2.md").closest("li");
    expect(falha).not.toBeNull();
    if (falha === null) return;
    expect(within(falha).getByText("sem_texto")).toBeTruthy();
    const link = within(falha).getByRole("link", { name: "Abrir no Drive" });
    expect(link.getAttribute("href")).toBe("https://drive.google.com/file/d/ex2/view");
    expect(link.getAttribute("target")).toBe("_blank");
  });

  it("mostra o motivo do 404 perto do campo", async () => {
    servidor.use(
      http.get("*/v1/conexoes/drive/auditoria", () =>
        HttpResponse.json(
          {
            status: 404,
            title: "Não encontrada",
            detail: "Não achei essa pasta no Drive conectado.",
          },
          { status: 404 },
        ),
      ),
    );
    auditar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Não achei essa pasta no Drive conectado.",
    );
  });
});
