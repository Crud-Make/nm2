import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { DocumentoDoProcesso } from "../api/arquivos";
import { DocumentosDoProcesso } from "./documentos-do-processo";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";

function documento(parcial: Partial<DocumentoDoProcesso>): DocumentoDoProcesso {
  return {
    id: crypto.randomUUID(),
    tipo: "processo",
    nomeArquivo: "audiencia.m4a",
    mime: "audio/mp4",
    tamanho: 2048,
    estado: "extraindo",
    origem: "audio",
    criadoEm: "2026-11-05T13:05:00Z",
    ...parcial,
  };
}

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <DocumentosDoProcesso contatoId={CONTATO} />
    </QueryClientProvider>,
  );
}

// a lista começa vazia; cada POST guarda o multipart cru (o formData() do undici não lê o File do jsdom)
function servir(resposta: () => Response) {
  const corpos: string[] = [];
  servidor.use(
    http.get("*/v1/contatos/:id/documentos-minuta", () =>
      HttpResponse.json({ itens: [] }),
    ),
    http.post(
      "*/v1/contatos/:id/documentos-minuta/midia",
      async ({ request }) => {
        corpos.push(await request.text());
        return resposta();
      },
    ),
  );
  return corpos;
}

async function abrirEEscolher(arquivo: File) {
  montar();
  fireEvent.click(
    await screen.findByRole("button", { name: "Enviar áudio ou vídeo" }),
  );
  fireEvent.change(screen.getByLabelText("Escolher arquivo"), {
    target: { files: [arquivo] },
  });
}

const gravacao = () =>
  new File(["fala"], "audiencia.m4a", { type: "audio/mp4" });

describe("Enviar áudio ou vídeo", () => {
  it("manda o arquivo e o título no multipart e fecha o formulário", async () => {
    const corpos = servir(() =>
      HttpResponse.json(documento({}), { status: 201 }),
    );
    await abrirEEscolher(gravacao());
    expect(screen.getByText(/audiencia\.m4a · 1 KB/)).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Título (opcional)"), {
      target: { value: " Audiência de instrução " },
    });
    fireEvent.click(screen.getByRole("button", { name: "Enviar arquivo" }));
    await waitFor(() =>
      expect(
        screen.queryByRole("form", { name: "Enviar áudio ou vídeo" }),
      ).toBeNull(),
    );
    // o undici renomeia o File do jsdom para "blob": confere o campo e o tipo
    expect(corpos[0]).toMatch(
      /name="arquivo"; filename="[^"]+"\r\nContent-Type: audio\/mp4/,
    );
    expect(corpos[0]).toMatch(
      /name="titulo"\r\n\r\nAudiência de instrução\r\n/,
    );
  });

  it("sem título não manda o campo", async () => {
    const corpos = servir(() =>
      HttpResponse.json(documento({}), { status: 201 }),
    );
    await abrirEEscolher(gravacao());
    fireEvent.click(screen.getByRole("button", { name: "Enviar arquivo" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).not.toContain('name="titulo"');
  });

  it("acima de 1 GB avisa antes e não envia", async () => {
    const corpos = servir(() =>
      HttpResponse.json(documento({}), { status: 201 }),
    );
    const grande = gravacao();
    Object.defineProperty(grande, "size", { value: 1024 * 1024 * 1024 + 1 });
    await abrirEEscolher(grande);
    expect(screen.getByRole("alert").textContent).toBe(
      "O arquivo passa de 1 GB. Escolha um arquivo menor.",
    );
    expect(
      screen.getByRole("button", { name: "Enviar arquivo" }),
    ).toHaveProperty("disabled", true);
    expect(corpos).toHaveLength(0);
  });

  it("422 mostra o motivo e mantém o formulário", async () => {
    servir(() =>
      HttpResponse.json(
        {
          status: 422,
          title: "Tipo de arquivo não aceito",
          detail:
            "envie áudio ou vídeo (mp3, m4a, mp4, ogg, opus, wav, webm ou mov)",
        },
        { status: 422 },
      ),
    );
    await abrirEEscolher(gravacao());
    fireEvent.click(screen.getByRole("button", { name: "Enviar arquivo" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "envie áudio ou vídeo (mp3, m4a, mp4, ogg, opus, wav, webm ou mov)",
    );
    expect(
      screen.getByRole("form", { name: "Enviar áudio ou vídeo" }),
    ).toBeTruthy();
  });
});

describe("lista com áudio e vídeo", () => {
  it("mostra a origem, a duração, transcrevendo e o motivo do ilegível", async () => {
    servidor.use(
      http.get("*/v1/contatos/:id/documentos-minuta", () =>
        HttpResponse.json({
          itens: [
            documento({ titulo: "Audiência de instrução" }),
            documento({
              origem: "video",
              nomeArquivo: "reuniao.mov",
              estado: "pronto",
              duracaoSeg: 4320,
            }),
            documento({
              estado: "ilegivel",
              duracaoSeg: 480,
              motivo: "não há fala no áudio",
            }),
          ],
        }),
      ),
    );
    montar();
    const itens = await screen.findAllByRole("listitem");
    expect(itens[0]?.textContent).toContain("Audiência de instrução");
    expect(itens[0]?.textContent).toContain("Áudio");
    expect(itens[0]?.textContent).toContain("Transcrevendo…");
    expect(itens[1]?.textContent).toContain("Vídeo");
    expect(itens[1]?.textContent).toContain("1 h 12 min");
    expect(itens[1]?.textContent).toContain("Pronto");
    expect(itens[2]?.textContent).toContain("8 min");
    expect(itens[2]?.textContent).toContain("não há fala no áudio");
  });
});
