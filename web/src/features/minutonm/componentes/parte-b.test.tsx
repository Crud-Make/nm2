import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { Lote } from "../api/lotes";
import type { Minuta } from "../api/minutas";
import { MeuEstilo } from "./meu-estilo";
import { ModelosDePeca } from "./modelos-de-peca";
import { Orientacoes } from "./orientacoes";
import { PedirMinuta } from "./pedir-minuta";
import { TelaDoLote } from "./tela-do-lote";
import { LinhaDaMinuta } from "./linha-da-minuta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const vazio = { itens: [] };

function minuta(parcial: Partial<Minuta>): Minuta {
  return {
    id: crypto.randomUUID(),
    contatoId: CONTATO,
    contatoNome: "Cliente de exemplo",
    titulo: "Petição de exemplo",
    instrucao: "",
    documentoIds: [],
    estado: "pronta",
    versaoAtual: 1,
    criadaEm: "2026-10-25T13:05:00Z",
    atualizadaEm: "2026-10-25T13:06:00Z",
    ...parcial,
  };
}

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

describe("PedirMinuta", () => {
  it("erro da lista de documentos aparece no passo Contexto", async () => {
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json({}, { status: 500 }),
      ),
    );
    montar(<PedirMinuta contatoId={CONTATO} aoAbrir={() => {}} />);
    expect(screen.getByText("Contexto + Modelo = Minuta")).toBeTruthy();
    expect(
      await screen.findByText("Não foi possível ler os documentos do cliente."),
    ).toBeTruthy();
  });

  it("Contexto → Modelo → Geração com a etapa; pronta abre o editor", async () => {
    const id = crypto.randomUUID();
    let leituras = 0;
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json(vazio),
      ),
      http.get("*/v1/modelos-peca", () => HttpResponse.json(vazio)),
      http.get("*/v1/perfis-escrita", () => HttpResponse.json(vazio)),
      http.post("*/v1/minutas", () =>
        HttpResponse.json(minuta({ id, estado: "gerando" }), { status: 202 }),
      ),
      http.get("*/v1/minutas/:id", () => {
        leituras += 1;
        const etapa = {
          id,
          estado: "gerando" as const,
          etapa: "estrutura" as const,
        };
        return HttpResponse.json(minuta(leituras === 1 ? etapa : { id }));
      }),
    );
    const aoAbrir = vi.fn();
    montar(<PedirMinuta contatoId={CONTATO} aoAbrir={aoAbrir} />);
    expect(
      await screen.findByText("Nenhum documento do processo"),
    ).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Seguir para o modelo" }),
    );
    fireEvent.change(screen.getByLabelText("Título"), {
      target: { value: "Inicial" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gerar minuta" }));
    fireEvent.click(
      screen.getByRole("button", { name: "Gerar sem documentos" }),
    );
    expect(
      await screen.findByText(/Montando a estrutura pelo modelo/),
    ).toBeTruthy();
    await waitFor(() => expect(aoAbrir).toHaveBeenCalledWith(id), {
      timeout: 6000,
    });
  }, 8000);
});

