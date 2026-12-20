import type { CampoDoCalculo, TipoDeCalculo } from "../../api/planilha";
import { mesParaIso, numeroParaApi, paraIso } from "../../formatacao";
import { camposDo, visivel, type Erros, type Linha, type Valor, type Valores } from "./valores";

type Saida = { valor?: unknown; erro?: string };

const VAZIO = "Preencha este campo.";

function simplesParaApi(campo: CampoDoCalculo, v: Valor): Saida {
  if (campo.tipo === "booleano") return { valor: v === true };
  const t = typeof v === "string" ? v.trim() : "";
  if (t === "") return campo.obrigatorio ? { erro: VAZIO } : {};
  if (campo.tipo === "moeda" || campo.tipo === "decimal" || campo.tipo === "percentual") {
    return { valor: numeroParaApi(t) };
  }
  if (campo.tipo === "inteiro") {
    return /^-?\d+$/.test(t) ? { valor: Number(t) } : { erro: "Use só números inteiros." };
  }
  if (campo.tipo === "data") {
    const iso = paraIso(t);
    return iso === null ? { erro: "Data inválida; use dd/mm/aaaa." } : { valor: iso };
  }
  if (campo.tipo === "mes") {
    const iso = mesParaIso(t);
    return iso === null ? { erro: "Mês inválido; use mm/aaaa." } : { valor: iso };
  }
  return { valor: t };
}

function linhaParaApi(campo: CampoDoCalculo, linha: Linha, prefixo: string, erros: Erros) {
  const saida: Record<string, unknown> = {};
  for (const item of campo.itens ?? []) {
    if (!visivel(item, linha)) continue;
    const r = simplesParaApi(item, linha[item.chave] ?? "");
    if (r.erro !== undefined) erros[`${prefixo}.${item.chave}`] = r.erro;
    else if (r.valor !== undefined) saida[item.chave] = r.valor;
  }
  return saida;
}

function listaParaApi(campo: CampoDoCalculo, v: Valor, erros: Erros): Saida {
  const linhas = Array.isArray(v) ? v : [];
  if (linhas.length === 0) return campo.obrigatorio ? { erro: "Inclua pelo menos uma linha." } : {};
  return {
    valor: linhas.map((linha, i) => linhaParaApi(campo, linha, `${campo.chave}[${i}]`, erros)),
  };
}

// valores da tela -> formulario do contrato; os erros locais usam a mesma chave do 422 do servidor
export function montarFormulario(tipo: TipoDeCalculo, valores: Valores) {
  const formulario: Record<string, unknown> = {};
  const erros: Erros = {};
  for (const campo of camposDo(tipo)) {
    if (!visivel(campo, valores)) continue;
    const v = valores[campo.chave] ?? "";
    const r = campo.tipo === "lista" ? listaParaApi(campo, v, erros) : simplesParaApi(campo, v);
    if (r.erro !== undefined) erros[campo.chave] = r.erro;
    else if (r.valor !== undefined) formulario[campo.chave] = r.valor;
  }
  return { formulario, erros };
}
