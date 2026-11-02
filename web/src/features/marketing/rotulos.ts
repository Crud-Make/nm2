import type { components } from "@/api/esquema";

export type Conteudo = components["schemas"]["ConteudoMarketing"];
export type Situacao = components["schemas"]["SituacaoConteudo"];
export type Canal = components["schemas"]["CanalConteudo"];
export type Formato = components["schemas"]["FormatoConteudo"];

export const SITUACOES: Record<Situacao, string> = {
  ideia: "Ideia",
  em_producao: "Em produção",
  aguardando_revisao: "Aguardando conferência",
  publicado: "Publicado",
  arquivado: "Arquivado",
};

export const CANAIS: Record<Canal, string> = {
  instagram: "Instagram",
  facebook: "Facebook",
  youtube: "YouTube",
  tiktok: "TikTok",
  site: "Site",
  whatsapp: "WhatsApp",
  outro: "Outro",
};

export const FORMATOS: Record<Formato, string> = {
  post: "Post",
  reels: "Reels",
  story: "Story",
  video: "Vídeo",
  artigo: "Artigo",
  carrossel: "Carrossel",
  outro: "Outro",
};

export const ORDEM: readonly Situacao[] = [
  "ideia",
  "em_producao",
  "aguardando_revisao",
  "publicado",
  "arquivado",
];

// o PATCH só aceita estas saídas; publicado entra só pela conferência (spec 037, cenários 12 e 14)
export const PASSOS: Record<Situacao, readonly { para: Situacao; rotulo: string }[]> = {
  ideia: [{ para: "em_producao", rotulo: "Começar" }],
  em_producao: [
    { para: "aguardando_revisao", rotulo: "Pronto para conferir" },
    { para: "ideia", rotulo: "Voltar para Ideia" },
  ],
  aguardando_revisao: [{ para: "em_producao", rotulo: "Voltar para Em produção" }],
  publicado: [],
  arquivado: [{ para: "ideia", rotulo: "Voltar para Ideia" }],
};

const DATA = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  timeZone: "America/Sao_Paulo",
});

// publicadoEm é um dia (YYYY-MM-DD); conferidoEm é um instante
export function formatarDia(iso: string): string {
  const dia = iso.length === 10 ? `${iso}T12:00:00` : iso;
  return DATA.format(new Date(dia));
}

export function daLista<T extends string>(lista: Record<T, string>, valor: string, padrao: T): T {
  for (const chave of Object.keys(lista) as T[]) {
    if (chave === valor) return chave;
  }
  return padrao;
}