describe("MeuEstilo", () => {
  it("conta as peças, avisa o estilo neutro e tira a peça", async () => {
    const peca = {
      id: crypto.randomUUID(),
      tipo: "estilo" as const,
      nomeArquivo: "recurso.docx",
      mime: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
      tamanho: 2048,
      estado: "pronto" as const,
      criadoEm: "2026-10-25T13:00:00Z",
    };
    let tirada = "";
    servidor.use(
      http.get("*/v1/estilo", () =>
        HttpResponse.json({ ativo: false, minimo: 3, pecas: [peca] }),
      ),
      http.delete("*/v1/estilo/:id", ({ params }) => {
        tirada = String(params.id);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    montar(<MeuEstilo />);
    expect(await screen.findByText(/1 de 3 peças prontas/)).toBeTruthy();
    expect(screen.getByText(/estilo neutro/)).toBeTruthy();
    expect(screen.getByText(/não são\s+tarjados/)).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Tirar recurso.docx do estilo" }),
    );
    await waitFor(() => expect(tirada).toBe(peca.id));
  });

  it("erro ao ler diz o que houve", async () => {
    servidor.use(
      http.get("*/v1/estilo", () => HttpResponse.json({}, { status: 500 })),
    );
    montar(<MeuEstilo />);
    expect(
      await screen.findByText("Não foi possível ler o seu estilo."),
    ).toBeTruthy();
  });
});

describe("Orientações", () => {
  it("vazio, e criar manda nome e texto", async () => {
    let corpo: unknown = null;
    servidor.use(
      http.get("*/v1/habilidades", () => HttpResponse.json(vazio)),
      http.post("*/v1/habilidades", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({}, { status: 201 });
      }),
    );
    montar(<Orientacoes />);
    expect(await screen.findByText("Nenhuma orientação escrita")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Nome da orientação"), {
      target: { value: "Fecho" },
    });
    fireEvent.change(screen.getByLabelText("Texto"), {
      target: { value: "Pedir gratuidade" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar orientação" }));
    await waitFor(() =>
      expect(corpo).toEqual({ nome: "Fecho", texto: "Pedir gratuidade" }),
    );
  });

  it("orientação do modelo vai pelo PATCH", async () => {
    const modelo = {
      id: crypto.randomUUID(),
      nome: "Inicial",
      orientacao: "",
      criadoEm: "2026-10-25T13:00:00Z",
      arquivo: {
        id: crypto.randomUUID(),
        tipo: "modelo",
        nomeArquivo: "inicial.docx",
        mime: "application/pdf",
        tamanho: 10,
        estado: "pronto",
        criadoEm: "2026-10-25T13:00:00Z",
      },
    };
    let corpo: unknown = null;
    servidor.use(
      http.get("*/v1/modelos-peca", () =>
        HttpResponse.json({ itens: [modelo] }),
      ),
      http.patch("*/v1/modelos-peca/:id", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(modelo);
      }),
    );
    montar(<ModelosDePeca />);
    const campo = await screen.findByLabelText("Orientação do modelo");
    fireEvent.change(campo, { target: { value: "Sempre gratuidade" } });
    fireEvent.click(screen.getByRole("button", { name: "Gravar orientação" }));
    await waitFor(() =>
      expect(corpo).toEqual({ orientacao: "Sempre gratuidade" }),
    );
  });
});

describe("Lote", () => {
  function lote(molde: Minuta, demais: Minuta[]): Lote {
    return {
      id: crypto.randomUUID(),
      tipo: "minuta",
      titulo: "Revisional",
      instrucao: "",
      estado: "aguardando_molde",
      moldeMinutaId: molde.id,
      minutas: [molde, ...demais],
      criadoEm: "2026-10-25T13:00:00Z",
    };
  }

  it("molde gerando segura o aceite; falha mostra o motivo", async () => {
    const molde = minuta({ estado: "gerando", etapa: "fatos" });
    const falha = minuta({
      estado: "falhou",
      motivoFalha: "Provedor fora do ar",
    });
    servidor.use(
      http.get("*/v1/lotes/:id", () => HttpResponse.json(lote(molde, [falha]))),
    );
    montar(<TelaDoLote loteId="x" aoAbrir={() => {}} aoVoltar={() => {}} />);
    const aprovar = await screen.findByRole("button", {
      name: "Aprovar molde e gerar os demais",
    });
    expect(aprovar).toHaveProperty("disabled", true);
    expect(
      screen.getByText(/Nomes de terceiros que estiverem no molde/),
    ).toBeTruthy();
    expect(screen.getByText("Provedor fora do ar")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });

  it("molde pronto: aprovar chama a rota", async () => {
    const atual = lote(minuta({}), []);
    let aprovado = false;
    servidor.use(
      http.get("*/v1/lotes/:id", () => HttpResponse.json(atual)),
      http.post("*/v1/lotes/:id/aprovar-molde", () => {
        aprovado = true;
        return HttpResponse.json(
          { ...atual, estado: "gerando" },
          { status: 202 },
        );
      }),
    );
    montar(
      <TelaDoLote loteId={atual.id} aoAbrir={() => {}} aoVoltar={() => {}} />,
    );
    fireEvent.click(
      await screen.findByRole("button", {
        name: "Aprovar molde e gerar os demais",
      }),
    );
    await waitFor(() => expect(aprovado).toBe(true));
    expect(await screen.findByText(/Gerando as demais minutas/)).toBeTruthy();
  });
});

describe("LinhaDaMinuta", () => {
  it("pronta mostra o estilo e as orientações usadas", () => {
    const pronta = minuta({
      estilo: "neutro",
      habilidades: [{ nome: "Fecho", origem: "escritorio" }],
    });
    montar(
      <ul>
        <LinhaDaMinuta
          minuta={pronta}
          mostrarCliente={false}
          aoAbrir={() => {}}
        />
      </ul>,
    );
    expect(
      screen.getByText(
        /Estilo neutro \(envie 3 peças suas\) · Orientações: Fecho/,
      ),
    ).toBeTruthy();
  });
});
