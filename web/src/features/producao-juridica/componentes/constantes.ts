// listas fixas do NM ONE (useProducaoJuridica.ts:9-24)
export const AREAS_JURIDICAS = [
  "Previdenciário",
  "Consumidor",
  "Trabalhista",
  "Criminal",
  "Família",
  "Cível",
  "Administrativo",
  "Empresarial",
  "Outros",
] as const;

export const CATEGORIAS_PETICAO = [
  "Petições iniciais",
  "Contestações",
  "Réplicas",
  "Manifestações",
  "Recursos",
  "Cumprimento de sentença",
  "Execuções",
  "Tutelas de urgência",
  "Embargos",
  "Contrarrazões",
  "Petições intermediárias",
] as const;

export const CATEGORIAS_DOCUMENTO = [
  "Contratos de honorários",
  "Procurações",
  "Substabelecimentos",
  "Declaração de hipossuficiência",
  "Declarações diversas",
  "Autorizações",
  "Termos de acordo",
  "Notificações extrajudiciais",
  "Requerimentos administrativos do INSS",
  "Recursos administrativos",
  "Contratos civis",
  "Contratos de prestação de serviços",
  "Termos internos do escritório",
  "Rol de testemunhas",
] as const;

const DATA = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  timeZone: "America/Sao_Paulo",
});

export const formatarData = (iso: string) => DATA.format(new Date(iso));

export const CAMPO =
  "h-10 w-full rounded-lg border border-input bg-card px-3 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";
