import type { PreparoDaAudiencia } from "../../api/preparo-ia";
import { diaDe } from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";

export const RODAPE = "Preparado pelo Caco — revisar antes de usar";

const DATA_E_HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

export interface Documento {
  preparo: PreparoDaAudiencia;
  // pares rótulo e valor do cabeçalho do arquivo
  cabecalho: [string, string][];
  nome: string;
}

function semAcento(texto: string): string {
  return texto
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
}

// preparo-<cliente>-<aaaa-mm-dd>, com o dia da audiência em Brasília
export function nomeDoArquivo(a: AudienciaDaLista): string {
  return `preparo-${semAcento(a.cliente.nome) || "cliente"}-${diaDe(a.dataHora)}`;
}

export function montarDocumento(a: AudienciaDaLista, preparo: PreparoDaAudiencia): Documento {
  return {
    preparo,
    nome: nomeDoArquivo(a),
    cabecalho: [
      ["Cliente", a.cliente.nome],
      ["Processo", a.numeroProcesso ?? "Sem processo ligado"],
      ["Audiência", DATA_E_HORA.format(new Date(a.dataHora)).replace(",", " às")],
    ],
  };
}

export type Formato = "pdf" | "docx";

// gera o arquivo sem baixar (separado do download para poder testar); jspdf e docx só carregam aqui (decisão 021)
export async function gerarArquivo(
  a: AudienciaDaLista,
  p: PreparoDaAudiencia,
  formato: Formato,
): Promise<{ blob: Blob; nome: string }> {
  const doc = montarDocumento(a, p);
  const blob =
    formato === "pdf"
      ? await (await import("./documento-pdf")).documentoEmPdf(doc)
      : await (await import("./documento-word")).documentoEmWord(doc);
  return { blob, nome: `${doc.nome}.${formato}` };
}

export function baixar(blob: Blob, nome: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = nome;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
