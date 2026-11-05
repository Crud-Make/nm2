// o que cada marcador vira; os do cliente só se sabem na hora de cobrar, por isso a prévia mostra o nome do campo
export const MARCADORES = [
  { chave: "{nome}", oQueE: "nome do cliente" },
  { chave: "{escritorio}", oQueE: "nome do escritório" },
  { chave: "{parcela}", oQueE: "número da parcela" },
  { chave: "{valor}", oQueE: "valor da parcela" },
  { chave: "{situacao}", oQueE: "vence em ou venceu em" },
  { chave: "{pix_tipo}", oQueE: "tipo da chave PIX" },
  { chave: "{pix_chave}", oQueE: "chave PIX" },
  { chave: "{favorecido}", oQueE: "favorecido do PIX" },
  { chave: "{banco}", oQueE: "banco do PIX" },
] as const;

export interface DadosDaPrevia {
  escritorioNome: string;
  pixTipo: string;
  pixChave: string;
  pixFavorecido: string;
  pixBanco: string;
}

// troca os marcadores do escritório pelos dados digitados; linha com marcador sem dado sai da mensagem
export function previaDaCobranca(modelo: string, d: DadosDaPrevia): string {
  const doEscritorio: Record<string, string> = {
    "{escritorio}": d.escritorioNome.trim(),
    "{pix_tipo}": d.pixTipo.trim(),
    "{pix_chave}": d.pixChave.trim(),
    "{favorecido}": d.pixFavorecido.trim(),
    "{banco}": d.pixBanco.trim(),
  };
  const linhas: string[] = [];
  for (const linha of modelo.split("\n")) {
    let saida = linha;
    let falta = false;
    for (const m of MARCADORES) {
      if (!saida.includes(m.chave)) continue;
      const valor = doEscritorio[m.chave] ?? `[${m.oQueE}]`;
      if (valor === "") falta = true;
      saida = saida.split(m.chave).join(valor);
    }
    if (!falta) linhas.push(saida);
  }
  return linhas.join("\n");
}
