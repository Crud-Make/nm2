import type { jsPDF } from "jspdf";
import type { UserOptions } from "jspdf-autotable";

import { dinheiro } from "../formatacao";
import {
  COLUNAS_DA_MEMORIA,
  linhasEmTexto,
  parametros,
  rodape,
  textoDoEnquadramento,
  type DadosDaMemoria,
} from "./dados";

const AZUL: [number, number, number] = [0, 27, 127];
const MARGEM = 14;

type Tabela = (opcoes: UserOptions) => number;

// jspdf e o plugin de tabela só carregam quando a pessoa pede o PDF (decisão 021)
export async function memoriaEmPdf(d: DadosDaMemoria): Promise<Blob> {
  const [{ jsPDF }, { autoTable }] = await Promise.all([
    import("jspdf"),
    import("jspdf-autotable"),
  ]);
  const doc = new jsPDF();
  // devolve onde a tabela terminou
  const tabela: Tabela = (opcoes) => {
    let fim = Number(opcoes.startY ?? 20);
    autoTable(doc, {
      margin: { left: MARGEM, right: MARGEM },
      ...opcoes,
      didDrawPage: (h) => {
        fim = h.cursor?.y ?? fim;
      },
    });
    return fim;
  };
  let y = tabelaDeParametros(tabela, d, cabecalho(doc, d) + 3);
  y = tabelaDeComposicao(tabela, d, total(doc, d, y + 8));
  if (y > 260) {
    doc.addPage();
    y = 12;
  }
  titulo(doc, "DEMONSTRATIVO MÊS A MÊS", y + 8);
  criterios(doc, d, tabelaMesAMes(tabela, d, y + 11) + 8);
  return doc.output("blob");
}

function tabelaDeParametros(tabela: Tabela, d: DadosDaMemoria, startY: number): number {
  return tabela({
    startY,
    head: [["Parâmetro", "Valor"]],
    body: parametros(d),
    theme: "plain",
    styles: { fontSize: 9, cellPadding: 1.5 },
    headStyles: { fontStyle: "bold", textColor: AZUL },
  });
}

function tabelaDeComposicao(tabela: Tabela, d: DadosDaMemoria, startY: number): number {
  return tabela({
    startY,
    head: [["Composição", "Valor"]],
    body: composicao(d),
    theme: "striped",
    styles: { fontSize: 9, cellPadding: 2 },
    headStyles: { fillColor: AZUL },
  });
}

const DIREITA = { halign: "right" } as const;

function tabelaMesAMes(tabela: Tabela, d: DadosDaMemoria, startY: number): number {
  return tabela({
    startY,
    head: [COLUNAS_DA_MEMORIA],
    body: linhasEmTexto(d),
    theme: "grid",
    styles: { fontSize: 7.5, cellPadding: 1.2 },
    headStyles: { fillColor: AZUL, fontSize: 8 },
    columnStyles: { 1: DIREITA, 2: DIREITA, 3: DIREITA, 4: DIREITA },
  });
}

function titulo(doc: jsPDF, texto: string, y: number): void {
  doc.setFont("helvetica", "bold");
  doc.setFontSize(10);
  doc.setTextColor(...AZUL);
  doc.text(texto, MARGEM, y);
}

function cabecalho(doc: jsPDF, d: DadosDaMemoria): number {
  doc.setFont("helvetica", "bold");
  doc.setFontSize(14);
  doc.setTextColor(...AZUL);
  doc.text("MEMÓRIA DE CÁLCULO", MARGEM, 20);
  doc.setFont("helvetica", "normal");
  doc.setFontSize(10);
  doc.setTextColor(80, 90, 105);
  doc.text("Parcelas em atraso de benefício previdenciário", MARGEM, 26);
  doc.text(d.escritorio, MARGEM, 31);
  return 34;
}

function total(doc: jsPDF, d: DadosDaMemoria, y: number): number {
  doc.setFillColor(238, 244, 251);
  doc.roundedRect(MARGEM, y, 182, 22, 2, 2, "F");
  doc.setFont("helvetica", "bold");
  doc.setFontSize(11);
  doc.setTextColor(...AZUL);
  doc.text("TOTAL DEVIDO", MARGEM + 4, y + 8);
  doc.setFontSize(15);
  doc.text(dinheiro(d.resultado.totalDevidoCentavos), MARGEM + 4, y + 17);
  doc.setFont("helvetica", "normal");
  doc.setFontSize(8);
  doc.setTextColor(80, 90, 105);
  doc.text(textoDoEnquadramento(d.resultado), MARGEM + 70, y + 17);
  return y + 28;
}

function composicao(d: DadosDaMemoria): string[][] {
  const r = d.resultado;
  return [
    ["Soma das parcelas (valores originais)", dinheiro(r.somaOriginalCentavos)],
    ["Correção monetária", dinheiro(r.somaCorrecaoCentavos)],
    ["Juros de mora", dinheiro(r.somaJurosCentavos)],
    ["Subtotal", dinheiro(r.totalBrutoCentavos)],
    ["(–) Já recebido", dinheiro(r.jaRecebidoCentavos)],
    ["TOTAL", dinheiro(r.totalDevidoCentavos)],
  ];
}

function criterios(doc: jsPDF, d: DadosDaMemoria, inicio: number): void {
  let y = inicio;
  if (y > 250) {
    doc.addPage();
    y = 20;
  }
  titulo(doc, "CRITÉRIOS APLICADOS", y);
  y += 6;
  doc.setFont("helvetica", "normal");
  doc.setFontSize(8);
  doc.setTextColor(40, 50, 65);
  for (const f of d.resultado.fundamentos) {
    const quebrado: string[] = doc.splitTextToSize(`• ${f}`, 180);
    if (y > 275) {
      doc.addPage();
      y = 20;
    }
    doc.text(quebrado, MARGEM, y);
    y += quebrado.length * 4;
  }
  doc.setFontSize(7.5);
  doc.setTextColor(120, 130, 145);
  doc.text(doc.splitTextToSize(rodape(d), 180), MARGEM, y + 4);
}
