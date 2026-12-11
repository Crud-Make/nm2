import type { RespostaRapida } from "../api/respostas-rapidas";

const VARIAVEL = /\{\{\s*(nome|primeiro_nome)\s*\}\}/gi;
// o rótulo que a API devolve para contato sem nome (contrato, ConversaResumo.contato.nome)
const SEM_NOME = /^cliente do (whatsapp|instagram)$/i;
// identificador técnico do canal, como "Contato 5431@lid" ou só o número (spec 059, regra 7)
const TECNICO = /@|^contato\s+\S*\d|^[\d\s()+-]+$/i;

// "/doc" abre o menu com o termo "doc"; texto com espaço ou que não começa em "/" não abre (regra 1)
export function termoDoMenu(texto: string): string | null {
  return /^\/\S*$/.test(texto) ? texto.slice(1) : null;
}

export function filtrarRespostas(
  respostas: RespostaRapida[],
  termo: string,
): RespostaRapida[] {
  const busca = termo.toLocaleLowerCase("pt-BR");
  return respostas.filter(
    (r) =>
      r.titulo.toLocaleLowerCase("pt-BR").includes(busca) ||
      (r.atalho?.toLocaleLowerCase("pt-BR").includes(busca) ?? false),
  );
}

// nome que pode ir ao cliente; undefined quando a conversa não tem nome de verdade
export function nomeParaResposta(nomeDoContato: string): string | undefined {
  const nome = nomeDoContato.trim();
  if (nome === "" || SEM_NOME.test(nome) || TECNICO.test(nome))
    return undefined;
  return nome;
}

// troca {{nome}} e {{primeiro_nome}}; sem nome, o literal fica e faltouNome avisa (regras 6 e 8)
export function trocarVariaveis(
  texto: string,
  nome: string | undefined,
): { texto: string; faltouNome: boolean } {
  let faltouNome = false;
  const trocado = texto.replace(VARIAVEL, (literal, variavel: string) => {
    if (nome === undefined) {
      faltouNome = true;
      return literal;
    }
    return variavel.toLowerCase() === "nome"
      ? nome
      : (nome.split(/\s+/)[0] ?? nome);
  });
  return { texto: trocado, faltouNome };
}

export function temVariavelDeNome(texto: string): boolean {
  return new RegExp(VARIAVEL.source, "i").test(texto);
}
