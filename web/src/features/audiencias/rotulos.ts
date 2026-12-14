import type { components } from "@/api/esquema";

export type TipoAudiencia = components["schemas"]["TipoAudiencia"];
export type StatusAudiencia = components["schemas"]["StatusAudiencia"];
export type Semaforo = components["schemas"]["SemaforoAudiencia"];
export type AudienciaDaLista = components["schemas"]["AudienciaDaLista"];
export type AudienciaDetalhe = components["schemas"]["AudienciaDetalhe"];
export type ItemBarema = components["schemas"]["ItemBaremaAudiencia"];

// rótulos dos 8 tipos padrão (spec 033, cenário 1); o formulário lê a lista do escritório (useTiposDeAudiencia)
export const TIPOS: Record<TipoAudiencia, string | undefined> = {
  conciliacao: "Conciliação",
  mediacao: "Mediação",
  instrucao_julgamento: "Instrução e Julgamento",
  una: "Una",
  inicial: "Inicial",
  justificacao: "Justificação",
  custodia: "Custódia",
  outras: "Outras",
};

export const STATUS: Record<StatusAudiencia, string> = {
  agendada: "Agendada",
  realizada: "Realizada",
  cancelada: "Cancelada",
  redesignada: "Redesignada",
};

export const CATEGORIAS: Record<ItemBarema["categoria"], string> = {
  geral: "Geral",
  conciliacao: "Acordo / Conciliação",
  testemunhas: "Testemunhas",
};

// as cores do semáforo do NM ONE (useAudiencias.ts:486-493); a regra vem calculada da API
export const CORES_DO_SEMAFORO: Record<
  Semaforo["cor"],
  { ponto: string; fundo: string; texto: string }
> = {
  verde: {
    ponto: "bg-emerald-500",
    fundo: "bg-emerald-500/10",
    texto: "text-emerald-600 dark:text-emerald-400",
  },
  azul: { ponto: "bg-primary", fundo: "bg-primary/10", texto: "text-primary" },
  amarelo: {
    ponto: "bg-amber-400",
    fundo: "bg-amber-400/10",
    texto: "text-amber-600 dark:text-amber-400",
  },
  laranja: {
    ponto: "bg-orange-500",
    fundo: "bg-orange-500/10",
    texto: "text-orange-600 dark:text-orange-400",
  },
  vermelho: { ponto: "bg-destructive", fundo: "bg-destructive/10", texto: "text-destructive" },
  cinza: { ponto: "bg-muted-foreground/40", fundo: "bg-muted", texto: "text-muted-foreground" },
};

export function corDoPreparo(preparo: number, senao = "text-primary") {
  return preparo === 100 ? "text-emerald-600 dark:text-emerald-400" : senao;
}

export type StatusTestemunha = components["schemas"]["StatusTestemunha"];
export type FormaParticipacao = NonNullable<
  components["schemas"]["TestemunhaAudiencia"]["formaParticipacao"]
>;
export type TipoContato = components["schemas"]["ContatoTestemunha"]["tipo"];

// rótulos e cores do NM ONE (useTestemunhas.ts:8-22)
export const STATUS_TESTEMUNHA: Record<StatusTestemunha, string> = {
  nao_contatada: "Não contatada",
  contatada: "Contatada",
  aguardando_confirmacao: "Aguardando confirmação",
  confirmada: "Confirmada",
  nao_podera_comparecer: "Não poderá comparecer",
};

export const CORES_DA_TESTEMUNHA: Record<StatusTestemunha, Semaforo["cor"]> = {
  nao_contatada: "amarelo",
  contatada: "azul",
  aguardando_confirmacao: "laranja",
  confirmada: "verde",
  nao_podera_comparecer: "vermelho",
};

export const FORMAS: Record<FormaParticipacao, string> = {
  presencial: "Presencial",
  videochamada: "Videochamada",
  outro: "Outro",
};

export const TIPOS_DE_CONTATO: Record<TipoContato, string> = {
  whatsapp: "WhatsApp",
  ligacao: "Ligação",
  presencial: "Presencial",
  email: "E-mail",
  outro: "Outro",
};
