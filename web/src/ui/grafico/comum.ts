// formato comum dos gráficos (decisão 026): categorias em {rotulo, valor, cor?}, tempo em séries de {x, y}
export interface Fatia {
  rotulo: string;
  valor: number;
  cor?: string;
}

export interface Serie {
  rotulo: string;
  cor?: string;
  pontos: { x: string; y: number }[];
}

export type Formatar = (valor: number) => string;

// azuis do tema (mesmos tokens do funil, definidos no claro e no escuro) e dois neutros no fim
const PALETA = [
  "var(--canal-acento)",
  "var(--funil-2)",
  "var(--funil-4)",
  "var(--funil-1)",
  "var(--funil-5)",
  "var(--funil-3)",
  "var(--muted-foreground)",
  "var(--texto-4)",
];

export const corDe = (indice: number, cor?: string) => cor ?? PALETA[indice % PALETA.length];

export const numero: Formatar = (v) => v.toLocaleString("pt-BR", { maximumFractionDigits: 2 });

export const cortar = (texto: string, maximo: number) =>
  texto.length > maximo ? `${texto.slice(0, maximo - 1)}…` : texto;

export const somar = (dados: readonly Fatia[]) =>
  dados.reduce((t, d) => t + Math.max(d.valor, 0), 0);

export const porcento = (parte: number, total: number) =>
  total > 0 ? `${Math.round((parte / total) * 100)}%` : "0%";

// onde cada parte começa e quanto ocupa, numa escala (a volta da rosca, os 100 da bateria)
export function partes(dados: readonly Fatia[], escala: number) {
  const total = somar(dados);
  const tamanhos = dados.map((d) => (total > 0 ? (Math.max(d.valor, 0) / total) * escala : 0));
  return tamanhos.map((tamanho, i) => ({
    inicio: tamanhos.slice(0, i).reduce((a, b) => a + b, 0),
    tamanho,
  }));
}
