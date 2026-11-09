import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { CampoEmVigor } from "../../api/campos";
import type { Formulario } from "../../api/formularios";
import { LISTA, PESSOA, espaco, lista } from "../../teste/dados";
import { semTempo } from "../../teste/tempo";
import { apoio, consulta, visualizacoes } from "../../teste/visualizacao";
import { TelaDoClickNM } from "../tela-do-clicknm";
import { FormulariosDaLista } from "./formularios-da-lista";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

// exemplos com cara de exemplo, só para os testes
const FORM = "f0000000-0000-4000-8000-000000000001";
const CAMPO = "c2000000-0000-4000-8000-000000000001";

function formulario(extra?: Partial<Formulario>): Formulario {
  return {
    id: FORM,
    listaId: LISTA,
    nome: "Formulário exemplo",
    perguntas: [{ id: "p1", tipo: "texto_curto", titulo: "Assunto", obrigatoria: true, pagina: 0 }],
    config: {
      responsavelIds: [],
      respostasNaDescricao: true,
      textoBotao: "Enviar",
      mensagemFinal: "Recebemos sua resposta.",
      permitirReenviar: false,
    },
    token: "tok-antigo",
    publicado: false,
    criadoEm: "2026-11-07T12:00:00Z",
    atualizadoEm: "2026-11-07T12:00:00Z",
    ...extra,
  };
}

const etiqueta: CampoEmVigor = {
  id: CAMPO,
  nome: "Assuntos",
  tipo: "etiquetas",
  config: { opcoes: [{ id: CAMPO, nome: "Cível", cor: "#6b7280" }] },
  obrigatorio: false,
  dono: { tipo: "lista", id: LISTA },
  origem: "lista",
};

// guarda os formulários da lista e o que a tela mandou
function servidorDeFormularios(inicial: Formulario[]) {
  const estado = { itens: inicial, corpos: [] as { rota: string; corpo: unknown }[] };
  const gravar = (rota: string, corpo: unknown, novo: Formulario) => {
    estado.corpos.push({ rota, corpo });
    estado.itens = [novo, ...estado.itens.filter((f) => f.id !== novo.id)];
    return HttpResponse.json(novo);
  };
  const handlers: RequestHandler[] = [
    http.get("*/v1/clicknm/listas/:id/formularios", () =>
      HttpResponse.json({ itens: estado.itens }),
    ),
    http.post("*/v1/clicknm/listas/:id/formularios", async ({ request }) => {
      const corpo = (await request.json()) as Partial<Formulario> & { nome: string };
      return gravar("criar", corpo, formulario({ ...corpo, nome: corpo.nome }));
    }),
    http.post("*/v1/clicknm/formularios/:id/publicar", () =>
      gravar("publicar", null, formulario({ publicado: true })),
    ),
    http.post("*/v1/clicknm/formularios/:id/novo-token", () =>
      gravar("novo-token", null, formulario({ token: "tok-novo" })),
    ),
  ];
  return { estado, handlers };
}

function montar(handlers: RequestHandler[], campos: CampoEmVigor[] = []) {
  servidor.use(
    ...handlers,
    http.get("*/v1/clicknm/listas/:id/campos", () => HttpResponse.json({ itens: campos })),
    ...apoio,
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <FormulariosDaLista lista={lista(LISTA, "Entrada")} aoFechar={vi.fn()} />
    </QueryClientProvider>,
  );
}

function problema(status: number, title: string, detail: string) {
  return HttpResponse.json({ status, title, detail }, { status });
}

