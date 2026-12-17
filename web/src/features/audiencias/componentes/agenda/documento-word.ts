import { RODAPE, type Documento } from "./documento";

type Docx = typeof import("docx");

// paleta da plataforma (spec 081): Royal Deep Blue nos títulos
const MARINHO = "001B7F";
const CINZA = "3D4B6E";

function cabecalho(docx: Docx, d: Documento) {
  const { Paragraph, TextRun, HeadingLevel } = docx;
  return [
    new Paragraph({
      heading: HeadingLevel.HEADING_1,
      children: [new TextRun({ text: d.preparo.titulo, bold: true, color: MARINHO, size: 32 })],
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
  ];
}

function conteudo(docx: Docx, d: Documento) {
  const { Paragraph, TextRun, HeadingLevel } = docx;
  const p = d.preparo;
  return [
    ...cabecalho(docx, d),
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
        children: [
          new docx.TextRun({
            text: RODAPE,
            size: 16,
            color: CINZA,
            italics: true,
          }),
        ],
      }),
    ],
  });
  const doc = new docx.Document({
    sections: [{ footers: { default: rodape }, children: conteudo(docx, d) }],
  });
  return docx.Packer.toBlob(doc);
}
