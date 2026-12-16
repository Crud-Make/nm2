import { ehStatus, ErroDaApi } from "@/api/erro";

import type { Material } from "./api/conhecimento";

export const LIMITE_MB = 20;
export const LIMITE_BYTES = LIMITE_MB * 1024 * 1024;
export const EXTENSOES = [
  ".pdf",
  ".md",
  ".txt",
  ".jpg",
  ".jpeg",
  ".png",
  ".webp",
  ".gif",
  ".mp3",
  ".m4a",
  ".ogg",
  ".wav",
  ".webm",
  ".flac",
  ".mp4",
] as const;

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

export function podeIndexarDeNovo(material: Material): boolean {
  return material.estado === "falhou" || material.estado === "sem_credencial";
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
  return material.indexadaEm === undefined
    ? "—"
    : data.format(new Date(material.indexadaEm));
}

export function nota(valor: number): string {
  return valor.toLocaleString("pt-BR", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

// erro de arquivo checado antes de enviar: tamanho e extensão
export function problemaDoArquivo(arquivo: File): string | undefined {
  if (arquivo.size > LIMITE_BYTES) return `O arquivo passa de ${LIMITE_MB} MB.`;
  const nome = arquivo.name.toLowerCase();
  if (!EXTENSOES.some((ext) => nome.endsWith(ext))) {
    return "Aceita PDF, MD, TXT, foto (JPG, PNG, WebP) ou áudio (MP3, M4A, OGG, WAV). Salve o Word ou a planilha em PDF ou TXT.";
  }
  return undefined;
}

// 409, 413 e 422 trazem a frase da API; o resto vira uma frase genérica
export function mensagemDoErro(erro: Error, padrao: string): string {
  if (ehStatus(erro, 403)) return "Só um admin muda os materiais.";
  if (
    erro instanceof ErroDaApi &&
    [409, 413, 422].includes(erro.status) &&
    erro.titulo
  ) {
    return erro.titulo;
  }
  if (ehStatus(erro, 413)) return `O material passa de ${LIMITE_MB} MB.`;
  return padrao;
}
