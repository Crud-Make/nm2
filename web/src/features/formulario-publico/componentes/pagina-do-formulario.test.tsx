import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { FormularioPublico } from "../api/formulario";
import { PaginaDoFormulario } from "./pagina-do-formulario";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.unstubAllGlobals();
});
afterAll(() => servidor.close());

const URL = "*/v1/publico/formulario/:token";

const formulario: FormularioPublico = {
  nome: "Pedido de exemplo",
  descricao: "Descrição de exemplo",
  textoBotao: "Enviar pedido",
  perguntas: [
    { id: "aviso", tipo: "informacao", titulo: "<b>Leia antes</b>", obrigatoria: false },
    { id: "nome", tipo: "texto_curto", titulo: "Seu nome", obrigatoria: true },
    {
      id: "tipo",
      tipo: "escolha_unica",
      titulo: "Tipo",
      obrigatoria: true,
      opcoes: ["Contrato", "Outro"],
    },
    {
      id: "qual",
      tipo: "texto_longo",
      titulo: "Qual?",
      obrigatoria: true,
      mostrarSe: { perguntaId: "tipo", igual: "Outro" },
    },
  ],
};

function problema(status: number, title: string, detail?: string) {
  return HttpResponse.json({ status, title, detail }, { status });
}

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaDoFormulario token="tk" />
    </QueryClientProvider>,
  );
}

async function preencherNome() {
  fireEvent.change(await screen.findByLabelText(/Seu nome/), { target: { value: "Ana" } });
  fireEvent.click(screen.getByRole("radio", { name: "Contrato" }));
}

describe("PaginaDoFormulario", () => {
  it("mostra a pergunta só pelo mostrarSe, texto como texto, e envia o visível", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.get(URL, () => HttpResponse.json(formulario)),
      http.post(URL, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(
          { mensagemFinal: "Recebemos seu pedido.", permitirReenviar: true },
          { status: 201 },
        );
      }),
    );
    montar();
    expect(await screen.findByText("<b>Leia antes</b>")).toBeTruthy();
    expect(screen.queryByLabelText(/Qual\?/)).toBeNull();
    fireEvent.click(screen.getByRole("radio", { name: "Outro" }));
    fireEvent.change(screen.getByLabelText(/Qual\?/), { target: { value: "sobra" } });
    await preencherNome();
    expect(screen.queryByLabelText(/Qual\?/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    expect(await screen.findByText("Recebemos seu pedido.")).toBeTruthy();
    expect(corpos).toEqual([
      {
        respostas: [
          { perguntaId: "nome", valor: "Ana" },
          { perguntaId: "tipo", valor: "Contrato" },
        ],
      },
    ]);
    fireEvent.click(screen.getByRole("button", { name: "Enviar outra resposta" }));
    expect((screen.getByLabelText(/Seu nome/) as HTMLInputElement).value).toBe("");
  });
});

describe("PaginaDoFormulario, erros e isca", () => {
  it("exige a obrigatória visível antes de enviar", async () => {
    servidor.use(http.get(URL, () => HttpResponse.json(formulario)));
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Enviar pedido" }));
    expect(await screen.findByText("Responda esta pergunta.")).toBeTruthy();
    expect(screen.getByLabelText(/Seu nome/).getAttribute("aria-invalid")).toBe("true");
  });

  it("o 422 aparece na pergunta do id", async () => {
    servidor.use(
      http.get(URL, () => HttpResponse.json(formulario)),
      http.post(URL, () => problema(422, "Opção inválida", "tipo")),
    );
    montar();
    await preencherNome();
    fireEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    const grupo = screen.getByRole("group", { name: /Tipo/ });
    expect(await within(grupo).findByText("Opção inválida")).toBeTruthy();
  });

  it("o 429 do envio pede para tentar mais tarde", async () => {
    servidor.use(
      http.get(URL, () => HttpResponse.json(formulario)),
      http.post(URL, () => problema(429, "muitas tentativas")),
    );
    montar();
    await preencherNome();
    fireEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    expect(await screen.findByText("Muitos envios, tente mais tarde")).toBeTruthy();
  });

  it("404 é formulário indisponível", async () => {
    servidor.use(http.get(URL, () => problema(404, "nao encontrado")));
    montar();
    expect(await screen.findByText("Formulário indisponível")).toBeTruthy();
  });

  it("a isca fica fora da tela e do Tab, e vai no corpo se um robô preencher", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.get(URL, () => HttpResponse.json(formulario)),
      http.post(URL, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ mensagemFinal: "ok", permitirReenviar: false }, { status: 201 });
      }),
    );
    montar();
    await preencherNome();
    const isca = document.getElementById("website") as HTMLInputElement;
    expect(isca.tabIndex).toBe(-1);
    expect(isca.closest("[aria-hidden]")?.className).toContain("-left-[10000px]");
    fireEvent.change(isca, { target: { value: "spam" } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    expect(await screen.findByText("ok")).toBeTruthy();
    expect(corpos).toEqual([expect.objectContaining({ website: "spam" })]);
    expect(screen.queryByRole("button", { name: "Enviar outra resposta" })).toBeNull();
  });

  it("com redirecionamento vai para o endereço", async () => {
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, assign });
    servidor.use(
      http.get(URL, () => HttpResponse.json(formulario)),
      http.post(URL, () =>
        HttpResponse.json(
          {
            mensagemFinal: "x",
            redirecionarPara: "https://exemplo.com/obrigado",
            permitirReenviar: false,
          },
          { status: 201 },
        ),
      ),
    );
    montar();
    await preencherNome();
    fireEvent.click(screen.getByRole("button", { name: "Enviar pedido" }));
    expect(await screen.findByText(/Abrindo a próxima página/)).toBeTruthy();
    expect(assign).toHaveBeenCalledWith("https://exemplo.com/obrigado");
  });
});
