import { ehStatus, ErroDaApi } from "@/api/erro";

import type { Agente, Papel } from "./api/agentes";

// nome e função de cada papel do sistema na língua do escritório; a tela nunca escreve "IA" (spec 003)
const PAPEIS: Record<Exclude<Papel, "criado">, { nome: string; funcao: string }> = {
  atendimento: {
    nome: "Atendimento automático",
    funcao:
      "Responde o cliente no WhatsApp e no Instagram e passa ao advogado o que precisa de pessoa.",
  },
  operador: {
    nome: "Organização da ficha",
    funcao:
      "Escreve o resumo e os compromissos de cada conversa e preenche o nome do cliente quando ele diz.",
  },
  leitor_movimentacoes: {
    nome: "Leitor de movimentações",
    funcao:
      "Lê cada movimentação que chega, resume para a equipe e para o cliente e marca o prazo escrito no texto. Não fala com ninguém.",
  },
  aviso_cliente: {
    nome: "Aviso ao cliente",
    funcao:
      "Manda ao cliente, das 8 h às 20 h em dia útil, o resumo de cada movimentação lida. Sentença e decisão de mérito ficam para o advogado.",
  },
};

// o agente criado se apresenta pelo cadastro dele (spec 029)
export function identificacao(agente: Agente): { nome: string; funcao: string } {
  if (agente.papel !== "criado") return PAPEIS[agente.papel];
  return { nome: agente.nome ?? "Agente sem nome", funcao: agente.assunto ?? "" };
}

// quem conversa com o cliente tem palavras de passar a pessoa e o Testar (spec 029, cenários 2 e 4)
export const temPalavras = (papel: Papel) => papel === "atendimento" || papel === "criado";

// o Aviso ao cliente manda o que o Leitor leu: só liga com o Leitor ligado (spec 026, cenário 37; o servidor confere)
export function precisaDoLeitor(papel: Papel, agentes: { papel: Papel; ligado: boolean }[]) {
  if (papel !== "aviso_cliente") return false;
  return agentes.find((a) => a.papel === "leitor_movimentacoes")?.ligado !== true;
}

// mesma régua do servidor (contrato: minLength/maxLength, contados em caracteres, não em bytes)
export const INSTRUCOES_MIN = 10;
export const INSTRUCOES_MAX = 20_000;
export const PALAVRAS_MAX = 20;
export const PALAVRA_MAX = 60;
export const MENSAGEM_DE_TESTE_MAX = 2_000;
export const NOME_MAX = 60;
export const ASSUNTO_MAX = 300;
export const EXEMPLOS_MIN = 3;
export const EXEMPLOS_MAX = 10;
export const EXEMPLO_MAX = 500;

export const contarCaracteres = (texto: string) => Array.from(texto).length;

const numero = new Intl.NumberFormat("pt-BR");
export const formatarNumero = (valor: number) => numero.format(valor);

// sem base de cálculo no período o servidor omite o campo: a tela diz "sem dado", nunca 0 (spec 052)
export const SEM_DADO = "sem dado";

export function formatarSegundos(valor: number | undefined): string {
  if (valor === undefined) return SEM_DADO;
  const total = Math.round(valor);
  if (total < 60) return `${total} s`;
  const minutos = Math.floor(total / 60);
  const resto = total % 60;
  return resto === 0 ? `${numero.format(minutos)} min` : `${numero.format(minutos)} min ${resto} s`;
}

export const formatarPercentual = (valor: number | undefined): string =>
  valor === undefined ? SEM_DADO : `${Math.round(valor)}%`;

const dataHora = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
  timeZone: "America/Sao_Paulo",
});
export const formatarDataHora = (iso: string) => dataHora.format(new Date(iso)).replace(",", "");

// o 400 começa pelo campo ("instrucoes: de 10 a 20000 caracteres"); a tela troca pelo nome do escritório
const CAMPOS: Record<string, string> = {
  instrucoes: "Instruções",
  palavras: "Palavras",
  nome: "Nome",
  assunto: "Do que ele trata",
  exemplos: "Exemplos",
  numeros: "Onde atende",
};

function semNomeTecnico(titulo: string): string {
  const [campo, ...resto] = titulo.split(": ");
  const nome = campo === undefined ? undefined : CAMPOS[campo];
  return nome === undefined || resto.length === 0 ? titulo : `${nome}: ${resto.join(": ")}`;
}

interface TextosDoErro {
  // quando o status não traz motivo próprio
  padrao: string;
  // texto da tela para um status, no lugar do title do servidor
  porStatus?: Partial<Record<number, string>>;
}

// um texto por falha: 403 é sempre o mesmo; 409 e 400 trazem no title o que impede
// (ex.: "Conecte um canal antes de publicar"); o resto usa o texto da tela
export function mensagemDoErro(erro: Error, { padrao, porStatus = {} }: TextosDoErro): string {
  if (ehStatus(erro, 403)) return "Só um admin muda o agente.";
  if (!(erro instanceof ErroDaApi)) return padrao;
  const daTela = porStatus[erro.status];
  if (daTela !== undefined) return daTela;
  if (erro.titulo === undefined) return padrao;
  if (erro.status === 409) return erro.titulo;
  if (erro.status === 400) return semNomeTecnico(erro.titulo);
  return padrao;
}
