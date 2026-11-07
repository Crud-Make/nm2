import type { components } from "@/api/esquema";

// a pergunta como a página pública recebe (sem destino); o editor do ClickNM usa o mesmo formato na prévia
export type PerguntaDaPagina = components["schemas"]["FormularioPublico"]["perguntas"][number];
export type TipoDePergunta = components["schemas"]["TipoPerguntaFormulario"];
export type Valor = string | string[];
export type Respostas = Readonly<Record<string, Valor>>;
export type RespostaEnviada = components["schemas"]["EnvioFormulario"]["respostas"][number];

function vazio(valor: Valor | undefined) {
  if (valor === undefined) return true;
  return Array.isArray(valor) ? valor.length === 0 : valor.trim() === "";
}

// mostrarSe olha a resposta de uma pergunta de escolha: única (texto) ou várias (lista)
export function visivel(p: PerguntaDaPagina, respostas: Respostas): boolean {
  if (p.mostrarSe === undefined) return true;
  const valor = respostas[p.mostrarSe.perguntaId];
  if (valor === undefined) return false;
  return Array.isArray(valor) ? valor.includes(p.mostrarSe.igual) : valor === p.mostrarSe.igual;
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

function valorEnviado(p: PerguntaDaPagina, valor: Valor): RespostaEnviada["valor"] {
  if (p.tipo === "numero" && typeof valor === "string") return Number(valor.replace(",", "."));
  return typeof valor === "string" ? valor.trim() : valor;
}

// só vai o que está visível e respondido; a escondida é descartada (o servidor também descarta)
export function paraEnvio(
  perguntas: readonly PerguntaDaPagina[],
  respostas: Respostas,
): RespostaEnviada[] {
  return perguntas.flatMap((p) => {
    const valor = respostas[p.id];
    if (!respondivel(p, respostas) || valor === undefined || vazio(valor)) return [];
    return [{ perguntaId: p.id, valor: valorEnviado(p, valor) }];
  });
}
