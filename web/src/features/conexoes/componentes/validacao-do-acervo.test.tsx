import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaValidacao, validacaoDeExemplo } from "../mocks/validacao";
import { ValidacaoDoAcervo } from "./validacao-do-acervo";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function validar(arquivo = "") {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ValidacaoDoAcervo />
    </QueryClientProvider>,
  );
  fireEvent.change(screen.getByLabelText("Arquivo (parte do nome)"), {
    target: { value: arquivo },
  });
  fireEvent.click(screen.getByRole("button", { name: "Validar acervo" }));
}

// o número que aparece abaixo do rótulo
const numero = (rotulo: string) =>
  screen.getByText(rotulo, { selector: "dt" }).nextElementSibling?.textContent;

function guardarBuscas(resposta: () => Response) {
  const buscas: string[] = [];
  servidor.use(
    http.get("*/v1/conhecimento/validacao", ({ request }) => {
      buscas.push(new URL(request.url).search);
      return resposta();
    }),
  );
  return buscas;
}

describe("ValidacaoDoAcervo", () => {
  it("mostra os números e os problemas com os rótulos de cada tipo", async () => {
    servidor.use(...criarHandlersDaValidacao());
    validar();
    expect(await screen.findByText("Fontes conferidas", { selector: "dt" })).toBeTruthy();
    expect(numero("Fontes conferidas")).toBe("3");
    expect(numero("Fontes sem problema")).toBe("1");
    expect(numero("Fontes puladas")).toBe("1");
    expect(numero("Trechos")).toBe("42");
    expect(numero("Trechos com tarefa")).toBe("37");
    const porTipo = screen.getByRole("list", { name: "Problemas por tipo" });
    const linha = (rotulo: string) => within(porTipo).getByText(rotulo).closest("li")?.textContent;
    expect(linha("Trecho com ID de outra tarefa")).toBe("Trecho com ID de outra tarefa2");
    expect(linha("Título diferente da tarefa importada do ClickUp")).toContain("1");
    expect(linha("Conteúdo repetido em outra fonte")).toContain("1");
    expect(linha("Aguardando novo corte")).toBe("Aguardando novo corte · aviso1");
    expect(screen.queryByText(/Validação parcial/)).toBeNull();
  });

  it("mostra exemplos, fontes com problema, duplicidades e títulos", async () => {
    servidor.use(...criarHandlersDaValidacao());
    validar();
    const exemplos = await screen.findByRole("table", { name: "Exemplos de problemas" });
    expect(within(exemplos).getByText("86exemplo2")).toBeTruthy();
    expect(
      within(exemplos).getByText(
        "Esperado: Tarefa de exemplo 3 · No trecho: Tarefa de exemplo três",
      ),
    ).toBeTruthy();
    expect(within(exemplos).getByText("Também em: Drive · exemplo-1.md")).toBeTruthy();
    const fontes = screen.getByRole("table", { name: "Fontes com problema" });
    expect(within(fontes).queryByText("Drive · exemplo-2.md")).toBeNull();
    expect(
      within(fontes).getByText("Conteúdo repetido em outra fonte: 1 · Aguardando novo corte: 1"),
    ).toBeTruthy();
    expect(numero("Tarefas em várias fontes")).toBe("1");
    expect(numero("Trechos repetidos")).toBe("1");
    const duplicidade = screen.getByRole("list", { name: "Exemplos de duplicidade" });
    expect(within(duplicidade).getByText("2 trechos")).toBeTruthy();
    expect(numero("Conferidos")).toBe("13");
    expect(numero("Diferentes")).toBe("1");
    expect(numero("Sem tarefa no NM")).toBe("2");
    for (const titulo of ["Duplicidades entre fontes", "Títulos conferidos com o ClickUp"])
      expect(screen.getByRole("heading", { name: `${titulo} · todo o acervo` })).toBeTruthy();
  });
});

describe("ValidacaoDoAcervo: consulta, erros e vazio", () => {
  it("manda o arquivo na consulta e avisa quando a validação é parcial", async () => {
    const buscas = guardarBuscas(() => HttpResponse.json({ ...validacaoDeExemplo, parcial: true }));
    validar("exemplo-1");
    expect((await screen.findByRole("alert")).textContent).toContain("Validação parcial");
    expect(buscas).toEqual(["?arquivo=exemplo-1"]);
  });

  it("sem arquivo não manda o parâmetro; erro mostra o detail do Problema", async () => {
    const buscas = guardarBuscas(() =>
      HttpResponse.json(
        { status: 429, title: "Muitas tentativas", detail: "Espere um minuto e valide de novo." },
        { status: 429 },
      ),
    );
    validar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Espere um minuto e valide de novo.",
    );
    expect(buscas).toEqual([""]);
  });

  it("403 vira Só administrador", async () => {
    guardarBuscas(() => HttpResponse.json({ status: 403, title: "proibido" }, { status: 403 }));
    validar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Só administrador pode conferir o acervo.",
    );
  });

  it("nenhuma fonte com o nome informado", async () => {
    guardarBuscas(() =>
      HttpResponse.json({
        ...validacaoDeExemplo,
        fontesConferidas: 0,
        fontesOk: 0,
        fontesPuladas: 0,
        fontes: [],
        exemplos: [],
        problemas: {},
      }),
    );
    validar("nada");
    expect(await screen.findByText("Nenhuma fonte com “nada” no nome.")).toBeTruthy();
  });
});
