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

import type { DocumentoDoProcesso } from "../api/arquivos";
import type { Revisao } from "../api/revisoes";
import { ApagarMinuta } from "./apagar-minuta";
import { DocumentosDoProcesso } from "./documentos-do-processo";
import { PassoContexto } from "./passo-contexto";
import { RevisarPeca } from "./revisar-peca";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const DADO_PESSOAL =
  "sobrou dado pessoal no texto; confira o documento inicial.pdf";

function documento(parcial: Partial<DocumentoDoProcesso>): DocumentoDoProcesso {
  return {
    id: crypto.randomUUID(),
    tipo: "processo",
    nomeArquivo: "inicial.pdf",
    mime: "application/pdf",
    tamanho: 2048,
    estado: "pronto",
    criadoEm: "2026-10-25T13:05:00Z",
    ...parcial,
  };
}

function revisao(parcial: Partial<Revisao>): Revisao {
  return {
    id: crypto.randomUUID(),
    arquivo: documento({ tipo: "revisao", nomeArquivo: "contestacao.docx" }),
    estado: "pronta",
    apontamentos: [],
    criadoEm: "2026-10-25T13:05:00Z",
    ...parcial,
  };
}

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

const problema = (status: number, detail: string) =>
  HttpResponse.json({ status, title: "erro", detail }, { status });

describe("sigilo", () => {
  it("marcar Sigiloso no documento manda o PATCH", async () => {
    const doc = documento({});
    let corpo: unknown = null;
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json({ itens: [doc] }),
      ),
      http.patch("*/v1/documentos-minuta/:id", async ({ request, params }) => {
        corpo = { id: params.id, ...((await request.json()) as object) };
        return HttpResponse.json({ ...doc, sigiloso: true });
      }),
    );
    montar(<DocumentosDoProcesso contatoId={CONTATO} />);
    fireEvent.click(await screen.findByRole("checkbox", { name: "Sigiloso" }));
    await waitFor(() => expect(corpo).toEqual({ id: doc.id, sigiloso: true }));
  });

  it("documento sigiloso escolhido marca e trava o segredo de justiça", async () => {
    const doc = documento({ sigiloso: true });
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json({ itens: [doc] }),
      ),
    );
    const props = {
      contatoId: CONTATO,
      aoMudar: () => {},
      aoMudarSigilo: () => {},
    };
    const legislacao = { artigos: [], aoMudarArtigos: () => {} };
    montar(
      <PassoContexto
        {...props}
        {...legislacao}
        marcados={[doc.id]}
        sigilosa={false}
        aoSeguir={() => {}}
      />,
    );
    const chave = await screen.findByRole("checkbox", {
      name: "Segredo de justiça",
    });
    expect(chave).toHaveProperty("checked", true);
    expect(chave).toHaveProperty("disabled", true);
    expect(screen.getByText(/só você e o admin veem/)).toBeTruthy();
  });
});

describe("ApagarMinuta", () => {
  it("confirma dizendo o que some e explica o 409 de molde de lote", async () => {
    servidor.use(
      http.delete("*/v1/minutas/:id", () =>
        problema(409, "a minuta é molde de um lote"),
      ),
    );
    montar(<ApagarMinuta minutaId={crypto.randomUUID()} />);
    fireEvent.click(screen.getByRole("button", { name: "Apagar de vez" }));
    expect(
      screen.getByText(/todas as versões e os PDFs que só ela usa/),
    ).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Apagar minuta e versões" }),
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /molde de um lote/,
    );
  });
});

describe("RevisarPeca", () => {
  it("vazio, depois o 422 do envio aparece legível", async () => {
    servidor.use(
      http.get("*/v1/revisoes", () => HttpResponse.json({ itens: [] })),
      http.post("*/v1/revisoes", () => problema(422, "envie .docx ou PDF")),
    );
    montar(<RevisarPeca />);
    expect(await screen.findByText("Nenhuma peça revisada")).toBeTruthy();
    const campo = screen.getByLabelText("Enviar peça (.docx ou PDF)");
    fireEvent.change(campo, {
      target: { files: [new File(["x"], "peca.txt")] },
    });
    expect((await screen.findByRole("alert")).textContent).toBe(
      "envie .docx ou PDF",
    );
  });

  it("agrupa apontamentos, destaca [CONFERIR] e falhou mostra o motivo com tentar de novo", async () => {
    let tentou = false;
    const pronta = revisao({
      apontamentos: [
        {
          trecho: "art. 5º",
          tipo: "citacao",
          comentario: "Lei citada [CONFERIR: vigência]",
        },
        { trecho: "Logo", tipo: "forma", comentario: "Conector repetido" },
      ],
    });
    const falhou = revisao({ estado: "falhou", motivo: DADO_PESSOAL });
    servidor.use(
      http.get("*/v1/revisoes", () =>
        HttpResponse.json({ itens: [pronta, falhou] }),
      ),
      http.post("*/v1/revisoes/:id/tentar-de-novo", () => {
        tentou = true;
        return HttpResponse.json(
          { ...falhou, estado: "revisando" },
          { status: 202 },
        );
      }),
    );
    montar(<RevisarPeca />);
    expect(await screen.findByText(DADO_PESSOAL)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Ver 2 apontamentos" }));
    const citacoes = screen.getByRole("region", { name: "Citações" });
    expect(within(citacoes).getByText("[CONFERIR: vigência]").tagName).toBe(
      "MARK",
    );
    expect(screen.getByRole("region", { name: "Forma" })).toBeTruthy();
    expect(screen.queryByRole("region", { name: "Argumento" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    await waitFor(() => expect(tentou).toBe(true));
  });
});
