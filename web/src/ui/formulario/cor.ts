// o texto que se lê sobre a cor do tema (#rrggbb): preto no claro, branco no escuro
export function textoSobre(cor: string): string {
  const [r, g, b] = [1, 3, 5].map((i) => Number.parseInt(cor.slice(i, i + 2), 16) / 255);
  const luz = 0.2126 * (r ?? 0) + 0.7152 * (g ?? 0) + 0.0722 * (b ?? 0);
  return luz > 0.55 ? "#111111" : "#ffffff";
}

// o estilo do botão na cor do tema; sem cor, o botão padrão
export function estiloDaCor(cor: string | undefined) {
  if (cor === undefined) return undefined;
  return { backgroundColor: cor, borderColor: cor, color: textoSobre(cor) };
}
