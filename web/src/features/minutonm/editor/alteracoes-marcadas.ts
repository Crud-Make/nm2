import type { Node as NoDoProseMirror } from "@tiptap/pm/model";
import { Plugin, PluginKey } from "@tiptap/pm/state";
import { Decoration, DecorationSet } from "@tiptap/pm/view";
import { Extension, type Editor } from "@tiptap/react";

export interface Marcada {
  id: string;
  paragrafo?: number;
  antes: string;
  depois: string;
}

interface Bloco {
  no: NoDoProseMirror;
  inicio: number;
}

interface Estado {
  marcadas: Marcada[];
  decoracoes: DecorationSet;
}

const chave = new PluginKey<Estado>("alteracoesMarcadas");

// parágrafos na ordem do documento, como o servidor numera (1 em diante)
function blocosDe(doc: NoDoProseMirror): Bloco[] {
  const blocos: Bloco[] = [];
  doc.descendants((no, posicao) => {
    if (!no.isTextblock) return true;
    blocos.push({ no, inicio: posicao + 1 });
    return false;
  });
  return blocos;
}

// troca o deslocamento no texto do parágrafo pela posição no documento (quebra de linha ocupa posição, não texto)
function posicaoNoBloco({ no, inicio }: Bloco, deslocamento: number): number {
  let texto = 0;
  let posicao = inicio;
  for (let i = 0; i < no.childCount; i++) {
    const filho = no.child(i);
    const tamanho = filho.isText ? (filho.text ?? "").length : 0;
    if (filho.isText && texto + tamanho >= deslocamento)
      return posicao + deslocamento - texto;
    texto += tamanho;
    posicao += filho.nodeSize;
  }
  return posicao;
}

// procura o trecho no parágrafo indicado; se o texto andou, no primeiro parágrafo que o tiver
function achar(
  blocos: Bloco[],
  m: Marcada,
): { de: number; ate: number } | null {
  const indicado =
    m.paragrafo === undefined ? undefined : blocos[m.paragrafo - 1];
  if (m.antes === "") {
    if (indicado === undefined) return null;
    const fim = indicado.inicio + indicado.no.content.size;
    return { de: fim, ate: fim };
  }
  const candidatos = indicado === undefined ? blocos : [indicado, ...blocos];
  for (const bloco of candidatos) {
    const onde = bloco.no.textContent.indexOf(m.antes);
    if (onde >= 0) {
      return {
        de: posicaoNoBloco(bloco, onde),
        ate: posicaoNoBloco(bloco, onde + m.antes.length),
      };
    }
  }
  return null;
}

function inserido(texto: string): HTMLElement {
  const elemento = document.createElement("ins");
  elemento.className = "alteracao-inserida";
  elemento.textContent = texto;
  return elemento;
}

// só destaca na tela, como o controle de alterações do Word: o texto muda no servidor ao aceitar
function decorar(doc: NoDoProseMirror, marcadas: Marcada[]): DecorationSet {
  const blocos = blocosDe(doc);
  const decoracoes: Decoration[] = [];
  for (const m of marcadas) {
    const lugar = achar(blocos, m);
    if (lugar === null) continue;
    if (lugar.ate > lugar.de) {
      decoracoes.push(
        Decoration.inline(lugar.de, lugar.ate, {
          nodeName: "del",
          class: "alteracao-removida",
        }),
      );
    }
    if (m.depois !== "") {
      decoracoes.push(
        Decoration.widget(lugar.ate, () => inserido(m.depois), { key: m.id }),
      );
    }
  }
  return DecorationSet.create(doc, decoracoes);
}

export const AlteracoesMarcadas = Extension.create({
  name: "alteracoesMarcadas",
  addProseMirrorPlugins() {
    return [
      new Plugin<Estado>({
        key: chave,
        state: {
          init: (_, estado) => ({
            marcadas: [],
            decoracoes: DecorationSet.create(estado.doc, []),
          }),
          apply: (transacao, anterior) => {
            const novas = transacao.getMeta(chave) as Marcada[] | undefined;
            if (novas !== undefined) {
              return {
                marcadas: novas,
                decoracoes: decorar(transacao.doc, novas),
              };
            }
            if (!transacao.docChanged) return anterior;
            return {
              ...anterior,
              decoracoes: decorar(transacao.doc, anterior.marcadas),
            };
          },
        },
        props: {
          decorations: (estado) => chave.getState(estado)?.decoracoes,
        },
      }),
    ];
  },
});

export function marcarAlteracoes(editor: Editor, marcadas: Marcada[]) {
  editor.view.dispatch(editor.state.tr.setMeta(chave, marcadas));
}
