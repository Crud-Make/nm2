import { ErroDaApi } from "@/api/erro";
import type { Mensagem } from "@/api/tipos";

import type { Envio, EnvioNaTela } from "../api/envio";

function tipoDoArquivo(arquivo: File, voz: boolean): string {
  if (voz || arquivo.type.startsWith("audio/")) return "audio";
  if (arquivo.type.startsWith("image/")) return "imagem";
  if (arquivo.type.startsWith("video/")) return "video";
  return "documento";
}

// o title do Problem Details diz o que houve (409, 422); sem resposta da API, o balão só diz "Não enviada"
export function motivo(erro: Error | null): string | undefined {
  return erro instanceof ErroDaApi ? erro.titulo : undefined;
}

function conteudo(envio: Envio): Pick<Mensagem, "tipo" | "texto" | "midia"> {
  if (envio.tipo === "texto" || envio.tipo === "template") {
    return { tipo: "texto", texto: envio.texto };
  }
  const { arquivo, legenda, voz } = envio;
  const documento = tipoDoArquivo(arquivo, voz) === "documento";
  return {
    tipo: tipoDoArquivo(arquivo, voz),
    midia: {
      disponivel: false,
      mime: arquivo.type,
      tamanho: arquivo.size,
      nomeArquivo: documento ? arquivo.name : undefined,
      legenda,
      voz: voz || undefined,
    },
  };
}

// a mensagem aparece no fim na hora, com o relógio, antes da resposta da API (spec 005, cenário 9)
export function mensagemOtimista(item: EnvioNaTela): Mensagem {
  const falhou = item.status === "error";
  return {
    id: item.envio.chave,
    direcao: "enviada",
    autor: "humano",
    autorNome: item.envio.autorNome,
    status: falhou ? "falhou" : "enviando",
    erro: falhou ? motivo(item.erro) : undefined,
    enviadaEm: new Date(item.submittedAt).toISOString(),
    ...conteudo(item.envio),
  };
}

export function mensagensOtimistas(envios: EnvioNaTela[]): Mensagem[] {
  return envios
    .filter((item) => item.status === "pending" || item.status === "error")
    .toSorted((a, b) => a.submittedAt - b.submittedAt)
    .map(mensagemOtimista);
}

// reenviável: a que não chegou à API (id = chave) ou a que a Meta recusou (id real, status falhou)
export function enviosReenviaveis(envios: EnvioNaTela[]): Map<string, Envio> {
  const mapa = new Map<string, Envio>();
  for (const item of envios) {
    if (item.status === "error") mapa.set(item.envio.chave, item.envio);
    if (item.resposta?.status === "falhou") mapa.set(item.resposta.id, item.envio);
  }
  return mapa;
}
