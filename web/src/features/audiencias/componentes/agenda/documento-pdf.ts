import type { jsPDF } from "jspdf";

import { RODAPE, type Documento } from "./documento";

// paleta da plataforma (spec 081): Royal Deep Blue nos títulos, Electric Blue no fio, texto Midnight Navy
const MARINHO: [number, number, number] = [0, 27, 127];
const AZUL: [number, number, number] = [0, 69, 213];
const CINZA: [number, number, number] = [61, 75, 110];
const MARGEM = 18;
const LARGURA = 210 - MARGEM * 2;
const FIM_DA_PAGINA = 275;

// escreve linhas quebradas na largura e abre página nova quando acaba; devolve o y seguinte
function escrever(doc: jsPDF, texto: string, y: number, tamanho: number, recuo = 0): number {
  doc.setFontSize(tamanho);
  const linhas: string[] = doc.splitTextToSize(texto, LARGURA - recuo);
  const altura = tamanho * 0.45;
  let atual = y;
  for (const linha of linhas) {
    if (atual > FIM_DA_PAGINA) {
      doc.addPage();
      atual = 20;
    }
    doc.text(linha, MARGEM + recuo, atual);
    atual += altura;
  }
  return atual;
}

function cabecalho(doc: jsPDF, d: Documento): number {
  doc.setFont("helvetica", "bold");
  doc.setTextColor(...MARINHO);
  let y = escrever(doc, d.preparo.titulo, 22, 15);
  doc.setFont("helvetica", "normal");
  doc.setTextColor(...CINZA);
  for (const [rotulo, valor] of d.cabecalho) y = escrever(doc, `${rotulo}: ${valor}`, y + 1, 9.5);
  doc.setDrawColor(...AZUL);
  doc.setLineWidth(0.4);
  doc.line(MARGEM, y + 2, MARGEM + LARGURA, y + 2);
  return y + 9;
}

function corpo(doc: jsPDF, d: Documento, inicio: number): number {
  doc.setTextColor(0, 4, 28);
  let y = inicio;
  for (const p of d.preparo.paragrafos) y = escrever(doc, p, y, 10.5) + 2.5;
  for (const bloco of d.preparo.blocos) {
    doc.setFont("helvetica", "bold");
    doc.setTextColor(...MARINHO);
    y = escrever(doc, bloco.titulo, y + 3, 11) + 1;
    doc.setFont("helvetica", "normal");
    doc.setTextColor(0, 4, 28);
    for (const item of bloco.itens) y = escrever(doc, `•  ${item}`, y, 10.5, 3) + 1.2;
  }
  return y;
}

// jspdf só carrega quando a pessoa pede o PDF (decisão 021)
export async function documentoEmPdf(d: Documento): Promise<Blob> {
  const { jsPDF } = await import("jspdf");
  const doc = new jsPDF();
  let y = corpo(doc, d, cabecalho(doc, d));
  if (d.preparo.aviso !== null) {
    doc.setTextColor(...CINZA);
    doc.setFont("helvetica", "italic");
    y = escrever(doc, d.preparo.aviso, y + 4, 9);
  }
  doc.setFont("helvetica", "normal");
  doc.setTextColor(...CINZA);
  const paginas = doc.getNumberOfPages();
  for (let i = 1; i <= paginas; i++) {
    doc.setPage(i);
    doc.setFontSize(8);
    doc.text(RODAPE, MARGEM, 290);
    doc.text(`${i}/${paginas}`, MARGEM + LARGURA, 290, { align: "right" });
  }
  return doc.output("blob");
}
