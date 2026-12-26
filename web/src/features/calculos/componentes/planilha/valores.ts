import type { CampoDoCalculo, TipoDeCalculo } from "../../api/planilha";
import { dataBr, mesNumerico, mesSeguinte, moedaDaApi, numeroDaApi } from "../../formatacao";

/*
 * O formulário guarda o que a pessoa vê (R$ 1.234,56, 31/01/2024, 01/2024) e só converte para o
 * texto exato do contrato ("1234.56", "2024-01-31", "2024-01") na hora de enviar.
 */
export type ValorSimples = string | boolean;
export type Linha = Record<string, ValorSimples>;
export type Valor = ValorSimples | Linha[];
export type Valores = Record<string, Valor>;
export type Erros = Record<string, string>;

export function camposDo(tipo: TipoDeCalculo): CampoDoCalculo[] {
  return tipo.grupos.filter((g) => g.chave !== "observacoes").flatMap((g) => g.campos);
}

function textoDe(v: unknown): string {
  return typeof v === "string" || typeof v === "number" ? String(v) : "";
}

function simplesDaApi(campo: CampoDoCalculo, v: unknown): ValorSimples {
  if (campo.tipo === "booleano") return v === true;
  const t = textoDe(v);
  if (t === "") return "";
  if (campo.tipo === "moeda") return moedaDaApi(t);
  if (campo.tipo === "decimal" || campo.tipo === "percentual") return numeroDaApi(t);
  if (campo.tipo === "data") return dataBr(t);
  if (campo.tipo === "mes") return mesNumerico(t);
  return t;
}

function linhaDaApi(itens: CampoDoCalculo[], v: unknown): Linha {
  const obj = typeof v === "object" && v !== null ? v : {};
  const linha: Linha = {};
  for (const item of itens) linha[item.chave] = simplesDaApi(item, Reflect.get(obj, item.chave));
  return linha;
}

export function linhaVazia(campo: CampoDoCalculo): Linha {
  return linhaDaApi(
    campo.itens ?? [],
    Object.fromEntries((campo.itens ?? []).map((i) => [i.chave, i.padrao])),
  );
}

// valor gravado (ou o padrão do catálogo) -> valor da tela
export function valorDaApi(campo: CampoDoCalculo, v: unknown): Valor {
  if (campo.tipo !== "lista") return simplesDaApi(campo, v);
  return Array.isArray(v) ? v.map((linha) => linhaDaApi(campo.itens ?? [], linha)) : [];
}

export function valoresIniciais(tipo: TipoDeCalculo, gravado: object = {}): Valores {
  const valores: Valores = {};
  for (const campo of camposDo(tipo)) {
    const v: unknown = campo.chave in gravado ? Reflect.get(gravado, campo.chave) : campo.padrao;
    valores[campo.chave] = valorDaApi(campo, v);
  }
  return valores;
}

// cenário 5: a condição falsa esconde o campo, e o valor dele não vai
export function visivel(campo: CampoDoCalculo, valores: Valores | Linha): boolean {
  if (campo.condicao === undefined) return true;
  const atual = valores[campo.condicao.campo];
  if (atual === undefined || Array.isArray(atual)) return false;
  return campo.condicao.valores.includes(String(atual));
}

// "Adicionar linha" numa lista por competência já traz o mês seguinte ao da última linha
export function novaLinha(campo: CampoDoCalculo, linhas: Linha[]): Linha {
  const linha = linhaVazia(campo);
  const mes = (campo.itens ?? []).find((i) => i.tipo === "mes");
  const anterior = mes === undefined ? undefined : linhas.at(-1)?.[mes.chave];
  if (mes === undefined || typeof anterior !== "string") return linha;
  const seguinte = mesSeguinte(anterior);
  return seguinte === null ? linha : { ...linha, [mes.chave]: seguinte };
}