describe("FormulariosDaLista", () => {
  it("cria pelo template, despublicado, e abre o editor", async () => {
    const { estado, handlers } = servidorDeFormularios([]);
    montar(handlers);
    expect(await screen.findByText(/Nenhum formulário nesta lista/)).toBeTruthy();
    fireEvent.change(screen.getByRole("combobox", { name: "Começar por" }), {
      target: { value: "triagem" },
    });
    expect((screen.getByLabelText("Nome do formulário") as HTMLInputElement).value).toBe(
      "Triagem de demanda",
    );
    fireEvent.click(screen.getByRole("button", { name: "Criar formulário" }));
    expect(await screen.findByRole("button", { name: "Voltar aos formulários" })).toBeTruthy();
    const [criado] = estado.corpos;
    expect(criado?.rota).toBe("criar");
    expect(criado?.corpo).toMatchObject({
      nome: "Triagem de demanda",
      perguntas: expect.arrayContaining([
        expect.objectContaining({
          id: "qual_area",
          mostrarSe: { perguntaId: "area", igual: "Outra" },
        }),
      ]),
    });
    expect(screen.getByText(/Despublicado/)).toBeTruthy();
  });

  it("publica, copia o link e só gera link novo com confirmação", async () => {
    const { estado, handlers } = servidorDeFormularios([formulario()]);
    const writeText = vi.fn(() => Promise.resolve());
    Object.assign(navigator, { clipboard: { writeText } });
    montar(handlers);
    fireEvent.click(await screen.findByRole("button", { name: "Abrir Formulário exemplo" }));
    fireEvent.click(screen.getByRole("button", { name: "Publicar formulário" }));
    expect(await screen.findByRole("button", { name: "Despublicar formulário" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Copiar link" }));
    expect(await screen.findByRole("button", { name: "Link copiado" })).toBeTruthy();
    expect(writeText).toHaveBeenCalledWith(`${window.location.origin}/f/tok-antigo`);
    fireEvent.click(screen.getByRole("button", { name: "Gerar link novo" }));
    expect(estado.corpos.map((c) => c.rota)).toEqual(["publicar"]);
    fireEvent.click(screen.getByRole("button", { name: "Confirmar: gerar link novo" }));
    expect(await screen.findByText(`${window.location.origin}/f/tok-novo`)).toBeTruthy();
    expect(estado.corpos.map((c) => c.rota)).toEqual(["publicar", "novo-token"]);
  });
});

describe("Editor do formulário, aba Montar", () => {
  it("monta escolha, prioridade, campo e mostrarSe; o 422 cai na pergunta", async () => {
    const { handlers } = servidorDeFormularios([formulario()]);
    const corpos: unknown[] = [];
    const patch = http.patch("*/v1/clicknm/formularios/:id", async ({ request }) => {
      corpos.push(await request.json());
      return problema(422, "Destino inválido", "perguntas[1].destino");
    });
    montar([patch, ...handlers], [etiqueta]);
    fireEvent.click(await screen.findByRole("button", { name: "Abrir Formulário exemplo" }));
    const acrescentar = (tipo: string) => {
      fireEvent.change(screen.getByRole("combobox", { name: "Tipo da pergunta nova" }), {
        target: { value: tipo },
      });
      fireEvent.click(screen.getByRole("button", { name: "Acrescentar pergunta" }));
    };
    acrescentar("escolha_unica");
    acrescentar("varias_escolhas");
    acrescentar("texto_longo");
    const p2 = screen.getByRole("listitem", { name: "Pergunta 2" });
    fireEvent.change(within(p2).getByRole("combobox", { name: "Vai para" }), {
      target: { value: "prioridade" },
    });
    expect((within(p2).getByLabelText("Opção 1") as HTMLInputElement).value).toBe("Baixa");
    const p3 = screen.getByRole("listitem", { name: "Pergunta 3" });
    await within(p3).findByRole("option", { name: "Campo: Assuntos" });
    fireEvent.change(within(p3).getByRole("combobox", { name: "Vai para" }), {
      target: { value: `campo:${CAMPO}` },
    });
    const p4 = screen.getByRole("listitem", { name: "Pergunta 4" });
    fireEvent.change(within(p4).getByRole("combobox", { name: "Mostrar só se" }), {
      target: { value: "p2" },
    });
    fireEvent.change(within(p4).getByRole("combobox", { name: "for igual a" }), {
      target: { value: "Urgente" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar formulário" }));
    expect(await within(p2).findByText("Destino inválido")).toBeTruthy();
    expect(corpos[0]).toMatchObject({
      perguntas: [
        { id: "p1" },
        { id: "p2", destino: "prioridade", opcoes: ["Baixa", "Média", "Alta", "Urgente"] },
        { id: "p3", destino: `campo:${CAMPO}`, opcoes: ["Cível"] },
        { id: "p4", tipo: "texto_longo", mostrarSe: { perguntaId: "p2", igual: "Urgente" } },
      ],
    });
  });

  it("o nome da tarefa vai para uma pergunta só, sempre obrigatória", async () => {
    const { handlers } = servidorDeFormularios([
      formulario({
        perguntas: [
          { id: "p1", tipo: "texto_curto", titulo: "Assunto", obrigatoria: false, pagina: 0 },
          { id: "p2", tipo: "texto_curto", titulo: "Cliente", obrigatoria: false, pagina: 0 },
        ],
      }),
    ]);
    montar(handlers);
    fireEvent.click(await screen.findByRole("button", { name: "Abrir Formulário exemplo" }));
    const p1 = screen.getByRole("listitem", { name: "Pergunta 1" });
    fireEvent.change(within(p1).getByRole("combobox", { name: "Vai para" }), {
      target: { value: "nome" },
    });
    expect(
      (within(p1).getByRole("checkbox", { name: /Obrigatória/ }) as HTMLInputElement).checked,
    ).toBe(true);
    const p2 = screen.getByRole("listitem", { name: "Pergunta 2" });
    const destinos = within(p2).getByRole("combobox", { name: "Vai para" });
    expect(within(destinos).queryByRole("option", { name: "Nome da tarefa" })).toBeNull();
  });
});

describe("Editor do formulário, Configurar e Pré-visualizar", () => {
  it("grava responsável e status; o 422 da config aparece no campo", async () => {
    const { handlers } = servidorDeFormularios([formulario()]);
    const corpos: unknown[] = [];
    const patch = http.patch("*/v1/clicknm/formularios/:id", async ({ request }) => {
      corpos.push(await request.json());
      return problema(422, "Status de outra lista", "config.statusId");
    });
    montar([patch, ...handlers]);
    fireEvent.click(await screen.findByRole("button", { name: "Abrir Formulário exemplo" }));
    fireEvent.click(screen.getByRole("tab", { name: "Configurar" }));
    fireEvent.click(await screen.findByRole("checkbox", { name: "Pessoa exemplo" }));
    const status = await screen.findByRole("combobox", { name: /^Status/ });
    await within(status).findByRole("option", { name: "Em andamento" });
    const andamento = within(status).getByRole("option", {
      name: "Em andamento",
    }) as HTMLOptionElement;
    fireEvent.change(status, { target: { value: andamento.value } });
    fireEvent.click(screen.getByRole("checkbox", { name: /enviar outra resposta/ }));
    fireEvent.click(screen.getByRole("button", { name: "Salvar formulário" }));
    expect(await screen.findByText("Status de outra lista")).toBeTruthy();
    expect(corpos[0]).toMatchObject({
      config: { responsavelIds: [PESSOA], statusId: andamento.value, permitirReenviar: true },
    });
  });

  it("a prévia confere a obrigatória e mostra a mensagem final", async () => {
    const { handlers } = servidorDeFormularios([formulario()]);
    montar(handlers);
    fireEvent.click(await screen.findByRole("button", { name: "Abrir Formulário exemplo" }));
    fireEvent.click(screen.getByRole("tab", { name: "Pré-visualizar" }));
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText("Responda esta pergunta.")).toBeTruthy();
    fireEvent.change(screen.getByLabelText(/^Assunto/), { target: { value: "Teste" } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText("Recebemos sua resposta.")).toBeTruthy();
  });
});

describe("Botão Formulários na lista", () => {
  function montarTela(podeConfigurar: boolean) {
    const { handlers } = servidorDeFormularios([formulario()]);
    servidor.use(
      ...handlers,
      ...semTempo,
      ...apoio,
      visualizacoes(),
      consulta([]),
      http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] })),
    );
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <TelaDoClickNM
          aberto={{ tipo: "lista", id: LISTA }}
          visId={undefined}
          tarefaId={undefined}
          podeConfigurar={podeConfigurar}
          linkDe={() => ""}
          aoAbrir={vi.fn()}
          aoTrocarVis={vi.fn()}
          aoAbrirTarefa={vi.fn()}
          aoIrParaTarefa={vi.fn()}
        />
      </QueryClientProvider>,
    );
  }

  it("o gestor abre os formulários da lista", async () => {
    montarTela(true);
    fireEvent.click(await screen.findByRole("button", { name: "Formulários" }));
    expect(await screen.findByRole("heading", { name: "Formulários de Entrada" })).toBeTruthy();
    expect(await screen.findByText("Formulário exemplo")).toBeTruthy();
  });

  it("o atendente não vê o botão", async () => {
    montarTela(false);
    expect(await screen.findByRole("heading", { name: "Entrada" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Formulários" })).toBeNull();
  });
});
