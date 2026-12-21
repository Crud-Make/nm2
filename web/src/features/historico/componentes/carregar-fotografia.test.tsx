import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { RelatorioRejeitado } from "../api/tipos";
import { CarregarFotografia } from "./carregar-fotografia";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const MD5 = "0".repeat(32);
const SHA = "a".repeat(64);

function preencher(md5 = MD5, sha256 = SHA) {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <CarregarFotografia aoCarregar={vi.fn()} />
    </QueryClientProvider>,
  );
  const arquivo = new File(['{"clickup_id":"exemplo1"}\n'], "exemplo.jsonl");
  fireEvent.change(screen.getByLabelText("Arquivo .jsonl"), { target: { files: [arquivo] } });
  fireEvent.change(screen.getByLabelText("Tamanho em bytes"), { target: { value: "26" } });
  fireEvent.change(screen.getByLabelText("MD5 esperado"), { target: { value: md5 } });
  fireEvent.change(screen.getByLabelText("SHA256 esperado"), { target: { value: sha256 } });
  fireEvent.click(screen.getByRole("button", { name: "Carregar fotografia" }));
}

const rejeitada: RelatorioRejeitado = {
  rejeitado: true,
  arquivo: { nomeArquivo: "exemplo.jsonl", tamanhoBytes: 26, md5: MD5, sha256: SHA, linhas: 3 },
  chaves: [],
  problemas: [
    { linha: 2, campo: "responsaveis_historicos", motivo: "tipo fora do esperado: número" },
    { linha: 3, motivo: "linha não é JSON" },
  ],
};

describe("CarregarFotografia", () => {
  it("recusa MD5 e SHA256 fora do formato sem chamar o servidor", () => {
    preencher("xyz", SHA);
    expect(screen.getByRole("alert").textContent).toContain("MD5 tem 32 caracteres");
    fireEvent.change(screen.getByLabelText("MD5 esperado"), { target: { value: MD5 } });
    fireEvent.change(screen.getByLabelText("SHA256 esperado"), {
      target: { value: "a".repeat(63) },
    });
    fireEvent.click(screen.getByRole("button", { name: "Carregar fotografia" }));
    expect(screen.getByRole("alert").textContent).toContain("SHA256 tem 64 caracteres");
  });

  it("422 mostra os problemas por linha, sem valor de campo", async () => {
    const campos: string[] = [];
    servidor.use(
      http.post("*/v1/historico/fotografias", async ({ request }) => {
        const dados = await request.formData();
        campos.push(...dados.keys());
        expect(request.headers.get("Idempotency-Key")).toMatch(/^[0-9a-f-]{36}$/);
        return HttpResponse.json(rejeitada, { status: 422 });
      }),
    );
    preencher();
    const tabela = await screen.findByRole("table", { name: "Problemas por linha" });
    const linhas = within(tabela).getAllByRole("row");
    expect(linhas[1]?.textContent).toBe("2responsaveis_historicostipo fora do esperado: número");
    expect(linhas[2]?.textContent).toBe("3—linha não é JSON");
    expect(screen.getByText("Arquivo recusado; nada foi gravado.")).toBeTruthy();
    const calculados = screen.getByLabelText("Valores calculados sobre o arquivo");
    expect(calculados.textContent).toContain("26 bytes");
    expect(calculados.textContent).toContain(SHA);
    expect(document.body.textContent).not.toMatch(/00000000-0000|Rejeitada|Carregada|Validada/);
    expect(screen.queryByText(/Fotografia/)).toBeNull();
    expect(campos).toEqual(
      expect.arrayContaining([
        "arquivo",
        "fonte",
        "entidade",
        "tamanhoEsperado",
        "md5Esperado",
        "sha256Esperado",
      ]),
    );
  });

  it("413 diz que o arquivo passa de 32 MB", async () => {
    servidor.use(
      http.post("*/v1/historico/fotografias", () =>
        HttpResponse.json({ title: "grande" }, { status: 413 }),
      ),
    );
    preencher();
    expect(await screen.findByText("Arquivo acima de 32 MB.")).toBeTruthy();
  });
});
