import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ArtigoLegislacao } from "../api/legislacao";
import type { Minuta } from "../api/minutas";
import { SobreAGeracao } from "../editor/componentes/sobre-a-geracao";
import { DetalheDaGeracao } from "./detalhe-da-geracao";
import { PedirMinuta } from "./pedir-minuta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const MINUTA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11";
const DOCX = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c30";
const vazio = { itens: [] };

const ART_186: ArtigoLegislacao = {
  norma: "CC",
  numero: "Art. 186",
  texto:
    "Aquele que, por ação ou omissão voluntária, violar direito e causar dano a outrem.",
};
const ART_927: ArtigoLegislacao = {
  norma: "CC",
  numero: "Art. 927",
  texto: "Fica obrigado a repará-lo.",
};

const NORMA = {
  id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c40",
  apelido: "CC",
  nomeOficial: "Código Civil",
  artigos: 2046,
  carregadaEm: "2026-11-01T10:00:00Z",
};

const DOCX_MODELO = {
  id: DOCX,
  nome: "Inicial (exemplo .docx)",
  arquivo: {
    id: DOCX,
    tipo: "modelo",
    nomeArquivo: "inicial.docx",
    mime: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    tamanho: 1000,
    estado: "pronto",
    criadoEm: "2026-11-05T13:00:00Z",
  },
  criadoEm: "2026-11-05T13:00:00Z",
};

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: MINUTA,
    contatoId: CONTATO,
    titulo: "Inicial",
    instrucao: "",
    documentoIds: [],
    estado: "pronta",
    modo: "minuta",
    versaoAtual: 1,
    criadaEm: "2026-11-05T13:05:00Z",
    atualizadaEm: "2026-11-05T13:06:00Z",
    ...parcial,
  };
}

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

// serve a caixa inteira; guarda as buscas e o corpo do POST
function servir(
  opcoes: { busca?: () => Response; pedido?: () => Response } = {},
) {
  const capturado: {
    corpo: Record<string, unknown>;
    buscas: URLSearchParams[];
  } = {
    corpo: {},
    buscas: [],
  };
  servidor.use(
    http.get("*/v1/contatos/:id/documentos-minuta", () =>
      HttpResponse.json(vazio),
    ),
    http.get("*/v1/legislacao/normas", () =>
      HttpResponse.json({ itens: [NORMA] }),
    ),
    http.get("*/v1/legislacao/busca", ({ request }) => {
      capturado.buscas.push(new URL(request.url).searchParams);
      return (
        opcoes.busca?.() ?? HttpResponse.json({ itens: [ART_186, ART_927] })
      );
    }),
    http.get("*/v1/modelos-peca", () =>
      HttpResponse.json({ itens: [DOCX_MODELO] }),
    ),
    http.get("*/v1/perfis-escrita", () => HttpResponse.json(vazio)),
    http.get("*/v1/minutas/:id", () =>
      HttpResponse.json(minuta({ estado: "gerando" })),
    ),
    http.post("*/v1/minutas", async ({ request }) => {
      const recebido = await request.json();
      if (typeof recebido === "object" && recebido !== null)
        capturado.corpo = { ...recebido };
      return (
        opcoes.pedido?.() ??
        HttpResponse.json(minuta({ estado: "gerando" }), { status: 202 })
      );
    }),
  );
  montar(<PedirMinuta contatoId={CONTATO} aoAbrir={() => {}} />);
  return capturado;
}

const buscar = async (texto: string) =>
  fireEvent.change(await screen.findByLabelText("Buscar artigos"), {
    target: { value: texto },
  });

async function porNoContexto(nome: string) {
  fireEvent.click(
    await screen.findByRole("button", { name: `Pôr ${nome} no contexto` }),
  );
}

async function irAoModelo() {
  fireEvent.click(
    await screen.findByRole("button", { name: "Seguir para o modelo" }),
  );
  fireEvent.change(screen.getByLabelText("Título"), {
    target: { value: "Inicial" },
  });
  await screen.findByRole("option", { name: "Inicial (exemplo .docx)" });
}

function gerar(nome = "Gerar minuta") {
  fireEvent.click(screen.getByRole("button", { name: nome }));
  fireEvent.click(screen.getByRole("button", { name: "Gerar sem documentos" }));
}

