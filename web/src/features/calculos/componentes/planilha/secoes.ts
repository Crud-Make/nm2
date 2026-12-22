import type { CampoDoCalculo, TipoDeCalculo } from "../../api/planilha";
import { visivel, type Erros, type Linha, type Valores } from "./valores";

/*
 * As seções numeradas do formulário (design.md §2): 1 Processo (o vínculo), depois os grupos do
 * catálogo na ordem dele e, por último, Observações. Para cada uma, quantos obrigatórios estão
 * vazios e se há erro a corrigir; o painel usa isso para levar a pessoa direto ao campo.
 */
export type Secao = {
  chave: string;
  numero: number;
  titulo: string;
  campos: CampoDoCalculo[];
  vazios: string[];
  comErro: string[];
};

export const idDaSecao = (chave: string) => `secao-${chave}`;

const vazio = (v: unknown) => typeof v !== "string" || v.trim() === "";

function vaziosDaLinha(campo: CampoDoCalculo, linha: Linha, i: number): string[] {
  return (campo.itens ?? [])
    .filter((it) => it.obrigatorio && it.tipo !== "booleano" && visivel(it, linha))
    .filter((it) => vazio(linha[it.chave]))
    .map((it) => `calculo-${campo.chave}-${i}-${it.chave}`);
}

// ids dos campos obrigatórios ainda vazios (numa lista, as células de cada linha)
function vaziosDo(campo: CampoDoCalculo, valores: Valores): string[] {
  if (!visivel(campo, valores)) return [];
  const v = valores[campo.chave];
  if (campo.tipo === "lista") {
    const linhas = Array.isArray(v) ? v : [];
    if (campo.obrigatorio && linhas.length === 0) return [idDaSecao(campo.chave)];
    return linhas.flatMap((l, i) => vaziosDaLinha(campo, l, i));
  }
  if (!campo.obrigatorio || campo.tipo === "booleano") return [];
  return vazio(v) ? [`calculo-${campo.chave}`] : [];
}

// "recebidos[1].valor" -> "calculo-recebidos-1-valor"; "dib" -> "calculo-dib"
export function idDoCampo(chaveDoErro: string): string {
  const m = /^(\w+)\[(\d+)\]\.(\w+)$/.exec(chaveDoErro);
  if (m !== null) return `calculo-${m[1]}-${m[2]}-${m[3]}`;
  return `calculo-${chaveDoErro.split(/[[.]/)[0]}`;
}

const raiz = (chave: string) => chave.split(/[[.]/)[0] ?? chave;

export function secoesDo(tipo: TipoDeCalculo, valores: Valores, erros: Erros): Secao[] {
  const grupos = tipo.grupos.filter((g) => g.chave !== "observacoes");
  const chavesComErro = Object.keys(erros);
  const doGrupo = grupos.map((g) => {
    const chaves = new Set(g.campos.map((c) => c.chave));
    return {
      chave: g.chave,
      titulo: g.titulo,
      campos: g.campos,
      vazios: g.campos.flatMap((c) => vaziosDo(c, valores)),
      comErro: chavesComErro.filter((k) => chaves.has(raiz(k))),
    };
  });
  const todas = [
    { chave: "vinculo", titulo: "Processo", campos: [], vazios: [], comErro: [] },
    ...doGrupo,
    { chave: "observacoes", titulo: "Observações", campos: [], vazios: [], comErro: [] },
  ];
  return todas.map((s, i) => ({ ...s, numero: i + 1 }));
}

// leva ao campo (ou à seção, se o campo não está na tela) e põe o foco nele
export function irPara(id: string, secao?: string) {
  const alvo =
    document.getElementById(id) ?? (secao ? document.getElementById(idDaSecao(secao)) : null);
  if (alvo === null) return;
  alvo.scrollIntoView?.({ block: "center", behavior: "smooth" });
  if (alvo instanceof HTMLInputElement || alvo instanceof HTMLSelectElement) {
    alvo.focus({ preventScroll: true });
  }
}
