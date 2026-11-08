import type { components } from "@/api/esquema";

// a pergunta como a página pública recebe (sem destino); o editor do ClickNM usa o mesmo formato na prévia
export type PerguntaDaPagina = components["schemas"]["FormularioPublico"]["perguntas"][number];
export type TipoDePergunta = components["schemas"]["TipoPerguntaFormulario"];
// texto, a lista (várias escolhas, pessoas) ou o arquivo (arquivo, assinatura)
export type Valor = string | string[] | File;
export type Respostas = Readonly<Record<string, Valor>>;
export type RespostaEnviada = components["schemas"]["EnvioFormulario"]["respostas"][number];

export interface EnvioMontado {
  respostas: RespostaEnviada[];
  // na ordem do arquivoIndice das respostas
  arquivos: File[];
}

function vazio(valor: Valor | undefined) {
  if (valor === undefined) return true;
  if (valor instanceof File) return false;
  return Array.isArray(valor) ? valor.length === 0 : valor.trim() === "";
}

export const paginaDe = (p: PerguntaDaPagina) => p.pagina ?? 0;

// mostrarSe olha a resposta de uma pergunta de escolha: única (texto) ou várias (lista)
export function visivel(p: PerguntaDaPagina, respostas: Respostas): boolean {
  if (p.mostrarSe === undefined) return true;
  const valor = respostas[p.mostrarSe.perguntaId];
  if (valor === undefined || valor instanceof File) return false;
  return Array.isArray(valor) ? valor.includes(p.mostrarSe.igual) : valor === p.mostrarSe.igual;
}

// as páginas com alguma pergunta visível, em ordem; sem pergunta, uma página só
export function paginasVisiveis(perguntas: readonly PerguntaDaPagina[], respostas: Respostas) {
  const usadas = new Set(perguntas.filter((p) => visivel(p, respostas)).map(paginaDe));
  return usadas.size === 0 ? [0] : [...usadas].toSorted((a, b) => a - b);
}

function respondivel(p: PerguntaDaPagina, respostas: Respostas) {
  return p.tipo !== "informacao" && visivel(p, respostas);
}

// a primeira obrigatória visível sem resposta; o servidor confere de novo (422 com o id)
export function primeiraFaltando(
  perguntas: readonly PerguntaDaPagina[],
  respostas: Respostas,
): string | undefined {
  return perguntas.find((p) => respondivel(p, respostas) && p.obrigatoria && vazio(respostas[p.id]))
    ?.id;
}

function valorEnviado(p: PerguntaDaPagina, valor: string | string[]): RespostaEnviada["valor"] {
  if (p.tipo === "numero" && typeof valor === "string") return Number(valor.replace(",", "."));
  return typeof valor === "string" ? valor.trim() : valor;
}

// só vai o que está visível e respondido; a escondida é descartada (o servidor também descarta).
// O arquivo vai à parte e a resposta aponta a posição dele (arquivoIndice).
export function paraEnvio(
  perguntas: readonly PerguntaDaPagina[],
  respostas: Respostas,
): EnvioMontado {
  const arquivos: File[] = [];
  const lista = perguntas.flatMap((p): RespostaEnviada[] => {
    const valor = respostas[p.id];
    if (!respondivel(p, respostas) || valor === undefined || vazio(valor)) return [];
    if (!(valor instanceof File)) return [{ perguntaId: p.id, valor: valorEnviado(p, valor) }];
    arquivos.push(valor);
    return [{ perguntaId: p.id, arquivoIndice: arquivos.length - 1 }];
  });
  return { respostas: lista, arquivos };
}
