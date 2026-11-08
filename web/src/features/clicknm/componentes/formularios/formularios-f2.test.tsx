import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Formulario } from "../../api/formularios";
import { LISTA, lista } from "../../teste/dados";
import { apoio } from "../../teste/visualizacao";
import { FormulariosDaLista } from "./formularios-da-lista";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// exemplos com cara de exemplo, só para os testes
const FORM = "f0000000-0000-4000-8000-000000000002";

function formulario(extra?: Partial<Formulario>): Formulario {
  return {
    id: FORM,
    listaId: LISTA,
    nome: "Formulário exemplo",
    perguntas: [
      { id: "p1", tipo: "texto_curto", titulo: "Assunto", obrigatoria: true, pagina: 0 },
      { id: "p2", tipo: "texto_curto", titulo: "Detalhe", obrigatoria: false, pagina: 0 },
    ],
    config: {
      responsavelIds: [],
      respostasNaDescricao: true,
      textoBotao: "Enviar",
      mensagemFinal: "Recebemos sua resposta.",
      permitirReenviar: false,
    },
    token: "tok-exemplo",
    publicado: true,
    criadoEm: "2026-11-08T12:00:00Z",
    atualizadoEm: "2026-11-08T12:00:00Z",
    ...extra,
  };
}

// o servidor guarda o formulário e registra cada escrita (rota e corpo)
function montar(inicial: Formulario) {
  const estado = { atual: inicial, escritas: [] as { rota: string; corpo: unknown }[] };
  const devolver = (rota: string, corpo: unknown, novo: Formulario) => {
    estado.escritas.push({ rota, corpo });
    estado.atual = novo;
    return HttpResponse.json(novo);
  };
  const config = () => estado.atual.config;
  servidor.use(
    http.get("*/v1/clicknm/listas/:id/formularios", () =>
      HttpResponse.json({ itens: [estado.atual] }),
    ),
    http.patch("*/v1/clicknm/formularios/:id", async ({ request }) => {
      const corpo = (await request.json()) as Partial<Formulario>;
      return devolver("editar", corpo, { ...estado.atual, ...corpo });
    }),
    http.post("*/v1/clicknm/formularios/:id/capa", async ({ request }) => {
      const corpo = await request.text();
      const capa = { ...config().capa, temImagem: true };
      return devolver("subir", corpo, { ...estado.atual, config: { ...config(), capa } });
    }),
    http.delete("*/v1/clicknm/formularios/:id/capa", () => {
      const capa = { ...config().capa, temImagem: false };
      return devolver("apagar", null, { ...estado.atual, config: { ...config(), capa } });
    }),
    ...apoio,
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <FormulariosDaLista lista={lista(LISTA, "Entrada")} aoFechar={vi.fn()} />
    </QueryClientProvider>,
  );
  return estado;
}

async function abrir() {
  fireEvent.click(await screen.findByRole("button", { name: "Abrir Formulário exemplo" }));
}

describe("Editor F2, aba Montar", () => {
  it("põe pergunta na página 2, acrescenta Pessoas com várias e grava em ordem", async () => {
    const estado = montar(formulario());
    await abrir();
    const p1 = screen.getByRole("listitem", { name: "Pergunta 1" });
    fireEvent.change(within(p1).getByRole("combobox", { name: "Página da pergunta 1" }), {
      target: { value: "1" },
    });
    expect(screen.getByRole("heading", { name: "Página 2" })).toBeTruthy();
    fireEvent.change(screen.getByRole("combobox", { name: "Tipo da pergunta nova" }), {
      target: { value: "pessoas" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Acrescentar pergunta" }));
    const p3 = screen.getByRole("listitem", { name: "Pergunta 3" });
    fireEvent.click(within(p3).getByRole("checkbox", { name: /várias pessoas/ }));
    // subir a primeira da página 2 leva para a página 1
    fireEvent.click(
      within(screen.getByRole("listitem", { name: "Pergunta 2" })).getByText("Subir"),
    );
    fireEvent.click(screen.getByRole("button", { name: "Salvar formulário" }));
    await screen.findByRole("button", { name: "Salvo" });
    expect(estado.escritas[0]?.corpo).toMatchObject({
      perguntas: [
        { id: "p2", pagina: 0 },
        { id: "p1", pagina: 0 },
        { id: "p3", tipo: "pessoas", varias: true, pagina: 1 },
      ],
    });
  });
});

describe("Editor F2, aba Configurar", () => {
  it("sobe, troca e apaga a capa na hora; título, tema e toggles vão no salvar", async () => {
    const estado = montar(formulario());
    await abrir();
    fireEvent.click(screen.getByRole("tab", { name: "Configurar" }));
    const imagem = new File(["png"], "capa.png", { type: "image/png" });
    fireEvent.change(screen.getByLabelText("Imagem da capa"), { target: { files: [imagem] } });
    expect(await screen.findByRole("button", { name: "Trocar imagem" })).toBeTruthy();
    expect(screen.getByRole("img", { name: "Imagem da capa" }).getAttribute("src")).toContain(
      "/v1/publico/formulario/tok-exemplo/capa",
    );
    fireEvent.click(screen.getByRole("button", { name: "Apagar imagem" }));
    expect(await screen.findByRole("button", { name: "Subir imagem" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Salvo" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Título da capa"), {
      target: { value: "Capa exemplo" },
    });
    fireEvent.change(screen.getByLabelText(/Cor do botão/), { target: { value: "#123456" } });
    fireEvent.click(screen.getByRole("checkbox", { name: /captcha/ }));
    fireEvent.click(screen.getByRole("checkbox", { name: /Feito com NM/ }));
    fireEvent.click(screen.getByRole("button", { name: "Salvar formulário" }));
    await screen.findByRole("button", { name: "Salvo" });
    expect(estado.escritas.map((e) => e.rota)).toEqual(["subir", "apagar", "editar"]);
    expect(estado.escritas[0]?.corpo).toContain('name="arquivo"');
    const config = (estado.escritas[2]?.corpo as Formulario | undefined)?.config;
    expect(config).toMatchObject({
      capa: { titulo: "Capa exemplo" },
      tema: { corPrimaria: "#123456" },
      captchaLigado: true,
      escondeMarca: true,
    });
    expect(config?.capa).not.toHaveProperty("temImagem");
  });

  it("a prévia mostra a equipe na pergunta de pessoas", async () => {
    montar(
      formulario({
        perguntas: [
          { id: "p1", tipo: "pessoas", titulo: "Quem atende", obrigatoria: true, pagina: 0 },
        ],
      }),
    );
    await abrir();
    fireEvent.click(screen.getByRole("tab", { name: "Pré-visualizar" }));
    expect(await screen.findByRole("radio", { name: "Pessoa exemplo" })).toBeTruthy();
  });
});
