import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDaProducao, documentoDeExemplo } from "../mocks/handlers";
import { EditorDoDocumento } from "./editor-do-documento";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const doc = documentoDeExemplo({ conteudo: "Valor da causa: R$ 10.000,00", versao: 3 });
const AJUSTE = "*/v1/documentos-producao/:id/ajustar";

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <EditorDoDocumento id={doc.id} aoFechar={() => undefined} />
    </QueryClientProvider>,
  );
}

async function pedir(instrucao: string) {
  const campo = await screen.findByLabelText("Pedir ajuste ao Caco");
  fireEvent.change(campo, { target: { value: instrucao } });
  fireEvent.click(screen.getByRole("button", { name: "Ajustar documento" }));
}

const proposta = {
  conteudo: "Valor da causa: R$ 15.000,00",
  versao: 3,
  resumo: "Troquei o valor da causa.",
  fontes: [{ url: "https://www.planalto.gov.br/cpc.htm", titulo: "Código de Processo Civil" }],
};

describe("Pedir ajuste ao Caco (spec 093, parte D)", () => {
  it("mostra a proposta e Aplicar grava com a versão devolvida", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [doc] }),
      http.post(AJUSTE, () => HttpResponse.json(proposta)),
      http.put("*/v1/documentos-producao/:id", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ ...doc, conteudo: proposta.conteudo, versao: 4 });
      }),
    );
    montar();
    await pedir("o valor da causa é R$ 15.000,00");
    expect(await screen.findByText("Troquei o valor da causa.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Código de Processo Civil" })).toBeTruthy();
    expect(screen.getByLabelText("Documento ajustado").textContent).toBe(proposta.conteudo);
    fireEvent.click(screen.getByRole("button", { name: "Aplicar ajuste" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({ conteudo: proposta.conteudo, versao: 3 });
    const texto = (await screen.findByLabelText("Conteúdo do documento")) as HTMLTextAreaElement;
    expect(texto.value).toBe(proposta.conteudo);
  });

  it("Descartar volta ao texto sem gravar", async () => {
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [doc] }),
      http.post(AJUSTE, () => HttpResponse.json(proposta)),
    );
    montar();
    await pedir("troque o valor");
    fireEvent.click(await screen.findByRole("button", { name: "Descartar" }));
    const texto = (await screen.findByLabelText("Conteúdo do documento")) as HTMLTextAreaElement;
    expect(texto.value).toBe(doc.conteudo);
    expect(screen.queryByLabelText("Documento ajustado")).toBeNull();
  });

  it("409 ao aplicar pede de novo; 504 avisa perto do campo", async () => {
    servidor.use(
      ...criarHandlersDaProducao({ documentos: [doc] }),
      http.post(AJUSTE, () => HttpResponse.json(proposta)),
      http.put("*/v1/documentos-producao/:id", () =>
        HttpResponse.json({ status: 409, title: "Versão velha" }, { status: 409 }),
      ),
    );
    montar();
    await pedir("troque o valor");
    fireEvent.click(await screen.findByRole("button", { name: "Aplicar ajuste" }));
    expect(
      await screen.findByText("O documento mudou enquanto o Caco ajustava; peça de novo"),
    ).toBeTruthy();
    servidor.use(http.post(AJUSTE, () => HttpResponse.json({ status: 504 }, { status: 504 })));
    fireEvent.click(screen.getByRole("button", { name: "Descartar" }));
    await pedir("troque de novo");
    expect(await screen.findByText("O Caco demorou demais; tente de novo.")).toBeTruthy();
  });
});
