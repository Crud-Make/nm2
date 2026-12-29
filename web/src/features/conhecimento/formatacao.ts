import { ehStatus, ErroDaApi } from "@/api/erro";

import type { Material } from "./api/conhecimento";

export const TIPOS: Record<Material["tipo"], string> = {
  faq: "FAQ",
  documento: "Documento",
};

const ESTADOS: Record<Material["estado"], string> = {
  indexando: "Lendo o material…",
  pronta: "Pronta para o Caco",
  sem_texto: "Sem texto para ler",
  sem_credencial: "Parada: falta a chave do provedor",
  falhou: "Não deu para ler",
  arquivada: "Arquivada",
};

// frase do estado + o motivo que a API manda, quando houver
export function estadoEmFrase(material: Material): {
  frase: string;
  motivo?: string;
} {
  return { frase: ESTADOS[material.estado], motivo: material.motivo };
}

const SITUACOES: Record<Material["situacao"], string> = {
  oficial: "Oficial",
  historica: "Histórica",
  nao_validada: "Não validada",
};

// a data vem "aaaa-mm-dd", sem hora: trocar a ordem evita o fuso do navegador
export const dia = (data: string) => data.split("-").reverse().join("/");

const soDia = new Intl.DateTimeFormat("pt-BR", { timeZone: "America/Sao_Paulo" });

export const diaDoMomento = (momento: string) => soDia.format(new Date(momento));

export function situacaoEmFrase({ situacao, valeAte }: Material): string {
  if (valeAte === undefined) return SITUACOES[situacao];
  return situacao === "historica"
    ? `Histórica, valeu até ${dia(valeAte)}`
    : `${SITUACOES[situacao]}, vale até ${dia(valeAte)}`;
}

// pronta com motivo é a lida em parte
export function podeIndexarDeNovo(material: Material): boolean {
  return (
    material.estado === "falhou" ||
    material.estado === "sem_credencial" ||
    (material.estado === "pronta" && Boolean(material.motivo))
  );
}

// documento enviado como arquivo não troca o texto pela tela (409 da API)
export function podeEditarTexto(material: Material): boolean {
  return material.nomeArquivo === undefined;
}

const data = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

export function dataNoAr(material: Material): string {
  return material.indexadaEm === undefined ? "—" : data.format(new Date(material.indexadaEm));
}

export function nota(valor: number): string {
  return valor.toLocaleString("pt-BR", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

// 409, 413 e 422 trazem a frase da API; o resto vira uma frase genérica
export function mensagemDoErro(erro: Error, padrao: string): string {
  if (ehStatus(erro, 403)) return "Só um admin muda os materiais.";
  if (erro instanceof ErroDaApi && [409, 413, 422].includes(erro.status) && erro.titulo) {
    return erro.titulo;
  }
  if (ehStatus(erro, 413)) return "O arquivo é grande demais para o servidor.";
  return padrao;
}
