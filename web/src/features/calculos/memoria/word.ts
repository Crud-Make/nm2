import { dinheiro } from "../formatacao";
import {
  COLUNAS_DA_MEMORIA,
  linhasEmTexto,
  parametros,
  rodape,
  textoDoEnquadramento,
  type DadosDaMemoria,
} from "./dados";

type Docx = typeof import("docx");

export async function memoriaEmWord(d: DadosDaMemoria): Promise<Blob> {
  const docx = await import("docx");
  const doc = new docx.Document({ sections: [{ children: conteudo(docx, d) }] });
  return docx.Packer.toBlob(doc);
}

function tabelaDeParcelas(docx: Docx, d: DadosDaMemoria) {
  const { Paragraph, TextRun, TableRow, TableCell, AlignmentType } = docx;
  const celula = (texto: string, negrito: boolean, direita: boolean) =>
    new TableCell({
      children: [
        new Paragraph({
          children: [new TextRun({ text: texto, bold: negrito, size: 16 })],
          alignment: direita ? AlignmentType.RIGHT : AlignmentType.LEFT,
        }),
      ],
    });
  const linha = (valores: string[], negrito: boolean) =>
    new TableRow({ children: valores.map((t, i) => celula(t, negrito, i > 0)) });
  return new docx.Table({
    width: { size: 100, type: docx.WidthType.PERCENTAGE },
    rows: [linha(COLUNAS_DA_MEMORIA, true), ...linhasEmTexto(d).map((l) => linha(l, false))],
  });
}

function conteudo(docx: Docx, d: DadosDaMemoria) {
  const { Paragraph, TextRun, HeadingLevel } = docx;
  const r = d.resultado;
  const rotulado = (k: string, v: string) =>
    new Paragraph({ children: [new TextRun({ text: `${k}: `, bold: true }), new TextRun(v)] });
  const secao = (texto: string) => new Paragraph({ text: texto, heading: HeadingLevel.HEADING_2 });
  const vazio = () => new Paragraph({ text: "" });
  return [
    new Paragraph({ text: "MEMÓRIA DE CÁLCULO", heading: HeadingLevel.HEADING_1 }),
    new Paragraph({ text: "Parcelas em atraso de benefício previdenciário" }),
    new Paragraph({ text: d.escritorio }),
    vazio(),
    secao("PARÂMETROS"),
    ...parametros(d).map(([k, v]) => rotulado(k, v)),
    vazio(),
    secao("TOTAL DEVIDO"),
    new Paragraph({
      children: [new TextRun({ text: dinheiro(r.totalDevidoCentavos), bold: true, size: 32 })],
    }),
    new Paragraph({ text: `${textoDoEnquadramento(r)}.` }),
    vazio(),
    secao("DEMONSTRATIVO MÊS A MÊS"),
    tabelaDeParcelas(docx, d),
    vazio(),
    secao("CRITÉRIOS APLICADOS"),
    ...r.fundamentos.map((f) => new Paragraph({ text: `• ${f}` })),
    vazio(),
    new Paragraph({ children: [new TextRun({ text: rodape(d), size: 16, italics: true })] }),
  ];
}
