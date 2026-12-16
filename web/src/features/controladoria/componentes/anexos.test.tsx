import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
import { setupServer } from "msw/node";
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from "vitest";

import type { Anexo } from "../api/anexos";
import { ListaDeAnexos } from "./lista-de-anexos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  servidor.resetHandlers();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});
afterAll(() => servidor.close());

const PASTA = "00000000-0000-4000-8000-000000000101";
const ANEXO = "00000000-0000-4000-8000-000000000501";

const rg: Anexo = {
  id: ANEXO,
  nome: "RG frente.pdf",
  origem: "scanner",
  versao: 1,
  mime: "application/pdf",
  tamanho: 1200,
  enviadoPorNome: "Ana",
  criadoEm: "2026-10-01T12:00:00Z",
};

const TIPOS = [
  {
    id: "00000000-0000-4000-8000-000000000901",
    tipo: "tipo_documento",
    chave: "identidade",
    rotulo: "Identidade (RG/CNH)",
    ordem: 1,
    ativa: true,
    propria: false,
  },
  {
    id: "00000000-0000-4000-8000-000000000902",
    tipo: "tipo_documento",
    chave: "documento_medico",
    rotulo: "Documento médico",
    ordem: 2,
    ativa: true,
    propria: false,
  },
];

function montar(handlers: HttpHandler[]) {
  servidor.use(
    ...handlers,
    http.get("*/v1/listas/tipo_documento", () => HttpResponse.json(TIPOS)),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <ListaDeAnexos pastaId={PASTA} />
    </QueryClientProvider>,
  );
}

const listar = (itens: Anexo[]) =>
  http.get("*/v1/clientes/:id/anexos", () => HttpResponse.json({ itens }));

