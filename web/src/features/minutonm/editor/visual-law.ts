import { Mark, Node, mergeAttributes } from "@tiptap/react";

// Visual Law (spec 066-G): caixa destacada com os pontos principais; no .docx vira tabela sombreada
export const QuadroResumo = Node.create({
  name: "quadroResumo",
  group: "block",
  content: "block+",
  defining: true,
  parseHTML() {
    return [{ tag: "div[data-quadro-resumo]" }];
  },
  renderHTML({ HTMLAttributes }) {
    return [
      "div",
      mergeAttributes(HTMLAttributes, {
        "data-quadro-resumo": "",
        class: "quadro-resumo",
      }),
      0,
    ];
  },
});

// destaque de trecho; no .docx vira realce amarelo
export const Destaque = Mark.create({
  name: "destaque",
  parseHTML() {
    return [{ tag: "mark" }];
  },
  renderHTML({ HTMLAttributes }) {
    return ["mark", mergeAttributes(HTMLAttributes, { class: "destaque" }), 0];
  },
});

const texto = (t: string) => ({ type: "text", text: t });
const paragrafo = (t: string) => ({
  type: "paragraph",
  content: t ? [texto(t)] : [],
});

// "- ponto" por linha vira o quadro-resumo com título e lista
export function quadroDe(resposta: string) {
  const pontos = resposta
    .split("\n")
    .map((l) => l.replace(/^\s*[-*•]\s*/, "").trim())
    .filter(Boolean);
  return {
    type: "quadroResumo",
    content: [
      {
        type: "paragraph",
        content: [{ ...texto("Quadro-resumo"), marks: [{ type: "bold" }] }],
      },
      {
        type: "bulletList",
        content: pontos.map((p) => ({
          type: "listItem",
          content: [paragrafo(p)],
        })),
      },
    ],
  };
}

// "data | fato" por linha vira a tabela de 2 colunas; null quando a IA não achou fato datado
export function linhaDoTempoDe(resposta: string) {
  const linhas = resposta
    .split("\n")
    .map((l) => l.split("|").map((c) => c.trim()))
    .filter((c) => c.length >= 2 && c[0] !== "");
  if (linhas.length === 0) return null;
  const celula = (tipo: string, t: string) => ({
    type: tipo,
    content: [paragrafo(t)],
  });
  return {
    type: "table",
    content: [
      {
        type: "tableRow",
        content: [celula("tableHeader", "Data"), celula("tableHeader", "Fato")],
      },
      ...linhas.map(([data, ...fato]) => ({
        type: "tableRow",
        content: [
          celula("tableCell", data ?? ""),
          celula("tableCell", fato.join(" | ")),
        ],
      })),
    ],
  };
}
