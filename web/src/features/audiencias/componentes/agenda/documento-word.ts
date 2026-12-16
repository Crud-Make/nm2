import { RODAPE, type Documento } from "./documento";

type Docx = typeof import("docx");

const MARINHO = "0F2A4A";
const CINZA = "4A6382";

function conteudo(docx: Docx, d: Documento) {
  const { Paragraph, TextRun, HeadingLevel } = docx;
  const p = d.preparo;
  return [
    new Paragraph({
      heading: HeadingLevel.HEADING_1,
      children: [new TextRun({ text: p.titulo, bold: true, color: MARINHO, size: 32 })],
    }),
    ...d.cabecalho.map(
      ([rotulo, valor]) =>
        new Paragraph({
          children: [
            new TextRun({ text: `${rotulo}: `, bold: true, color: CINZA, size: 20 }),
            new TextRun({ text: valor, color: CINZA, size: 20 }),
          ],
        }),
    ),
    new Paragraph({ text: "" }),
    ...p.paragrafos.map((t) => new Paragraph({ text: t, spacing: { after: 160 } })),
    ...p.blocos.flatMap((b) => [
      new Paragraph({
        heading: HeadingLevel.HEADING_2,
        children: [new TextRun({ text: b.titulo, bold: true, color: MARINHO, size: 24 })],
      }),
      ...b.itens.map((item) => new Paragraph({ text: item, bullet: { level: 0 } })),
    ]),
    ...(p.aviso === null
      ? []
      : [
          new Paragraph({
            children: [new TextRun({ text: p.aviso, italics: true, color: CINZA })],
          }),
        ]),
  ];
}

// docx só carrega quando a pessoa pede o Word (decisão 021)
export async function documentoEmWord(d: Documento): Promise<Blob> {
  const docx = await import("docx");
  const rodape = new docx.Footer({
    children: [
      new docx.Paragraph({
        children: [new docx.TextRun({ text: RODAPE, size: 16, color: CINZA, italics: true })],
      }),
    ],
  });
  const doc = new docx.Document({
    sections: [{ footers: { default: rodape }, children: conteudo(docx, d) }],
  });
  return docx.Packer.toBlob(doc);
}