describe("anexos da pasta", () => {
  it("sem anexo diz que não tem nenhum", async () => {
    montar([listar([])]);
    expect(
      await screen.findByText("Nenhum documento anexado ainda."),
    ).toBeTruthy();
  });

  it("erro ao listar mostra o aviso com tentar de novo", async () => {
    montar([
      http.get(
        "*/v1/clientes/:id/anexos",
        () => new HttpResponse(null, { status: 500 }),
      ),
    ]);
    expect(
      await screen.findByText(/Não foi possível carregar os anexos/),
    ).toBeTruthy();
  });

  it("mostra nome, quem enviou e a origem", async () => {
    montar([listar([rg])]);
    expect(await screen.findByText("RG frente.pdf")).toBeTruthy();
    expect(screen.getByText(/Ana/)).toBeTruthy();
    expect(screen.getByText("Scanner")).toBeTruthy();
  });

  it("anexar manda o arquivo e a origem e a lista redesenha (cenário 29)", async () => {
    let corpo = "";
    let chave: string | null = null;
    let lista: Anexo[] = [];
    montar([
      http.get("*/v1/clientes/:id/anexos", () =>
        HttpResponse.json({ itens: lista }),
      ),
      http.post("*/v1/clientes/:id/anexos", async ({ request }) => {
        chave = request.headers.get("Idempotency-Key");
        corpo = await request.text();
        lista = [{ ...rg, nome: "laudo.pdf", origem: "celular" }];
        return HttpResponse.json({ id: ANEXO }, { status: 201 });
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: /Anexar/ }));
    fireEvent.change(screen.getByLabelText("Origem"), {
      target: { value: "celular" },
    });
    const arquivo = new File(["x"], "laudo.pdf", { type: "application/pdf" });
    const campo = document.querySelector<HTMLInputElement>(
      'input[name="arquivo"]',
    );
    if (!campo) throw new Error("campo de arquivo ausente");
    fireEvent.change(campo, { target: { files: [arquivo] } });
    fireEvent.submit(screen.getByRole("dialog"));
    expect(await screen.findByText("laudo.pdf")).toBeTruthy();
    expect(corpo).toMatch(/name="origem"\r?\n\r?\ncelular/);
    expect(corpo).toContain('name="arquivo"');
    expect(chave).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("anexar sem arquivo pede o arquivo e não chama a API", async () => {
    montar([listar([])]);
    fireEvent.click(await screen.findByRole("button", { name: /Anexar/ }));
    fireEvent.submit(screen.getByRole("dialog"));
    expect(await screen.findByText("Selecione um arquivo")).toBeTruthy();
  });
});

describe("ações do anexo", () => {
  it("renomear para vazio é recusado sem chamar a API (cenário 30)", async () => {
    montar([listar([rg])]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Renomear RG frente.pdf" }),
    );
    const campo = screen.getByRole("combobox", { name: "Nome do documento" });
    fireEvent.change(campo, { target: { value: "  " } });
    fireEvent.keyDown(campo, { key: "Enter" });
    expect(await screen.findByText("O nome não pode ficar vazio")).toBeTruthy();
  });

  it("renomear grava o nome novo (cenário 30)", async () => {
    let corpo: unknown;
    montar([
      listar([rg]),
      http.patch("*/v1/anexos-cliente/:id", async ({ request }) => {
        corpo = await request.json();
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Renomear RG frente.pdf" }),
    );
    const campo = screen.getByRole("combobox", { name: "Nome do documento" });
    fireEvent.change(campo, { target: { value: "RG do cliente" } });
    fireEvent.keyDown(campo, { key: "Enter" });
    await waitFor(() =>
      expect(corpo).toEqual({ nome: "RG do cliente", tipo: null }),
    );
  });

  it("abrir busca o arquivo pela rota autenticada (cenário 31)", async () => {
    const aba = { opener: {}, location: { href: "" }, close: vi.fn() };
    const abrir = vi.fn(() => aba);
    vi.stubGlobal("open", abrir);
    URL.createObjectURL = vi.fn(() => "blob:anexo");
    URL.revokeObjectURL = vi.fn();
    montar([
      listar([rg]),
      http.get(
        "*/v1/anexos-cliente/:id/arquivo",
        () => new HttpResponse(new Blob(["pdf"])),
      ),
    ]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Abrir RG frente.pdf" }),
    );
    // a aba abre no próprio clique, antes do download, e recebe o arquivo depois
    expect(abrir).toHaveBeenCalledWith("", "_blank");
    expect(aba.opener).toBeNull();
    await waitFor(() => expect(aba.location.href).toBe("blob:anexo"));
  });

  it("arquivo que não abre (outro escritório, 404) avisa (cenário 35)", async () => {
    const aba = { opener: {}, location: { href: "" }, close: vi.fn() };
    vi.stubGlobal("open", () => aba);
    montar([
      listar([rg]),
      http.get(
        "*/v1/anexos-cliente/:id/arquivo",
        () => new HttpResponse(null, { status: 404 }),
      ),
    ]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Abrir RG frente.pdf" }),
    );
    expect(
      await screen.findByText("Não foi possível abrir o arquivo."),
    ).toBeTruthy();
    expect(aba.close).toHaveBeenCalled();
  });

  it("apagar pede confirmação e tira o anexo da lista (cenário 32)", async () => {
    let lista: Anexo[] = [rg];
    let apagou = false;
    montar([
      http.get("*/v1/clientes/:id/anexos", () =>
        HttpResponse.json({ itens: lista }),
      ),
      http.delete("*/v1/anexos-cliente/:id", () => {
        apagou = true;
        lista = [];
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Apagar RG frente.pdf" }),
    );
    expect(screen.getByText(/volta a pendente/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Apagar" }));
    expect(
      await screen.findByText("Nenhum documento anexado ainda."),
    ).toBeTruthy();
    expect(apagou).toBe(true);
  });

  it("escolher da lista usa o rótulo como nome e grava o tipo (spec 074, cenário 5)", async () => {
    let corpo: unknown;
    montar([
      listar([rg]),
      http.patch("*/v1/anexos-cliente/:id", async ({ request }) => {
        corpo = await request.json();
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Renomear RG frente.pdf" }),
    );
    const campo = screen.getByRole("combobox", { name: "Nome do documento" });
    fireEvent.change(campo, { target: { value: "médico" } });
    fireEvent.mouseDown(
      await screen.findByRole("option", { name: "Documento médico" }),
    );
    expect((campo as HTMLInputElement).value).toBe("Documento médico");
    fireEvent.change(campo, { target: { value: "Documento médico — laudo" } });
    fireEvent.keyDown(campo, { key: "Enter" });
    await waitFor(() =>
      expect(corpo).toEqual({
        nome: "Documento médico — laudo",
        tipo: "documento_medico",
      }),
    );
  });

  it("nome livre fora da lista grava sem tipo", async () => {
    let corpo: unknown;
    montar([
      listar([rg]),
      http.patch("*/v1/anexos-cliente/:id", async ({ request }) => {
        corpo = await request.json();
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    fireEvent.click(
      await screen.findByRole("button", { name: "Renomear RG frente.pdf" }),
    );
    const campo = screen.getByRole("combobox", { name: "Nome do documento" });
    fireEvent.change(campo, { target: { value: "Carta do INSS" } });
    fireEvent.keyDown(campo, { key: "Enter" });
    await waitFor(() =>
      expect(corpo).toEqual({ nome: "Carta do INSS", tipo: null }),
    );
  });
});
