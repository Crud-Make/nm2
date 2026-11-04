import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { ConversorDocumentos } from "./componentes/conversor/conversor-documentos";
import { EscanerDocumento } from "./componentes/escaner/escaner-documento";
import { nomeComData, nomeSemExtensao, tamanhoLegivel } from "./lib/conversores/arquivo";
import { imagensParaPdf } from "./lib/conversores/pdf-de-imagens";

vi.mock("./lib/conversores/imagens-para-pdf", () => ({
  imagensDeArquivosParaPdf: vi.fn(async () => new Blob(["%PDF"], { type: "application/pdf" })),
  paginasDoScannerParaPdf: vi.fn(),
}));

globalThis.URL.createObjectURL ??= () => "blob:x";
globalThis.URL.revokeObjectURL ??= () => undefined;

const foto = (nome: string) => new File(["x"], nome, { type: "image/jpeg" });
const texto = (nome: string) => new File(["x"], nome, { type: "text/plain" });
const escolher = (rotulo: string, arquivos: File[]) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { files: arquivos } });

describe("pdf de imagens", () => {
  it("monta um PDF com uma página por imagem e a tabela xref apontando para cada objeto", async () => {
    const jpeg = new Uint8Array([0xff, 0xd8, 0xff, 0xd9]);
    const blob = imagensParaPdf([
      { jpeg, largura: 100, altura: 200 },
      { jpeg, largura: 300, altura: 100 },
    ]);
    const conteudo = new TextDecoder("latin1").decode(await blob.arrayBuffer());
    expect(blob.type).toBe("application/pdf");
    expect(conteudo.startsWith("%PDF-1.4")).toBe(true);
    expect(conteudo).toContain("/Count 2");
    expect(conteudo).toContain("/MediaBox [0 0 841.89 595.28]");
    const xref = conteudo.slice(conteudo.indexOf("xref"));
    const posicoes = [...xref.matchAll(/^(\d{10}) 00000 n $/gm)].map((m) => Number(m[1]));
    expect(posicoes).toHaveLength(8);
    posicoes.forEach((pos, i) =>
      expect(conteudo.slice(pos).startsWith(`${i + 1} 0 obj`)).toBe(true),
    );
    expect(conteudo.trimEnd().endsWith("%%EOF")).toBe(true);
  });

  it("recusa gerar PDF sem página", () => {
    expect(() => imagensParaPdf([])).toThrow("Nenhuma página para gerar o PDF.");
  });
});

describe("utilidades de arquivo", () => {
  it("formata tamanho, nome sem extensão e nome com data", () => {
    expect(tamanhoLegivel(500)).toBe("500 B");
    expect(tamanhoLegivel(2048)).toBe("2 KB");
    expect(tamanhoLegivel(2.4 * 1024 * 1024)).toBe("2,4 MB");
    expect(nomeSemExtensao("laudo.final.pdf")).toBe("laudo.final");
    expect(nomeComData("Documento escaneado", new Date(2026, 8, 16, 14, 32))).toBe(
      "Documento escaneado 16-09-2026 14h32",
    );
  });
});

describe("scanner", () => {
  it("começa no Fotografar e recusa arquivo que não é foto", async () => {
    render(<EscanerDocumento aoFechar={() => undefined} />);
    expect(screen.getByRole("heading", { name: "Fotografe o documento" })).toBeTruthy();
    expect(screen.getByText("Fotografar").closest("li")?.getAttribute("aria-current")).toBe("step");
    escolher("Fotos do documento", [texto("nota.txt")]);
    expect((await screen.findByRole("alert")).textContent).toBe('"nota.txt" não é uma foto.');
    expect(screen.getByRole("heading", { name: "Fotografe o documento" })).toBeTruthy();
  });

  it("fecha no Esc e no botão Fechar", () => {
    const aoFechar = vi.fn();
    render(<EscanerDocumento aoFechar={aoFechar} />);
    fireEvent.keyDown(window, { key: "Escape" });
    fireEvent.click(screen.getByRole("button", { name: "Fechar" }));
    expect(aoFechar).toHaveBeenCalledTimes(2);
  });
});

describe("conversor", () => {
  it("mostra os limites antes de escolher e recusa o que não é imagem", () => {
    render(<ConversorDocumentos aoFechar={() => undefined} />);
    expect(screen.getByText(/Cada imagem vira uma página/)).toBeTruthy();
    escolher("Imagens", [texto("planilha.csv")]);
    expect(screen.getByRole("alert").textContent).toContain("Esse arquivo não é imagem");
  });

  it("deixa reordenar, tirar e converter, e entrega o PDF pronto", async () => {
    render(
      <ConversorDocumentos aoFechar={() => undefined} guardar={(r) => <p>guardar {r.nome}</p>} />,
    );
    escolher("Imagens", [foto("a.jpg"), foto("b.jpg"), foto("c.jpg")]);
    const nomes = () => screen.getAllByRole("img").map((i) => i.getAttribute("alt"));
    expect(nomes()).toEqual(["a.jpg", "b.jpg", "c.jpg"]);
    fireEvent.click(screen.getAllByRole("button", { name: "Mover para depois" })[0] as HTMLElement);
    expect(nomes()).toEqual(["b.jpg", "a.jpg", "c.jpg"]);
    fireEvent.click(screen.getAllByRole("button", { name: "Tirar imagem" })[2] as HTMLElement);
    expect(nomes()).toEqual(["b.jpg", "a.jpg"]);
    fireEvent.click(screen.getByRole("button", { name: "Converter para PDF" }));
    expect(await screen.findByText("Pronto")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Baixar PDF" })).toBeTruthy();
    expect(screen.getByText(/^guardar Imagens/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Converter outro" }));
    expect(screen.getByText("Arraste as imagens aqui")).toBeTruthy();
  });
});
