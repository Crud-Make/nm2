export type TipoDaLinha = "igual" | "tirada" | "acrescentada";

export interface LinhaDaDiferenca {
  tipo: TipoDaLinha;
  texto: string;
}

// texto vazio não tem linha nenhuma (split daria [""], uma linha vazia fantasma)
export const linhasDe = (texto: string): string[] => (texto === "" ? [] : texto.split("\n"));

// comum[i][j] = tamanho da maior subsequência comum entre antes[i..] e depois[j..]; fora da tabela é 0
type Tabela = number[][];
const celula = (comum: Tabela, i: number, j: number) => comum[i]?.[j] ?? 0;

function tabelaDaSubsequencia(antes: string[], depois: string[]): Tabela {
  const comum: Tabela = antes.map(() => new Array<number>(depois.length).fill(0));
  for (let i = antes.length - 1; i >= 0; i--) {
    const linha = comum[i] ?? [];
    for (let j = depois.length - 1; j >= 0; j--) {
      linha[j] =
        antes[i] === depois[j]
          ? celula(comum, i + 1, j + 1) + 1
          : Math.max(celula(comum, i + 1, j), celula(comum, i, j + 1));
    }
  }
  return comum;
}

// diferença por linha pela maior subsequência comum: o que não é comum foi tirado ou acrescentado;
// numa troca, a linha tirada vem antes da acrescentada
export function diferencaPorLinha(antes: string[], depois: string[]): LinhaDaDiferenca[] {
  const comum = tabelaDaSubsequencia(antes, depois);
  const saida: LinhaDaDiferenca[] = [];
  let i = 0;
  let j = 0;
  for (;;) {
    const a = antes[i];
    const d = depois[j];
    if (a === undefined && d === undefined) return saida;
    if (a !== undefined && a === d) {
      saida.push({ tipo: "igual", texto: a });
      i++;
      j++;
    } else if (
      a !== undefined &&
      (d === undefined || celula(comum, i + 1, j) >= celula(comum, i, j + 1))
    ) {
      saida.push({ tipo: "tirada", texto: a });
      i++;
    } else if (d !== undefined) {
      saida.push({ tipo: "acrescentada", texto: d });
      j++;
    }
  }
}
