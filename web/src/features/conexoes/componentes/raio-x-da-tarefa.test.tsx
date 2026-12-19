import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaValidacao } from "../mocks/validacao";
import { RaioXDaTarefa } from "./raio-x-da-tarefa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function conferir(id: string) {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RaioXDaTarefa />
    </QueryClientProvider>,
  );
  fireEvent.change(screen.getByLabelText("ID da tarefa no ClickUp"), { target: { value: id } });
  fireEvent.click(screen.getByRole("button", { name: "Conferir" }));
}

describe("RaioXDaTarefa", () => {
  it("mostra a tarefa no NM, os trechos, as menções e os problemas", async () => {
    servidor.use(...criarHandlersDaValidacao());
    conferir("86exemplo1");
    const trechos = await screen.findByRole("table", { name: "Trechos da tarefa" });
    const linhas = within(trechos).getAllByRole("row");
    expect(linhas).toHaveLength(3);
    expect(linhas[1]?.textContent).toContain("1.480");
    expect(linhas[2]?.textContent).toContain("ID: 86exemplo2");
    expect(screen.getByText("Tarefa no NM").nextElementSibling?.textContent).toContain(
      "Tarefa de exemplo 1",
    );
    const link = screen.getByRole("link", { name: "Abrir tarefa" });
    expect(link.getAttribute("href")).toBe("/tarefas?aberto=0199a1f0-0000-7000-8000-0000000000c1");
    expect(screen.getByText("Fontes", { selector: "dt" }).nextElementSibling?.textContent).toBe(
      "1",
    );
    const mencoes = screen.getByRole("list", { name: "Menções" });
    expect(within(mencoes).getByText("tarefa 86exemplo5")).toBeTruthy();
    const problemas = screen.getByRole("table", { name: "Problemas da tarefa" });
    expect(within(problemas).getByText("Trecho com ID de outra tarefa")).toBeTruthy();
  });

  it("ID sem trecho no acervo mostra o vazio e a tarefa não importada", async () => {
    servidor.use(...criarHandlersDaValidacao());
    conferir("86semnada1");
    expect(await screen.findByText("Nenhum trecho com este ID no acervo.")).toBeTruthy();
    expect(screen.getByText("Tarefa não importada do ClickUp")).toBeTruthy();
    expect(screen.queryByRole("table")).toBeNull();
    expect(screen.queryByRole("link")).toBeNull();
  });

  it("ID fora do padrão do ClickUp não chama a API", async () => {
    let chamadas = 0;
    servidor.use(
      http.get("*/v1/conhecimento/tarefas/:tarefa", () => {
        chamadas += 1;
        return HttpResponse.json({});
      }),
    );
    conferir("86ADX-58Y4");
    expect((await screen.findByRole("alert")).textContent).toContain(
      "7 a 12 letras minúsculas ou números",
    );
    expect(screen.getByLabelText("ID da tarefa no ClickUp").getAttribute("aria-invalid")).toBe(
      "true",
    );
    expect(chamadas).toBe(0);
  });

  it("403 vira Só administrador", async () => {
    servidor.use(
      http.get("*/v1/conhecimento/tarefas/:tarefa", () =>
        HttpResponse.json({ status: 403, title: "proibido" }, { status: 403 }),
      ),
    );
    conferir("86exemplo1");
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Só administrador pode conferir o acervo.",
    );
  });
});