describe("Legislação na caixa de pedir", () => {
  it("busca com a norma, mostra o texto, põe e tira do contexto e manda os artigos", async () => {
    const capturado = servir();
    await screen.findByRole("option", { name: "CC · Código Civil" });
    fireEvent.change(screen.getByLabelText("Norma"), {
      target: { value: "CC" },
    });
    await buscar("dano moral");
    expect(await screen.findByText(ART_186.texto)).toBeTruthy();
    expect(capturado.buscas).toHaveLength(1);
    expect(capturado.buscas[0]?.get("q")).toBe("dano moral");
    expect(capturado.buscas[0]?.get("norma")).toBe("CC");
    await porNoContexto("CC Art. 186");
    await porNoContexto("CC Art. 927");
    expect(
      screen.getByRole("button", { name: "CC Art. 186 já está no contexto" }),
    ).toHaveProperty("disabled", true);
    const noContexto = screen.getByRole("list", {
      name: "Artigos no contexto",
    });
    expect(within(noContexto).getAllByRole("listitem")).toHaveLength(2);
    fireEvent.click(
      screen.getByRole("button", { name: "Tirar CC Art. 927 do contexto" }),
    );
    expect(within(noContexto).getAllByRole("listitem")).toHaveLength(1);
    await irAoModelo();
    gerar();
    await waitFor(() =>
      expect(capturado.corpo.artigos).toEqual([
        { norma: "CC", numero: "Art. 186" },
      ]),
    );
  });

  it("com uma letra não busca; sem achado diz que não achou; erro diz o que houve", async () => {
    let falhar = false;
    const capturado = servir({
      busca: () =>
        falhar
          ? HttpResponse.json({}, { status: 500 })
          : HttpResponse.json(vazio),
    });
    await buscar("d");
    await new Promise((r) => setTimeout(r, 500));
    expect(capturado.buscas).toHaveLength(0);
    await buscar("usucapião");
    expect(
      await screen.findByText("Nenhum artigo com essas palavras."),
    ).toBeTruthy();
    falhar = true;
    await buscar("usucapião urbana");
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /buscar na legislação/,
    );
  });

  it("sem artigo escolhido o pedido não manda artigos", async () => {
    const capturado = servir();
    await irAoModelo();
    gerar();
    await waitFor(() => expect(capturado.corpo.modo).toBe("minuta"));
    expect(capturado.corpo.artigos).toBeUndefined();
    expect(capturado.corpo.pesquisaWeb).toBeUndefined();
  });

  it("422 de artigo fora do acervo diz qual artigo tirar", async () => {
    servir({
      pedido: () =>
        HttpResponse.json(
          { status: 422, title: "artigo fora do acervo: CC Art. 186" },
          { status: 422 },
        ),
    });
    await buscar("dano");
    await porNoContexto("CC Art. 186");
    await irAoModelo();
    gerar();
    expect((await screen.findByRole("alert")).textContent).toBe(
      "CC Art. 186 não está no acervo de legislação. Tire-o do contexto e peça de novo.",
    );
  });
});

describe("Pesquisar na web", () => {
  it("vem desligada com a frase; ligada, a análise manda pesquisaWeb", async () => {
    const capturado = servir();
    await irAoModelo();
    const chave = screen.getByRole("switch", { name: /Pesquisar na web/ });
    expect(chave).toHaveProperty("checked", false);
    expect(
      screen.getByText("Pode consultar a internet e mostra as fontes."),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("radio", { name: /^Análise/ }));
    fireEvent.click(screen.getByRole("switch", { name: /Pesquisar na web/ }));
    gerar("Gerar análise");
    await waitFor(() => expect(capturado.corpo.pesquisaWeb).toBe(true));
  });

  it("some no chat", async () => {
    servir();
    await irAoModelo();
    fireEvent.click(screen.getByRole("switch", { name: /Pesquisar na web/ }));
    fireEvent.click(screen.getByRole("radio", { name: /Chat/ }));
    expect(
      screen.queryByRole("switch", { name: /Pesquisar na web/ }),
    ).toBeNull();
  });

  it("some no Molde, que também não leva os artigos", async () => {
    const capturado = servir();
    await buscar("dano");
    await porNoContexto("CC Art. 186");
    await irAoModelo();
    fireEvent.click(screen.getByRole("switch", { name: /Pesquisar na web/ }));
    fireEvent.change(screen.getByLabelText("Modelo de peça (opcional)"), {
      target: { value: DOCX },
    });
    fireEvent.click(screen.getByRole("radio", { name: /Molde/ }));
    expect(
      screen.queryByRole("switch", { name: /Pesquisar na web/ }),
    ).toBeNull();
    expect(screen.getByText(/a legislação escolhida não entra/)).toBeTruthy();
    gerar();
    await waitFor(() => expect(capturado.corpo.aderencia).toBe("molde"));
    expect(capturado.corpo.artigos).toBeUndefined();
    expect(capturado.corpo.pesquisaWeb).toBeUndefined();
  });
});

describe("Veio de: legislação e fontes da web", () => {
  const pronta = minuta({
    artigos: [{ norma: "CC", numero: "Art. 186" }],
    pesquisaWeb: true,
    fontes: [
      {
        url: "https://www.exemplo.com.br/stj",
        titulo: "Notícia do STJ (exemplo)",
        trecho: "dano",
      },
    ],
  });

  it("o editor lista os artigos e as fontes com link e trecho", () => {
    montar(<SobreAGeracao minuta={pronta} />);
    expect(screen.getByText("Legislação: CC Art. 186")).toBeTruthy();
    const link = screen.getByRole("link", { name: "Notícia do STJ (exemplo)" });
    expect(link.getAttribute("href")).toBe("https://www.exemplo.com.br/stj");
    expect(screen.getByText("“dano”")).toBeTruthy();
    expect(screen.queryByText(/Pesquisa web indisponível/)).toBeNull();
  });

  it("fonte sem trecho nem título continua um link, sem aspas vazias (spec 101)", () => {
    const url = "https://www.exemplo.com.br/tj";
    montar(<SobreAGeracao minuta={minuta({ fontes: [{ url, titulo: "", trecho: "" }] })} />);
    const link = screen.getByRole("link", { name: url });
    expect(link.getAttribute("href")).toBe(url);
    expect(link.closest("li")?.textContent).toBe(url);
  });

  it("avisa quando a pesquisa web não rodou, no editor e na lista", () => {
    const semWeb = minuta({ pesquisaWeb: true, pesquisaWebIndisponivel: true });
    montar(
      <>
        <SobreAGeracao minuta={semWeb} />
        <DetalheDaGeracao minuta={semWeb} />
      </>,
    );
    expect(screen.getAllByText(/Pesquisa web indisponível/)).toHaveLength(2);
    expect(screen.queryByText(/Fontes da web/)).toBeNull();
  });
});
